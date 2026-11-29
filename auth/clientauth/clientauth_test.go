package clientauth

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jws"
	"github.com/lestrrat-go/jwx/v3/jwt"
)

const testAudience = "https://authn.example.test/oauth/token"

// verify replicates strix-auth protocols/internal/clients.VerifyAssertion.
func verify(t *testing.T, raw, clientID string, set jwk.Set, audience string, now time.Time) error {
	t.Helper()
	msg, err := jws.Parse([]byte(raw))
	if err != nil || len(msg.Signatures()) != 1 {
		t.Fatalf("not a single-signature JWS: %v", err)
	}
	hdr := msg.Signatures()[0].ProtectedHeaders()
	kid, ok := hdr.KeyID()
	if !ok || kid == "" {
		t.Fatal("kid is required")
	}
	key, found := set.LookupKeyID(kid)
	if !found {
		t.Fatalf("unknown kid %q", kid)
	}
	alg, ok := hdr.Algorithm()
	if !ok || key.KeyType() != jwa.OKP() || alg.String() != jwa.EdDSA().String() {
		t.Fatalf("alg %v not allowed for key type %s", alg, key.KeyType())
	}
	tok, err := jwt.Parse([]byte(raw),
		jwt.WithKey(alg, key),
		jwt.WithValidate(true),
		jwt.WithAcceptableSkew(30*time.Second),
		jwt.WithClock(jwt.ClockFunc(func() time.Time { return now })),
		jwt.WithIssuer(clientID),
		jwt.WithSubject(clientID),
		jwt.WithAudience(audience),
	)
	if err != nil {
		return err
	}
	jti, _ := tok.JwtID()
	exp, hasExp := tok.Expiration()
	if jti == "" || !hasExp {
		t.Fatal("jti and exp are required")
	}
	if exp.After(now.Add(5*time.Minute + time.Minute)) {
		t.Fatal("exp too far in the future")
	}
	return nil
}

func publicSet(t *testing.T, pub ed25519.PublicKey, kid string) jwk.Set {
	t.Helper()
	k, err := jwk.Import(pub)
	if err != nil {
		t.Fatal(err)
	}
	_ = k.Set(jwk.KeyIDKey, kid)
	set := jwk.NewSet()
	_ = set.AddKey(k)
	return set
}

