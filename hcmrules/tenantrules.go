package hcmrules

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/shopspring/decimal"
)

// Rule kinds a tenant rule can be, with the names core-hcmrules uses.
const (
	RuleKindParameter = "parameter"
	RuleKindFormula   = "formula"
	RuleKindFlag      = "flag"
)

// TenantRule is one rule the law leaves to the employer: core-hcmrules seeds
// no statutory row for it, and payroll fails closed (missing_tenant_rule)
// when it needs one the tenant has not set. An Optional one stops nothing:
// not set, it does not apply.
//
// This catalog is the only list of those codes. core-hcmrules serves it and
// refuses an override whose code is neither here nor in the law; payroll
// takes from it what counts as a decision of the employer. A new code goes
// here before a core reads it.
type TenantRule struct {
	Code         string
	Kind         string // RuleKindParameter | RuleKindFormula | RuleKindFlag
	Jurisdiction string
	Group        string // the TenantRuleGroup it is decided with
	Name         string // what the person decides, in Spanish
	Unit         string // parameter only
	FormulaKind  string // formula only

	// Min and Max bound a parameter's value, and every rate of a formula.
	Min, Max decimal.Decimal
	// Whole requires a parameter without decimals.
	Whole bool
	// OnlyIfPays is the code of the employer share this rule qualifies: while
	// that share pays nothing, this rule is not needed.
	OnlyIfPays string
	// Optional rules do not have to be set.
	Optional bool
}

// TenantRuleGroup is a set of rules decided together.
type TenantRuleGroup struct {
	Key  string
	Name string
	When string // when payroll needs them
	// LeaveFunding and LeaveCategory are the funding and category (as
	// core-leave names them) of the leaves whose value depends on the group.
	// "" in LeaveFunding: it has to do with no leave type; "" in
	// LeaveCategory: any category.
	LeaveFunding, LeaveCategory string
}

// Groups of tenant rules.
const (
	GroupWorkRisk         = "work_risk"
	GroupSick             = "sick"
	GroupMaternity        = "maternity"
	GroupPaternity        = "paternity"
	GroupWorkInjury       = "work_injury"
	GroupJustifiedAbsence = "justified_absence"
	GroupFixedTerm        = "fixed_term"
	GroupSettlement       = "settlement"
	GroupClockTolerance   = "clock_tolerance"
)

const paternityShareCode = "absence_employer_share_paternity"

var tenantRuleGroups = []TenantRuleGroup{
	{Key: GroupWorkRisk, Name: "Póliza de riesgos del trabajo (INS)",
		When: "En todo proceso de nómina con cargas patronales."},
	{Key: GroupSick, Name: "Incapacidad por enfermedad (CCSS)", LeaveFunding: "ccss_sick",
		When: "Cuando una incapacidad tiene días que paga el patrono."},
	{Key: GroupMaternity, Name: "Licencia de maternidad", LeaveFunding: "ccss_maternity",
		When: "Cuando hay una licencia de maternidad en el período."},
	{Key: GroupPaternity, Name: "Licencia de paternidad", LeaveFunding: "ccss_special_leave", LeaveCategory: "paternity",
		When: "Cuando hay una licencia de paternidad en el período."},
	{Key: GroupWorkInjury, Name: "Complemento por riesgo del trabajo", LeaveFunding: "ins_work_injury",
		When: "Solo si la empresa paga un complemento al subsidio del INS."},
	{Key: GroupJustifiedAbsence, Name: "Ausencias justificadas registradas en Tiempo",
		When: "Cuando Tiempo registra una ausencia justificada."},
	{Key: GroupFixedTerm, Name: "Indemnización por terminar antes un plazo fijo",
		When: "Al liquidar un contrato a plazo fijo antes de su fin (CT art. 31)."},
	{Key: GroupSettlement, Name: "Salario diario y vacaciones en la liquidación",
		When: "Al liquidar a alguien con pago bisemanal, con pago semanal en comercio o del sector agropecuario."},
	{Key: GroupClockTolerance, Name: "Tolerancia en las marcas",
		When: "Opcional: Tiempo ignora las diferencias con el horario de hasta esos minutos. Hacen falta los dos datos; sin ellos no hay tolerancia."},
}

