// Package idempotency es un puente: el código vive en github.com/HiveStrix/strix-kit/idempotency
// y acá solo se reexporta. No crece: lo nuevo se usa importando ese paquete.
package idempotency

import kit "github.com/HiveStrix/strix-kit/idempotency"

type (
	Interceptor  = kit.Interceptor
	Option       = kit.Option
	PoolResolver = kit.PoolResolver
)

const (
	DefaultStaleAfter = kit.DefaultStaleAfter
	DefaultTTL        = kit.DefaultTTL
	MaxKeyLength      = kit.MaxKeyLength
	MetadataKey       = kit.MetadataKey
	Migration         = kit.Migration
)

var (
	New        = kit.New
	SinglePool = kit.SinglePool
	StaleAfter = kit.StaleAfter
	TTL        = kit.TTL
)
