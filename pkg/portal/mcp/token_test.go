package mcp

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jws"
	"github.com/lestrrat-go/jwx/v2/jwt"
	. "github.com/smartystreets/goconvey/convey"

	portalconfig "github.com/authgear/authgear-server/pkg/portal/config"
	"github.com/authgear/authgear-server/pkg/portal/session"
	"github.com/authgear/authgear-server/pkg/util/clock"
	"github.com/authgear/authgear-server/pkg/util/jwtutil"
)

func TestTokenVerifier(t *testing.T) {
	Convey("TokenVerifier", t, func() {
		rawKey, err := rsa.GenerateKey(rand.Reader, 2048)
		So(err, ShouldBeNil)
		privKey, err := jwk.FromRaw(rawKey)
		So(err, ShouldBeNil)
		_ = privKey.Set(jwk.KeyIDKey, "key-1")
		_ = privKey.Set(jwk.AlgorithmKey, jwa.RS256.String())
		pubKey, err := privKey.PublicKey()
		So(err, ShouldBeNil)
		pubSet := jwk.NewSet()
		_ = pubSet.AddKey(pubKey)

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(pubSet)
		}))
		defer server.Close()

		issuer := server.URL
		resourceURI := "https://portal.example.com/api/mcp"
		now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

		cfg := &portalconfig.AuthgearConfig{Endpoint: issuer}
		verifier := &TokenVerifier{
			AuthgearConfig: cfg,
			JWKS: &session.JWKSProvider{
				AuthgearConfig: cfg,
				HTTPClient:     session.HTTPClient{Client: server.Client()},
			},
			Clock: clock.NewMockClockAtTime(now),
		}

		type claims map[string]any
		validClaims := func() claims {
			return claims{
				jwt.IssuerKey:     issuer,
				jwt.SubjectKey:    "user-1",
				jwt.AudienceKey:   []string{resourceURI},
				jwt.ExpirationKey: now.Add(time.Hour).Unix(),
				jwt.IssuedAtKey:   now.Add(-time.Minute).Unix(),
				"client_id":       "https://mcp-client.example.com/client.json",
				"scope":           "openid projects:read projects:write",
			}
		}
		sign := func(typ string, c claims) string {
			token := jwt.New()
			for k, v := range c {
				_ = token.Set(k, v)
			}
			hdr := jws.NewHeaders()
			_ = hdr.Set("typ", typ)
			signed, err := jwtutil.SignWithHeader(token, hdr, jwa.RS256, privKey)
			So(err, ShouldBeNil)
			return string(signed)
		}
		verify := func(raw string) (*AccessToken, error) {
			return verifier.Verify(context.Background(), raw, resourceURI)
		}
		shouldBeInvalid := func(raw string) {
			_, err := verify(raw)
			So(errors.Is(err, ErrInvalidToken), ShouldBeTrue)
		}

		Convey("accepts a valid MCP access token", func() {
			token, err := verify(sign("at+jwt", validClaims()))
			So(err, ShouldBeNil)
			So(token.UserID, ShouldEqual, "user-1")
			So(token.ClientID, ShouldEqual, "https://mcp-client.example.com/client.json")
			So(token.Scopes, ShouldResemble, []string{"openid", "projects:read", "projects:write"})
			So(token.HasScope(ScopeProjectsWrite), ShouldBeTrue)
		})

		Convey("accepts a token without scope", func() {
			c := validClaims()
			delete(c, "scope")
			token, err := verify(sign("at+jwt", c))
			So(err, ShouldBeNil)
			So(token.HasScope(ScopeProjectsRead), ShouldBeFalse)
		})

		Convey("rejects an opaque access token", func() {
			shouldBeInvalid("Jt3dZ0vb2cA1lH8Qx7wE9rKmN4pS6uYz")
		})

		Convey("rejects a token whose typ is not at+jwt", func() {
			shouldBeInvalid(sign("JWT", validClaims()))
		})

		Convey("rejects a token from another issuer", func() {
			c := validClaims()
			c[jwt.IssuerKey] = "https://evil.example.com"
			shouldBeInvalid(sign("at+jwt", c))
		})

		Convey("rejects a first-party token for the authorization server", func() {
			c := validClaims()
			c[jwt.AudienceKey] = []string{issuer}
			shouldBeInvalid(sign("at+jwt", c))
		})

		Convey("rejects a token bound to another resource", func() {
			c := validClaims()
			c[jwt.AudienceKey] = []string{"https://api.example.com"}
			shouldBeInvalid(sign("at+jwt", c))
		})

		Convey("rejects an expired token", func() {
			c := validClaims()
			c[jwt.ExpirationKey] = now.Add(-time.Hour).Unix()
			shouldBeInvalid(sign("at+jwt", c))
		})

		Convey("rejects a token without exp", func() {
			c := validClaims()
			delete(c, jwt.ExpirationKey)
			shouldBeInvalid(sign("at+jwt", c))
		})

		Convey("rejects a token without sub", func() {
			c := validClaims()
			delete(c, jwt.SubjectKey)
			shouldBeInvalid(sign("at+jwt", c))
		})

		Convey("rejects a token without client_id", func() {
			c := validClaims()
			delete(c, "client_id")
			shouldBeInvalid(sign("at+jwt", c))
		})

		Convey("rejects a token signed by another key", func() {
			otherRaw, err := rsa.GenerateKey(rand.Reader, 2048)
			So(err, ShouldBeNil)
			otherKey, err := jwk.FromRaw(otherRaw)
			So(err, ShouldBeNil)
			_ = otherKey.Set(jwk.KeyIDKey, "key-1")
			token := jwt.New()
			for k, v := range validClaims() {
				_ = token.Set(k, v)
			}
			hdr := jws.NewHeaders()
			_ = hdr.Set("typ", "at+jwt")
			signed, err := jwtutil.SignWithHeader(token, hdr, jwa.RS256, otherKey)
			So(err, ShouldBeNil)
			shouldBeInvalid(string(signed))
		})
	})
}