var tenantRules = []TenantRule{
	ratioRule("INS_RT_PREMIUM_RATE_CR", GroupWorkRisk, "Tasa de la póliza de riesgos del trabajo"),

	flagRule("ISR_BASE_SICK_EMPLOYER_SHARE_CR", GroupSick, "Lo que paga el patrono lleva impuesto sobre la renta", ""),

	flagRule("CCSS_BASE_MATERNITY_EMPLOYER_SHARE_CR", GroupMaternity, "Lo que paga el patrono lleva cargas de la CCSS", ""),
	flagRule("ISR_BASE_MATERNITY_EMPLOYER_SHARE_CR", GroupMaternity, "Lo que paga el patrono lleva impuesto sobre la renta", ""),

	{
		Code: paternityShareCode, Kind: RuleKindFormula, Jurisdiction: "CR", Group: GroupPaternity,
		Name: "Parte del salario que paga el patrono", FormulaKind: "absence_employer_share",
		Min: decimal.Zero, Max: one,
	},
	flagRule("ABSENCE_PAY_IS_WAGE_CCSS_SPECIAL_LEAVE_CR", GroupPaternity, "Lo que paga el patrono es salario", paternityShareCode),
	flagRule("CCSS_BASE_SPECIAL_LEAVE_EMPLOYER_SHARE_CR", GroupPaternity, "Lo que paga el patrono lleva cargas de la CCSS", paternityShareCode),
	flagRule("ISR_BASE_SPECIAL_LEAVE_EMPLOYER_SHARE_CR", GroupPaternity, "Lo que paga el patrono lleva impuesto sobre la renta", paternityShareCode),

	flagRule("CCSS_BASE_WORK_INJURY_EMPLOYER_SHARE_CR", GroupWorkInjury, "El complemento lleva cargas de la CCSS", "absence_employer_share_work_injury"),
	flagRule("ISR_BASE_WORK_INJURY_EMPLOYER_SHARE_CR", GroupWorkInjury, "El complemento lleva impuesto sobre la renta", "absence_employer_share_work_injury"),

	flagRule("TIME_JUSTIFIED_ABSENCE_PAID_CR", GroupJustifiedAbsence, "La ausencia justificada se paga", ""),

	flagRule("CCSS_BASE_ART31_CR", GroupFixedTerm, "La indemnización lleva cargas de la CCSS", ""),
	flagRule("ISR_BASE_ART31_CR", GroupFixedTerm, "La indemnización lleva impuesto sobre la renta", ""),

	countRule("DAILY_WAGE_DIVISOR_BIWEEKLY_CR", "Divisor del salario diario con pago bisemanal", "days", 31, false),
	countRule("DAILY_WAGE_DIVISOR_WEEKLY_COMMERCE_CR", "Divisor del salario diario con pago semanal en comercio", "days", 31, false),
	countRule("VACATION_PAY_AVERAGE_WEEKS_AGRO_CR", "Semanas del promedio de vacaciones en el sector agropecuario", "weeks", 52, true),

	toleranceRule("CLOCK_TOLERANCE_MINUTES_PER_PUNCH", "Minutos de tolerancia por marca"),
	toleranceRule("CLOCK_TOLERANCE_MINUTES_PER_DAY", "Minutos de tolerancia por día"),
}

var one = decimal.NewFromInt(1)

func ratioRule(code, group, name string) TenantRule {
	return TenantRule{Code: code, Kind: RuleKindParameter, Jurisdiction: "CR", Group: group, Name: name,
		Unit: "ratio", Min: decimal.Zero, Max: one}
}

func flagRule(code, group, name, onlyIfPays string) TenantRule {
	return TenantRule{Code: code, Kind: RuleKindFlag, Jurisdiction: "CR", Group: group, Name: name, OnlyIfPays: onlyIfPays}
}

func countRule(code, name, unit string, most int64, whole bool) TenantRule {
	return TenantRule{Code: code, Kind: RuleKindParameter, Jurisdiction: "CR", Group: GroupSettlement, Name: name,
		Unit: unit, Min: one, Max: decimal.NewFromInt(most), Whole: whole}
}

func toleranceRule(code, name string) TenantRule {
	return TenantRule{Code: code, Kind: RuleKindParameter, Jurisdiction: "CR", Group: GroupClockTolerance, Name: name,
		Unit: "minutes", Min: decimal.Zero, Max: decimal.NewFromInt(60), Whole: true, Optional: true}
}

