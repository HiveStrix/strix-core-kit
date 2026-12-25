// Package tenancy es un puente: el código vive en github.com/HiveStrix/strix-kit/tenancy
// y acá solo se reexporta. No crece: lo nuevo se usa importando ese paquete.
package tenancy

import kit "github.com/HiveStrix/strix-kit/tenancy"

type (
	Base             = kit.Base
	DSNResolver      = kit.DSNResolver
	PoolSettings     = kit.PoolSettings
	Pools            = kit.Pools
	Querier          = kit.Querier
	TemplateResolver = kit.TemplateResolver
)

const (
	EnvAppName          = kit.EnvAppName
	EnvPoolHealthPeriod = kit.EnvPoolHealthPeriod
	EnvPoolIdleClose    = kit.EnvPoolIdleClose
	EnvPoolMaxConns     = kit.EnvPoolMaxConns
	EnvPoolMaxIdle      = kit.EnvPoolMaxIdle
	EnvPoolMaxLifetime  = kit.EnvPoolMaxLifetime
	EnvPoolMinConns     = kit.EnvPoolMinConns
)

var (
	ErrNoTenant = kit.ErrNoTenant
	ErrNotFound = kit.ErrNotFound
)

var (
	AppNameFromEnv       = kit.AppNameFromEnv
	DefaultPoolSettings  = kit.DefaultPoolSettings
	MarkOutbox           = kit.MarkOutbox
	Migrate              = kit.Migrate
	MigrateAll           = kit.MigrateAll
	NewBase              = kit.NewBase
	NewPools             = kit.NewPools
	NewPoolsWithSettings = kit.NewPoolsWithSettings
	PoolSettingsFromEnv  = kit.PoolSettingsFromEnv
	Tenants              = kit.Tenants
	TenantsWithSchema    = kit.TenantsWithSchema
)
