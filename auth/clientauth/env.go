package clientauth

import (
	"fmt"
	"os"
	"strings"
)

// DefaultIssuer is the public issuer of protocols, the same default the Cores
// use for CORE_<KEY>_ISSUER.
const DefaultIssuer = "https://authn.strixapps.com"

// FromEnv builds the Authenticator for a Core from its environment. prefix is
// the Core's env prefix, e.g. "CORE_TIME":
//
//	<prefix>_CLIENT_ID        the registered client
//	<prefix>_CLIENT_AUTH      "secret" (default) or "private_key_jwt"
//	<prefix>_CLIENT_SECRET    secret mode
//	<prefix>_CLIENT_KEY_FILE  private_key_jwt mode: key file (JWK or PEM PKCS#8)
//	<prefix>_CLIENT_KEY_ID    private_key_jwt mode, optional: kid of the public
//	                          key; empty takes the kid inside the JWK file
//	                          (what the control plane writes)
//	<prefix>_ISSUER           public issuer of protocols (the Cores already read
//	                          it to verify tokens); the audience is
//	                          <issuer>/oauth/token
//
// It returns (nil, nil) when the client is not configured in secret mode (no
// client id or no secret), which auth.NewServiceTokens treats as "no service
// identity". A half-configured private_key_jwt (mode set, id, key file or kid
// missing) is an error, never a fallback to the secret.
func FromEnv(prefix string) (Authenticator, error) {
	get := func(name string) string { return strings.TrimSpace(os.Getenv(prefix + "_" + name)) }
	id := get("CLIENT_ID")
	switch mode := get("CLIENT_AUTH"); mode {
	case "", "secret":
		if id == "" || get("CLIENT_SECRET") == "" {
			return nil, nil
		}
		return SecretBasic{ClientID: id, Secret: get("CLIENT_SECRET")}, nil
	case "private_key_jwt":
		if id == "" || get("CLIENT_KEY_FILE") == "" {
			return nil, fmt.Errorf("clientauth: %[1]s_CLIENT_AUTH=private_key_jwt needs %[1]s_CLIENT_ID and %[1]s_CLIENT_KEY_FILE", prefix)
		}
		issuer := get("ISSUER")
		if issuer == "" {
			issuer = DefaultIssuer
		}
		return &PrivateKeyJWT{
			ClientID: id,
			KeyID:    get("CLIENT_KEY_ID"),
			KeyFile:  get("CLIENT_KEY_FILE"),
			Audience: strings.TrimRight(issuer, "/") + "/oauth/token",
		}, nil
	default:
		return nil, fmt.Errorf("clientauth: %s_CLIENT_AUTH must be secret or private_key_jwt, got %q", prefix, mode)
	}
}
