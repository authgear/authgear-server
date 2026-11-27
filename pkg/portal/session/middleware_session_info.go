package session

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"

	"github.com/authgear/authgear-server/pkg/api/model"
	portalconfig "github.com/authgear/authgear-server/pkg/portal/config"
	"github.com/authgear/authgear-server/pkg/util/clock"
	"github.com/authgear/authgear-server/pkg/util/duration"
	"github.com/authgear/authgear-server/pkg/util/jwtutil"
)

type SessionInfoMiddleware struct {
	AuthgearConfig *portalconfig.AuthgearConfig
	JWKS           *JWKSProvider
	Clock          clock.Clock
}

func (m *SessionInfoMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch m.AuthgearConfig.WebSDKSessionType {
		case "refresh_token":
			m.handleAuthorizationHeader(next, w, r)
		case "cookie":
			fallthrough
		default:
			m.handleCookie(next, w, r)
		}
	})
}

func (m *SessionInfoMiddleware) handleAuthorizationHeader(next http.Handler, w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	jwkSet, err := m.JWKS.GetJWKs(ctx)
	if err != nil {
		panic(err)
	}
	audience, err := EndpointOrigin(m.AuthgearConfig.Endpoint)
	if err != nil {
		panic(err)
	}

	var sessionInfo *model.SessionInfo
	authorization := r.Header.Get("Authorization")
	if authorization == "" {
		// keep sessionInfo as nil. It means no session.
	} else {
		sessionInfo = m.jwtToSessionInfo(jwkSet, audience, r.Header)
	}

	r = r.WithContext(WithSessionInfo(ctx, sessionInfo))
	next.ServeHTTP(w, r)
}

// jwtToSessionInfo accepts only a JWT access token whose aud contains audience.
// An opaque access token fails the typ check below; do not add a fallback for it.
func (m *SessionInfoMiddleware) jwtToSessionInfo(jwkSet jwk.Set, audience string, header http.Header) (sessionInfo *model.SessionInfo) {
	// Initialize to zero value.
	// Zero value means invalid session.
	sessionInfo = &model.SessionInfo{}

	authorization := header.Get("Authorization")
	const bearerPrefix = "Bearer "
	if !strings.HasPrefix(authorization, bearerPrefix) {
		return
	}
	rawToken := authorization[len(bearerPrefix):]

	// Only accept JWT access tokens (typ: "at+jwt"). Reject id_tokens (typ: "JWT")
	// and any other token type to prevent token confusion.
	hdr, _, err := jwtutil.SplitWithoutVerify([]byte(rawToken))
	if err != nil || hdr.Type() != "at+jwt" {
		return
	}

	token, err := jwt.ParseString(rawToken,
		jwt.WithVerify(true),
		jwt.WithKeySet(jwkSet),
		jwt.WithClock(JWTClock{m.Clock}),
		jwt.WithAcceptableSkew(duration.ClockSkew),
		jwt.WithAudience(audience),
	)
	if err != nil {
		return
	}

	sessionInfo.UserID = token.Subject()

	anonymousIface, ok := token.Get(string(model.ClaimUserIsAnonymous))
	if !ok {
		panic(fmt.Errorf("expected claim to be present: %v", model.ClaimUserIsAnonymous))
	}
	sessionInfo.UserAnonymous = anonymousIface.(bool)

	isVerifiedIface, ok := token.Get(string(model.ClaimUserIsVerified))
	if !ok {
		panic(fmt.Errorf("expected claim to be present: %v", model.ClaimUserIsVerified))
	}
	sessionInfo.UserVerified = isVerifiedIface.(bool)

	canReauthenticate, ok := token.Get(string(model.ClaimUserCanReauthenticate))
	if !ok {
		panic(fmt.Errorf("expected claim to be present: %v", model.ClaimUserCanReauthenticate))
	}
	sessionInfo.UserCanReauthenticate = canReauthenticate.(bool)

	// auth_time is newly added to at+jwt, so it may not be present.
	if authTimeIface, ok := token.Get(string(model.ClaimAuthTime)); ok {
		switch v := authTimeIface.(type) {
		case float64:
			sessionInfo.AuthenticatedAt = time.Unix(int64(v), 0).UTC()
		case int64:
			sessionInfo.AuthenticatedAt = time.Unix(v, 0).UTC()
		default:
			panic(fmt.Errorf("unexpected type: %v %T", model.ClaimAuthTime, authTimeIface))
		}
	}

	// amr is newly added to at+jwt, so it may not be present.
	if amrIface, ok := token.Get(string(model.ClaimAMR)); ok {
		amrSlice := amrIface.([]any)
		for _, amrValue := range amrSlice {
			amrStr := amrValue.(string)
			sessionInfo.SessionAMR = append(sessionInfo.SessionAMR, amrStr)
		}
	}

	rolesIface, ok := token.Get(string(model.ClaimAuthgearRoles))
	if !ok {
		panic(fmt.Errorf("expected claim to be present: %v", model.ClaimAuthgearRoles))
	}
	rolesSlice := rolesIface.([]any)
	for _, roleIface := range rolesSlice {
		role := roleIface.(string)
		sessionInfo.EffectiveRoles = append(sessionInfo.EffectiveRoles, role)
	}

	sessionInfo.IsValid = true
	return
}

func (m *SessionInfoMiddleware) handleCookie(next http.Handler, w http.ResponseWriter, r *http.Request) {
	sessionInfo, err := model.NewSessionInfoFromHeaders(r.Header)
	if err != nil {
		panic(err)
	}

	r = r.WithContext(WithSessionInfo(r.Context(), sessionInfo))
	next.ServeHTTP(w, r)
}
