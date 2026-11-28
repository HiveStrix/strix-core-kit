package clientauth

import (
	"errors"
	"net/http"
	"net/url"
)

// SecretBasic is client_secret_basic: the id and the secret in an
// Authorization: Basic header.
type SecretBasic struct {
	ClientID string
	Secret   string
}

// Apply sets the Basic credential. Empty id or secret is an error, never an
// anonymous request.
func (s SecretBasic) Apply(header http.Header, _ url.Values) error {
	if s.ClientID == "" || s.Secret == "" {
		return errors.New("clientauth: client id and secret are required")
	}
	r := http.Request{Header: header}
	r.SetBasicAuth(s.ClientID, s.Secret)
	return nil
}
