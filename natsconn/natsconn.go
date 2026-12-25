// Package natsconn es un puente: el código vive en github.com/HiveStrix/strix-kit/natsconn
// y acá solo se reexporta. No crece: lo nuevo se usa importando ese paquete.
package natsconn

import kit "github.com/HiveStrix/strix-kit/natsconn"

type (
	Option = kit.Option
)

const (
	EnvCredsFile   = kit.EnvCredsFile
	EnvNkeySeed    = kit.EnvNkeySeed
	EnvPassword    = kit.EnvPassword
	EnvService     = kit.EnvService
	EnvUser        = kit.EnvUser
	InboxPrefixFmt = kit.InboxPrefixFmt
)

var (
	Connect         = kit.Connect
	Options         = kit.Options
	WithNATSOptions = kit.WithNATSOptions
	WithService     = kit.WithService
)
