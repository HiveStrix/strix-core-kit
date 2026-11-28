package clientauth

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"
)

// AssertionType is the RFC 7523 client_assertion_type for private_key_jwt.
const AssertionType = "urn:ietf:params:oauth:client-assertion-type:jwt-bearer"

// AssertionLifetime is how long a signed assertion lives. protocols accepts up
// to 5 minutes; a minute is plenty for one POST and keeps the server's
// single-use jti window short.
const AssertionLifetime = 60 * time.Second

// PrivateKeyJWT is private_key_jwt with an Ed25519 key kept in a file.
//
// The file is either a private JWK ({"kty":"OKP","crv":"Ed25519","d":...,
// "x":...}) or a PEM PKCS#8 "PRIVATE KEY". It is re-read when its mtime
// changes, so a rotated Secret mounted by ESO is picked up without a restart:
// publish the new public key to protocols under a new kid, switch KeyID and
// the file together, then drop the old public key.
//
// Every Apply signs a new assertion (header alg=EdDSA and kid; claims iss =
// sub = ClientID, aud = [Audience], a random jti, iat, exp = now+60s). Any
// misconfiguration (no file, unreadable, not Ed25519, empty kid/id/audience)
// is an error: it never degrades to an unauthenticated request.
type PrivateKeyJWT struct {
	// ClientID is the registered client; it is iss and sub of the assertion.
	ClientID string
	// KeyID is the kid of the matching public key in the client's key set.
	KeyID string
	// KeyFile is the path of the private key.
	KeyFile string
	// Audience is the token endpoint as protocols sees it: its PUBLIC issuer
	// plus "/oauth/token", even when the POST goes to an internal URL.
	Audience string

	// Now is the clock; nil means time.Now.
	Now func() time.Time

	mu    sync.Mutex
	key   ed25519.PrivateKey
	mtime time.Time
	size  int64
}

// Apply signs a fresh assertion and puts client_assertion_type,
// client_assertion and client_id in the form.
func (p *PrivateKeyJWT) Apply(_ http.Header, form url.Values) error {
	if p.ClientID == "" || p.KeyID == "" || p.KeyFile == "" || p.Audience == "" {
		return errors.New("clientauth: private_key_jwt needs client id, key id, key file and audience")
	}
	key, err := p.loadKey()
	if err != nil {
		return err
	}
	now := time.Now
	if p.Now != nil {
		now = p.Now
	}
	jti := make([]byte, 16)
	if _, err := rand.Read(jti); err != nil {
		return fmt.Errorf("clientauth: jti: %w", err)
	}
	t := now()
	header, _ := json.Marshal(map[string]string{"alg": "EdDSA", "kid": p.KeyID, "typ": "JWT"})
	claims, _ := json.Marshal(map[string]any{
		"iss": p.ClientID,
		"sub": p.ClientID,
		"aud": []string{p.Audience},
		"jti": hex.EncodeToString(jti),
		"iat": t.Unix(),
		"exp": t.Add(AssertionLifetime).Unix(),
	})
	enc := base64.RawURLEncoding
	signing := enc.EncodeToString(header) + "." + enc.EncodeToString(claims)
	sig := ed25519.Sign(key, []byte(signing))
	form.Set("client_assertion_type", AssertionType)
	form.Set("client_assertion", signing+"."+enc.EncodeToString(sig))
	form.Set("client_id", p.ClientID)
	return nil
}

// loadKey returns the key, re-reading the file when its mtime or size changed.
func (p *PrivateKeyJWT) loadKey() (ed25519.PrivateKey, error) {
	st, err := os.Stat(p.KeyFile)
	if err != nil {
		return nil, fmt.Errorf("clientauth: key file: %w", err)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.key != nil && st.ModTime().Equal(p.mtime) && st.Size() == p.size {
		return p.key, nil
	}
	raw, err := os.ReadFile(p.KeyFile)
	if err != nil {
		return nil, fmt.Errorf("clientauth: key file: %w", err)
	}
	key, err := ParsePrivateKey(raw)
	if err != nil {
		return nil, fmt.Errorf("clientauth: key file %s: %w", p.KeyFile, err)
	}
	p.key, p.mtime, p.size = key, st.ModTime(), st.Size()
	return key, nil
}

// ParsePrivateKey reads an Ed25519 private key from a private JWK or a PEM
// PKCS#8 block. Any other key type is rejected.
func ParsePrivateKey(raw []byte) (ed25519.PrivateKey, error) {
	if block, _ := pem.Decode(raw); block != nil {
		k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("pem: %w", err)
		}
		ed, ok := k.(ed25519.PrivateKey)
		if !ok {
			return nil, errors.New("pem: key is not Ed25519")
		}
		return ed, nil
	}
	var jwk struct {
		Kty string `json:"kty"`
		Crv string `json:"crv"`
		D   string `json:"d"`
		X   string `json:"x"`
	}
	if err := json.Unmarshal(raw, &jwk); err != nil {
		return nil, errors.New("neither PEM PKCS#8 nor a JWK")
	}
	if jwk.Kty != "OKP" || jwk.Crv != "Ed25519" {
		return nil, errors.New("jwk: key is not Ed25519 (kty OKP, crv Ed25519)")
	}
	d, err := base64.RawURLEncoding.DecodeString(jwk.D)
	if err != nil || len(d) != ed25519.SeedSize {
		return nil, errors.New("jwk: missing or malformed private part d")
	}
	key := ed25519.NewKeyFromSeed(d)
	if jwk.X != "" {
		x, err := base64.RawURLEncoding.DecodeString(jwk.X)
		if err != nil || string(x) != string(key.Public().(ed25519.PublicKey)) {
			return nil, errors.New("jwk: x does not match d")
		}
	}
	return key, nil
}