func writeJWK(t *testing.T, path string, priv ed25519.PrivateKey) {
	t.Helper()
	enc := base64.RawURLEncoding
	b, _ := json.Marshal(map[string]string{
		"kty": "OKP", "crv": "Ed25519",
		"d": enc.EncodeToString(priv.Seed()),
		"x": enc.EncodeToString(priv.Public().(ed25519.PublicKey)),
	})
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestPrivateKeyJWTSignsWhatTheServerVerifies(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	file := filepath.Join(t.TempDir(), "key.jwk")
	writeJWK(t, file, priv)
	p := &PrivateKeyJWT{ClientID: "core-time", KeyID: "k1", KeyFile: file, Audience: testAudience}

	form := url.Values{}
	if err := p.Apply(http.Header{}, form); err != nil {
		t.Fatal(err)
	}
	if form.Get("client_assertion_type") != AssertionType || form.Get("client_id") != "core-time" {
		t.Fatalf("form: %v", form)
	}
	set := publicSet(t, pub, "k1")
	if err := verify(t, form.Get("client_assertion"), "core-time", set, testAudience, time.Now()); err != nil {
		t.Fatalf("server would reject: %v", err)
	}
	if err := verify(t, form.Get("client_assertion"), "core-time", set, "https://other/oauth/token", time.Now()); err == nil {
		t.Fatal("a different audience must not verify")
	}
	if err := verify(t, form.Get("client_assertion"), "other-client", set, testAudience, time.Now()); err == nil {
		t.Fatal("a different client must not verify")
	}

	// Every call is a new assertion (jti is single-use on the server).
	form2 := url.Values{}
	_ = p.Apply(http.Header{}, form2)
	if form.Get("client_assertion") == form2.Get("client_assertion") {
		t.Fatal("assertions must differ per call")
	}
}

func TestPrivateKeyJWTAcceptsPEMPKCS8(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	der, _ := x509.MarshalPKCS8PrivateKey(priv)
	file := filepath.Join(t.TempDir(), "key.pem")
	if err := os.WriteFile(file, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	p := &PrivateKeyJWT{ClientID: "c", KeyID: "k", KeyFile: file, Audience: testAudience}
	form := url.Values{}
	if err := p.Apply(http.Header{}, form); err != nil {
		t.Fatal(err)
	}
	if err := verify(t, form.Get("client_assertion"), "c", publicSet(t, pub, "k"), testAudience, time.Now()); err != nil {
		t.Fatal(err)
	}
}

func TestPrivateKeyJWTReloadsOnMtime(t *testing.T) {
	pub1, priv1, _ := ed25519.GenerateKey(rand.Reader)
	pub2, priv2, _ := ed25519.GenerateKey(rand.Reader)
	file := filepath.Join(t.TempDir(), "key.jwk")
	writeJWK(t, file, priv1)
	p := &PrivateKeyJWT{ClientID: "c", KeyID: "k", KeyFile: file, Audience: testAudience}

	form := url.Values{}
	if err := p.Apply(http.Header{}, form); err != nil {
		t.Fatal(err)
	}
	if err := verify(t, form.Get("client_assertion"), "c", publicSet(t, pub1, "k"), testAudience, time.Now()); err != nil {
		t.Fatal(err)
	}

	writeJWK(t, file, priv2)
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(file, future, future); err != nil {
		t.Fatal(err)
	}
	form = url.Values{}
	if err := p.Apply(http.Header{}, form); err != nil {
		t.Fatal(err)
	}
	if err := verify(t, form.Get("client_assertion"), "c", publicSet(t, pub2, "k"), testAudience, time.Now()); err != nil {
		t.Fatalf("rotated key not picked up: %v", err)
	}
}

func TestPrivateKeyJWTFailsClosed(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.jwk")
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	writeJWK(t, good, priv)

	ec, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, _ := x509.MarshalPKCS8PrivateKey(ec)
	ecFile := filepath.Join(dir, "ec.pem")
	_ = os.WriteFile(ecFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600)
	junk := filepath.Join(dir, "junk")
	_ = os.WriteFile(junk, []byte("not a key"), 0o600)

	cases := map[string]*PrivateKeyJWT{
		"missing file": {ClientID: "c", KeyID: "k", KeyFile: filepath.Join(dir, "nope"), Audience: testAudience},
		"empty kid":    {ClientID: "c", KeyID: "", KeyFile: good, Audience: testAudience},
		"empty aud":    {ClientID: "c", KeyID: "k", KeyFile: good},
		"empty client": {KeyID: "k", KeyFile: good, Audience: testAudience},
		"not ed25519":  {ClientID: "c", KeyID: "k", KeyFile: ecFile, Audience: testAudience},
		"garbage":      {ClientID: "c", KeyID: "k", KeyFile: junk, Audience: testAudience},
	}
	for name, p := range cases {
		form := url.Values{}
		if err := p.Apply(http.Header{}, form); err == nil {
			t.Errorf("%s: want error", name)
		}
		if form.Get("client_assertion") != "" {
			t.Errorf("%s: no credential may be produced", name)
		}
	}
}

func TestSecretBasic(t *testing.T) {
	h := http.Header{}
	if err := (SecretBasic{ClientID: "id", Secret: "s"}).Apply(h, url.Values{}); err != nil {
		t.Fatal(err)
	}
	r := http.Request{Header: h}
	if id, s, ok := r.BasicAuth(); !ok || id != "id" || s != "s" {
		t.Fatalf("basic = %q %q %v", id, s, ok)
	}
	if err := (SecretBasic{ClientID: "id"}).Apply(http.Header{}, url.Values{}); err == nil {
		t.Fatal("empty secret must fail")
	}
}

func TestFromEnv(t *testing.T) {
	t.Setenv("CORE_X_CLIENT_ID", "core-x")
	if a, err := FromEnv("CORE_X"); a != nil || err != nil {
		t.Fatalf("no secret: want nil,nil got %v,%v", a, err)
	}
	t.Setenv("CORE_X_CLIENT_SECRET", "s")
	a, err := FromEnv("CORE_X")
	if _, ok := a.(SecretBasic); !ok || err != nil {
		t.Fatalf("default is secret: %T %v", a, err)
	}
	t.Setenv("CORE_X_CLIENT_AUTH", "private_key_jwt")
	if _, err := FromEnv("CORE_X"); err == nil {
		t.Fatal("private_key_jwt without key file must be an error, not a fallback to the secret")
	}
	t.Setenv("CORE_X_CLIENT_KEY_FILE", "/var/run/strix/keys/core-x")
	if a, err := FromEnv("CORE_X"); err != nil || a.(*PrivateKeyJWT).KeyID != "" {
		t.Fatalf("without CLIENT_KEY_ID the kid comes from the JWK: %+v, %v", a, err)
	}
	t.Setenv("CORE_X_CLIENT_KEY_ID", "k1")
	t.Setenv("CORE_X_ISSUER", "https://authn.example.test/")
	a, err = FromEnv("CORE_X")
	p, ok := a.(*PrivateKeyJWT)
	if !ok || err != nil || p.Audience != testAudience || p.KeyID != "k1" || p.ClientID != "core-x" {
		t.Fatalf("got %+v, %v", a, err)
	}
	t.Setenv("CORE_X_CLIENT_AUTH", "bogus")
	if _, err := FromEnv("CORE_X"); err == nil {
		t.Fatal("unknown mode must fail")
	}
}

// TestPrivateKeyJWTTakesTheKidFromTheJWK: the control plane writes the kid
// inside the JWK; with KeyID empty the assertion carries it, and an explicit
// KeyID that disagrees with the file is an error, not a silent pick.
func TestPrivateKeyJWTTakesTheKidFromTheJWK(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	file := filepath.Join(t.TempDir(), "key.jwk")
	enc := base64.RawURLEncoding
	b, _ := json.Marshal(map[string]string{
		"kty": "OKP", "crv": "Ed25519", "kid": "core-time-m2m-20261128-1",
		"d": enc.EncodeToString(priv.Seed()),
		"x": enc.EncodeToString(pub),
	})
	if err := os.WriteFile(file, b, 0o600); err != nil {
		t.Fatal(err)
	}

	p := &PrivateKeyJWT{ClientID: "core-time", KeyFile: file, Audience: testAudience}
	form := url.Values{}
	if err := p.Apply(http.Header{}, form); err != nil {
		t.Fatal(err)
	}
	set := publicSet(t, pub, "core-time-m2m-20261128-1")
	if err := verify(t, form.Get("client_assertion"), "core-time", set, testAudience, time.Now()); err != nil {
		t.Fatalf("kid from the JWK: %v", err)
	}

	mismatch := &PrivateKeyJWT{ClientID: "core-time", KeyID: "other", KeyFile: file, Audience: testAudience}
	if err := mismatch.Apply(http.Header{}, url.Values{}); err == nil {
		t.Fatal("KeyID disagreeing with the file's kid must fail")
	}

	// A JWK without kid and no KeyID has no kid at all: fail closed.
	noKid := filepath.Join(t.TempDir(), "nokid.jwk")
	writeJWK(t, noKid, priv)
	if err := (&PrivateKeyJWT{ClientID: "core-time", KeyFile: noKid, Audience: testAudience}).Apply(http.Header{}, url.Values{}); err == nil {
		t.Fatal("no kid anywhere must fail")
	}
}
