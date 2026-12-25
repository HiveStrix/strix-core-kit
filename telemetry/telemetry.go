// Package telemetry es un puente: el código vive en github.com/HiveStrix/strix-kit/telemetry
// y acá solo se reexporta. No crece: lo nuevo se usa importando ese paquete.
package telemetry

import kit "github.com/HiveStrix/strix-kit/telemetry"

const (
	AttrAction        = kit.AttrAction
	AttrDecision      = kit.AttrDecision
	AttrPrincipalType = kit.AttrPrincipalType
	AttrTenantID      = kit.AttrTenantID
	DecisionAllow     = kit.DecisionAllow
	DecisionDeny      = kit.DecisionDeny
)

var (
	ContextWithTraceparent = kit.ContextWithTraceparent
	DialOption             = kit.DialOption
	Enabled                = kit.Enabled
	RecordDecision         = kit.RecordDecision
	ServerOption           = kit.ServerOption
	SetPrincipal           = kit.SetPrincipal
	Setup                  = kit.Setup
	Traceparent            = kit.Traceparent
	UnaryServerInterceptor = kit.UnaryServerInterceptor
)
