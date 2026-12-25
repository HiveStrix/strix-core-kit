// Package outbox es un puente: el código vive en github.com/HiveStrix/strix-kit/outbox
// y acá solo se reexporta. No crece: lo nuevo se usa importando ese paquete.
package outbox

import kit "github.com/HiveStrix/strix-kit/outbox"

type (
	Causation    = kit.Causation
	Config       = kit.Config
	Envelope     = kit.Envelope
	Meta         = kit.Meta
	Relay        = kit.Relay
	Row          = kit.Row
	Store        = kit.Store
	Subscription = kit.Subscription
)

const (
	DefaultMaxCausationDepth = kit.DefaultMaxCausationDepth
	TraceColumnsMigration    = kit.TraceColumnsMigration
)

var (
	ErrAlreadyProcessed = kit.ErrAlreadyProcessed
	ErrCausationCycle   = kit.ErrCausationCycle
	ErrCausationTooDeep = kit.ErrCausationTooDeep
)

var (
	ActiveTenants       = kit.ActiveTenants
	CausationFrom       = kit.CausationFrom
	Connect             = kit.Connect
	ContextWithEnvelope = kit.ContextWithEnvelope
	Dial                = kit.Dial
	DialWith            = kit.DialWith
	EnvelopeFrom        = kit.EnvelopeFrom
	New                 = kit.New
	NextCausation       = kit.NextCausation
	ParseEnvelope       = kit.ParseEnvelope
	Subscribe           = kit.Subscribe
	TraceparentFrom     = kit.TraceparentFrom
)
