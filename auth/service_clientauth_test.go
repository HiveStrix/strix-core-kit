package auth

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hs-javierviquez/strix-core-kit/auth/clientauth"
)

func TestServiceTokensWithPrivateKeyJWT(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	enc := base64.RawURLEncoding
	keyJSON, _ := json.Marshal(map[string]string{"kty": "OKP", "crv": "Ed25519", "d": enc.EncodeToString(priv.Seed()), "x": enc.EncodeToString(pub)})
	file := filepath.Join(t.TempDir(), "core-time")
	if err := os.WriteFile(file, keyJSON, 0o600); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, _, ok := r.BasicAuth(); ok {
			t.Error("no Basic header with private_key_jwt")
		}
		_ = r.ParseForm()
		if r.Form.Get("client_secret") != "" || r.Form.Get("client_assertion_type") != clientauth.AssertionType || r.Form.Get("client_id") != "core-time" {
			t.Errorf("form: %v", r.Form)
		}
		parts := strings.Split(r.Form.Get("client_assertion"), ".")
		if len(parts) != 3 {
			t.Errorf("assertion is not a JWS: %v", parts)
		} else if sig, err := enc.DecodeString(parts[2]); err != nil || !ed25519.Verify(pub, []byte(parts[0]+"."+parts[1]), sig) {
			t.Error("bad signature")
		}
		if r.Form.Get("grant_type") != "client_credentials" || r.Form.Get("tenant_id") != "acme" {
			t.Errorf("form: %v", r.Form)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok", "expires_in": 300})
	}))
	defer srv.Close()

	cfg := ServiceCredentials{
		TokenURL: srv.URL,
		Authenticator: &clientauth.PrivateKeyJWT{
			ClientID: "core-time", KeyID: "k1", KeyFile: file, Audience: "https://authn.example.test/oauth/token",
		},
	}
	if !cfg.Configured() {
		t.Fatal("an Authenticator alone is a configured client")
	}
	ts := NewServiceTokens(cfg)
	if tok, err := ts.Token(context.Background(), "acme", ""); err != nil || tok != "tok" {
		t.Fatalf("token = %q, err = %v", tok, err)
	}

	// A broken key means no request at all.
	cfg.Authenticator = &clientauth.PrivateKeyJWT{ClientID: "core-time", KeyID: "k1", KeyFile: file + ".missing", Audience: "a"}
	if _, err := NewServiceTokens(cfg).Token(context.Background(), "acme", ""); err == nil {
		t.Fatal("missing key file must fail closed")
	}
}
