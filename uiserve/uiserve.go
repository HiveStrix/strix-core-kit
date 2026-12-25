// Package uiserve es un puente: el código vive en github.com/HiveStrix/strix-kit/uiserve
// y acá solo se reexporta. No crece: lo nuevo se usa importando ese paquete.
package uiserve

import kit "github.com/HiveStrix/strix-kit/uiserve"

var (
	Handler = kit.Handler
)
