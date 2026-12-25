// Package auth es un puente: el código vive en github.com/HiveStrix/strix-kit/auth
// y acá solo se reexporta. No crece: lo nuevo se usa importando ese paquete.
package auth

import kit "github.com/HiveStrix/strix-kit/auth"

type (
	Claims             = kit.Claims
	ServiceCredentials = kit.ServiceCredentials
	ServiceTokens      = kit.ServiceTokens
	Verifier           = kit.Verifier
)

const (
	PrincipalAgent   = kit.PrincipalAgent
	PrincipalService = kit.PrincipalService
	PrincipalUser    = kit.PrincipalUser
	ViaAssistant     = kit.ViaAssistant
)

var (
	ClaimsFrom             = kit.ClaimsFrom
	ContextWithClaims      = kit.ContextWithClaims
	NewServiceTokens       = kit.NewServiceTokens
	NewVerifier            = kit.NewVerifier
	Outgoing               = kit.Outgoing
	UnaryServerInterceptor = kit.UnaryServerInterceptor
)
