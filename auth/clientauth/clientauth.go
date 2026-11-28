// Package clientauth is how a Core authenticates, as an OAuth client, to the
// token endpoint of strix-auth (protocols).
//
// Two methods exist, matching what protocols accepts:
//
//   - SecretBasic: client_secret_basic (RFC 6749 §2.3.1), the original one.
//   - PrivateKeyJWT: private_key_jwt (RFC 7523 §2.2). The Core holds an
//     Ed25519 private key; protocols only knows the public half, so a leaked
//     database or Secret on the server side cannot impersonate the client. A
//     fresh, single-use assertion is signed per token request.
//
// The package does not import package auth (auth depends on it).
package clientauth

import (
	"net/http"
	"net/url"
)

// Authenticator applies a client credential to a request to the token
// endpoint.
//
// header and form belong to the request the caller is about to send: the
// header is the HTTP header set and form is the application/x-www-form-urlencoded
// body, which the caller encodes AFTER Apply returns. Taking them instead of an
// *http.Request lets a method put its credential in either place (Basic goes in
// the header, the assertion in the form) without the request having to exist
// with a body yet. Apply is safe for concurrent use.
//
// An Authenticator that cannot produce a credential returns an error; the
// caller must not send the request without one.
type Authenticator interface {
	Apply(header http.Header, form url.Values) error
}
