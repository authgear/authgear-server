package session

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/patrickmn/go-cache"

	portalconfig "github.com/authgear/authgear-server/pkg/portal/config"
	"github.com/authgear/authgear-server/pkg/util/clock"
)

// The cache is keyed by Host and JWKS URI, not a constant, because the portal
// and the site admin servers run in one process with separate Authgear endpoints.
var jwksCache = cache.New(5*time.Minute, 10*time.Minute)

// JWTClock adapts clock.Clock to jwt.Clock.
type JWTClock struct {
	Clock clock.Clock
}

func (c JWTClock) Now() time.Time {
	return c.Clock.NowUTC()
}

// EndpointOrigin returns scheme://host of an Authgear endpoint. It is the iss,
// and the default aud, of the JWT access tokens that endpoint issues.
func EndpointOrigin(endpoint string) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	if u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("invalid Authgear endpoint: %q", endpoint)
	}
	return (&url.URL{Scheme: u.Scheme, Host: u.Host}).String(), nil
}

type JWKSProvider struct {
	AuthgearConfig *portalconfig.AuthgearConfig
	HTTPClient     HTTPClient
}

func (p *JWKSProvider) GetJWKs(ctx context.Context) (jwk.Set, error) {
	parsedEndpoint, err := url.Parse(p.AuthgearConfig.Endpoint)
	if err != nil {
		return nil, err
	}

	// HTTP Host header includes port, so we use .Host
	httpHostHeader := parsedEndpoint.Host

	connectionEndpoint := parsedEndpoint.String()
	if p.AuthgearConfig.EndpointInternal != "" {
		connectionEndpoint = p.AuthgearConfig.EndpointInternal
	}

	jwksURI, err := url.JoinPath(connectionEndpoint, "/oauth2/jwks")
	if err != nil {
		return nil, err
	}
	cacheKey := httpHostHeader + " " + jwksURI

	if jwkIface, ok := jwksCache.Get(cacheKey); ok {
		return jwkIface.(jwk.Set), nil
	}

	req, err := http.NewRequestWithContext(ctx, "GET", jwksURI, nil)
	if err != nil {
		return nil, err
	}
	// This is the most important line.
	req.Host = httpHostHeader
	// When EndpointInternal is an HTTP URL but the public Endpoint is HTTPS,
	// PublicOriginMiddleware on the auth server would issue a 307 redirect because
	// the request scheme doesn't match the configured public_origin scheme.
	// Setting X-Forwarded-Proto to the public endpoint's scheme tells the middleware
	// that the request is already on the correct scheme, suppressing the redirect.
	// This mirrors what a TLS-terminating load balancer does when forwarding to an
	// internal HTTP backend.
	req.Header.Set("X-Forwarded-Proto", parsedEndpoint.Scheme)

	resp, err := p.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch OIDC JWKs: unexpected status code: %v", resp.StatusCode)
	}

	jwkSet, err := jwk.ParseReader(resp.Body)
	if err != nil {
		return nil, err
	}
	jwksCache.Set(cacheKey, jwkSet, 0)

	return jwkSet, nil
}
