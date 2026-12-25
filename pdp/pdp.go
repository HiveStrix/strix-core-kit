// Package pdp es un puente: el código vive en github.com/HiveStrix/strix-kit/pdp
// y acá solo se reexporta. No crece: lo nuevo se usa importando ese paquete.
package pdp

import kit "github.com/HiveStrix/strix-kit/pdp"

type (
	Client   = kit.Client
	Decision = kit.Decision
	Request  = kit.Request
)

const (
	DefaultTimeout = kit.DefaultTimeout
	MaxBatch       = kit.MaxBatch
)

var (
	Dial            = kit.Dial
	DialWithTimeout = kit.DialWithTimeout
)
