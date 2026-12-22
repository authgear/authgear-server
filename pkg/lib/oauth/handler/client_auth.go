package handler

import (
	"crypto/subtle"
	"net/http"
	"net/url"

	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/oauth/protocol"
)

// parseClientBasicAuth reads client credentials from HTTP Basic auth.
// ok is false when the request has no Authorization header of that scheme.
func parseClientBasicAuth(req *http.Request) (clientID string, clientSecret string, ok bool, err error) {
	username, password, ok := req.BasicAuth()
	if !ok {
		return "", "", false, nil
	}
	// RFC 6749 Appendix B: client_id and client_secret are encoded with
	// application/x-www-form-urlencoded before being used in HTTP Basic auth.
	clientID, err = url.QueryUnescape(username)
	if err != nil {
		return "", "", false, protocol.NewError("invalid_request", "invalid client_id in Authorization header")
	}
	clientSecret, err = url.QueryUnescape(password)
	if err != nil {
		return "", "", false, protocol.NewError("invalid_request", "invalid client_secret in Authorization header")
	}
	return clientID, clientSecret, true, nil
}

func validateClientSecret(credentials *config.OAuthClientCredentials, client *config.OAuthClientConfig, clientSecret string) (maskedSecret string, err error) {
	credentialsItem, ok := credentials.Lookup(client.ClientID)
	if !ok {
		return "", protocol.NewError("invalid_request", "client secret is not supported for the client")
	}

	keys := credentialsItem.Keys()
	for _, secret := range keys {
		if subtle.ConstantTimeCompare([]byte(clientSecret), secret.Key) == 1 {
			maskedSecret = secret.Mask()
			break
		}
	}
	if maskedSecret == "" {
		return "", protocol.NewError("invalid_request", "invalid client secret")
	}

	return maskedSecret, nil
}