// TenantRules lists the rules the law of a jurisdiction leaves to the
// employer, in the order they are shown.
func TenantRules(jurisdiction string) []TenantRule {
	var out []TenantRule
	for _, rule := range tenantRules {
		if rule.Jurisdiction == jurisdiction {
			out = append(out, rule)
		}
	}
	return out
}

// TenantRuleGroups lists the groups, in the order they are shown.
func TenantRuleGroups() []TenantRuleGroup {
	return append([]TenantRuleGroup(nil), tenantRuleGroups...)
}

// LookupTenantRule finds a rule by its exact code.
func LookupTenantRule(jurisdiction, code string) (TenantRule, bool) {
	for _, rule := range tenantRules {
		if rule.Jurisdiction == jurisdiction && rule.Code == code {
			return rule, true
		}
	}
	return TenantRule{}, false
}

// IsTenantOwned reports whether the law leaves the rule to the employer.
func IsTenantOwned(code string) bool {
	for _, rule := range tenantRules {
		if rule.Code == code {
			return true
		}
	}
	return false
}

// TenantRuleTitle names a rule of the catalog with its group, for a message
// that asks for it. ok is false for a code the law sets.
func TenantRuleTitle(code string) (title string, ok bool) {
	for _, rule := range tenantRules {
		if rule.Code != code {
			continue
		}
		for _, group := range tenantRuleGroups {
			if group.Key == rule.Group {
				return group.Name + ": " + rule.Name, true
			}
		}
	}
	return "", false
}

// occupationMinWage is the minimum wage of one occupation. payroll builds the
// code from the occupation of the contract, which is the tenant's own text,
// so these codes form a family and not a list.
var occupationMinWage = regexp.MustCompile(`^MIN_WAGE_[^\s]+_CR$`)

// IsOccupationMinWage reports whether code is the minimum wage of an
// occupation of Costa Rica.
func IsOccupationMinWage(jurisdiction, code string) bool {
	return jurisdiction == "CR" && occupationMinWage.MatchString(code)
}

// CheckValue reports why value is not one the parameter admits.
func (r TenantRule) CheckValue(value decimal.Decimal, unit string) error {
	if unit != "" && unit != r.Unit {
		return fmt.Errorf("is in %q, it goes in %q", unit, r.Unit)
	}
	if value.LessThan(r.Min) || value.GreaterThan(r.Max) {
		return fmt.Errorf("value %s is out of range [%s, %s]", value, r.Min, r.Max)
	}
	if r.Whole && !value.IsInteger() {
		return fmt.Errorf("value %s must be a whole number", value)
	}
	return nil
}

// CheckCoefficients reports why a formula's kind or coefficients are not the
// ones the rule admits: they have to evaluate from the first day on, with
// every rate in range.
func (r TenantRule) CheckCoefficients(formulaKind string, coefficients map[string]decimal.Decimal) error {
	if formulaKind != r.FormulaKind {
		return fmt.Errorf("formula kind is %q, it must be %q", formulaKind, r.FormulaKind)
	}
	if _, err := EvalFormula(formulaKind, coefficients, map[string]decimal.Decimal{"absence_day_index": one}); err != nil {
		return err
	}
	for key, value := range coefficients {
		if strings.HasSuffix(key, "_rate") && (value.LessThan(r.Min) || value.GreaterThan(r.Max)) {
			return fmt.Errorf("value %s is out of range [%s, %s]", value, r.Min, r.Max)
		}
	}
	return nil
}

// SharePays reports whether an absence_employer_share formula pays on some
// day.
func SharePays(coefficients map[string]decimal.Decimal) bool {
	for key, value := range coefficients {
		if strings.HasSuffix(key, "_rate") && value.IsPositive() {
			return true
		}
	}
	return false
}

// CanValueLeave reports whether payroll can value a leave of that funding and
// category. A funding some group names only for one category has rules for
// that category and no other: of the special leaves of the CCSS, payroll only
// knows paternity, and no rule the tenant sets changes that.
func CanValueLeave(funding, category string) bool {
	restricted := false
	for _, group := range tenantRuleGroups {
		if group.LeaveFunding != funding || group.LeaveCategory == "" {
			continue
		}
		if group.LeaveCategory == category {
			return true
		}
		restricted = true
	}
	return !restricted
}
