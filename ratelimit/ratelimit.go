// Package ratelimit es un puente: el código vive en github.com/HiveStrix/strix-kit/ratelimit
// y acá solo se reexporta. No crece: lo nuevo se usa importando ese paquete.
package ratelimit

import kit "github.com/HiveStrix/strix-kit/ratelimit"

type (
	Config  = kit.Config
	Limit   = kit.Limit
	Limiter = kit.Limiter
)

var (
	DefaultConfig = kit.DefaultConfig
	New           = kit.New
)
