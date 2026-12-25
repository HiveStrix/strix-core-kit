// Package blob es un puente: el código vive en github.com/HiveStrix/strix-kit/blob
// y acá solo se reexporta. No crece: lo nuevo se usa importando ese paquete.
package blob

import kit "github.com/HiveStrix/strix-kit/blob"

type (
	DiskStore = kit.DiskStore
	MemStore  = kit.MemStore
	Presigner = kit.Presigner
	S3Config  = kit.S3Config
	S3Store   = kit.S3Store
	Store     = kit.Store
)

const (
	MaxPresignTTL = kit.MaxPresignTTL
)

var (
	ErrInvalidKey = kit.ErrInvalidKey
	ErrNotFound   = kit.ErrNotFound
)

var (
	CheckKey     = kit.CheckKey
	NewDiskStore = kit.NewDiskStore
	NewMemStore  = kit.NewMemStore
	NewS3        = kit.NewS3
)
