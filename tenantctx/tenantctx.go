// Package tenantctx es un puente: el código vive en github.com/HiveStrix/strix-kit/tenantctx
// y acá solo se reexporta. No crece: lo nuevo se usa importando ese paquete.
package tenantctx

import kit "github.com/HiveStrix/strix-kit/tenantctx"

var (
	Entitlements     = kit.Entitlements
	Subject          = kit.Subject
	Tenant           = kit.Tenant
	WithEntitlements = kit.WithEntitlements
	WithSubject      = kit.WithSubject
	WithTenant       = kit.WithTenant
)
