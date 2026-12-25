// Package capabilities es un puente: el código vive en github.com/HiveStrix/strix-kit/capabilities
// y acá solo se reexporta. No crece: lo nuevo se usa importando ese paquete.
package capabilities

import kit "github.com/HiveStrix/strix-kit/capabilities"

type (
	Catalog = kit.Catalog
	Effect  = kit.Effect
	Entry   = kit.Entry
	RPC     = kit.RPC
	Risk    = kit.Risk
)

const (
	EffectDelete             = kit.EffectDelete
	EffectExternalSideEffect = kit.EffectExternalSideEffect
	EffectRead               = kit.EffectRead
	EffectWrite              = kit.EffectWrite
	RiskCritical             = kit.RiskCritical
	RiskHigh                 = kit.RiskHigh
	RiskLow                  = kit.RiskLow
	RiskMedium               = kit.RiskMedium
)

var (
	IsRead    = kit.IsRead
	Load      = kit.Load
	MustParse = kit.MustParse
	Parse     = kit.Parse
)
