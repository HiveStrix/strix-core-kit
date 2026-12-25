// Package authz es un puente: el código vive en github.com/HiveStrix/strix-kit/authz
// y acá solo se reexporta. No crece: lo nuevo se usa importando ese paquete.
package authz

import kit "github.com/HiveStrix/strix-kit/authz"

type (
	Effect = kit.Effect
	Gate   = kit.Gate
	Option = kit.Option
)

const (
	EffectDelete             = kit.EffectDelete
	EffectExternalSideEffect = kit.EffectExternalSideEffect
	EffectRead               = kit.EffectRead
	EffectWrite              = kit.EffectWrite
	ScopeRead                = kit.ScopeRead
	ScopeWrite               = kit.ScopeWrite
)

var (
	Claims       = kit.Claims
	Effects      = kit.Effects
	MachineAllow = kit.MachineAllow
	New          = kit.New
	ScopeFor     = kit.ScopeFor
)
