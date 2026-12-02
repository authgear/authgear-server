package mcp

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/lestrrat-go/jwx/v2/jwt"

	portalconfig "github.com/authgear/authgear-server/pkg/portal/config"
	"github.com/authgear/authgear-server/pkg/portal/session"
	"github.com/authgear/authgear-server/pkg/util/clock"
	"github.com/authgear/authgear-server/pkg/util/duration"
	"github.com/authgear/authgear-server/pkg/util/jwtutil"
)

var ErrInvalidToken = errors.New("invalid MCP access token")

type AccessToken struct {
	UserID   string
	ClientID string
	Scopes   []string
}

func (t *AccessToken) HasScope(scope string) bool {
	return slices.Contains(t.Scopes, scope)
}

type TokenVerifier struct {
	AuthgearConfig *portalconfig.AuthgearConfig
	JWKS           *session.JWKSProvider
	Clock          clock.Clock
}

// Verify accepts only a JWT access token issued by the portal's Authgear
// project for resourceURI. An opaque access token is never accepted.
func (v *TokenVerifier) Verify(ctx context.Context, rawToken string, resourceURI string) (*AccessToken, error) {
	hdr, _, err := jwtutil.SplitWithoutVerify([]byte(rawToken))
	if err != nil || hdr.Type() != "at+jwt" {
		return nil, ErrInvalidToken
	}

	jwkSet, err := v.JWKS.GetJWKs(ctx)
	if err != nil {
		return nil, err
	}

	issuer, err := session.EndpointOrigin(v.AuthgearConfig.Endpoint)
	if err != nil {
		return nil, err
	}

	token, err := jwt.ParseString(rawToken,
		jwt.WithVerify(true),
		jwt.WithKeySet(jwkSet),
		jwt.WithClock(session.JWTClock{Clock: v.Clock}),
		jwt.WithAcceptableSkew(duration.ClockSkew),
		jwt.WithIssuer(issuer),
		jwt.WithAudience(resourceURI),
		jwt.WithRequiredClaim(jwt.ExpirationKey),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}

	if token.Subject() == "" {
		return nil, ErrInvalidToken
	}

	var scopes []string
	if scopeIface, ok := token.Get("scope"); ok {
		scopeStr, ok := scopeIface.(string)
		if !ok {
			return nil, ErrInvalidToken
		}
		scopes = strings.Fields(scopeStr)
	}

	// Authgear sets client_id on every JWT access token.
	clientIDIface, ok := token.Get("client_id")
	if !ok {
		return nil, ErrInvalidToken
	}
	clientID, ok := clientIDIface.(string)
	if !ok || clientID == "" {
		return nil, ErrInvalidToken
	}

	return &AccessToken{
		UserID:   token.Subject(),
		ClientID: clientID,
		Scopes:   scopes,
	}, nil
}
