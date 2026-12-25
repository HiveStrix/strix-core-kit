// Package clientauth es un puente: el código vive en github.com/HiveStrix/strix-kit/auth/clientauth
// y acá solo se reexporta. No crece: lo nuevo se usa importando ese paquete.
package clientauth

import kit "github.com/HiveStrix/strix-kit/auth/clientauth"

type (
	Authenticator = kit.Authenticator
	PrivateKeyJWT = kit.PrivateKeyJWT
	SecretBasic   = kit.SecretBasic
)

const (
	AssertionLifetime = kit.AssertionLifetime
	AssertionType     = kit.AssertionType
	DefaultIssuer     = kit.DefaultIssuer
)

var (
	FromEnv         = kit.FromEnv
	ParsePrivateKey = kit.ParsePrivateKey
)
