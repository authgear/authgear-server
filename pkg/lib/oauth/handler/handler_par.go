package handler

//go:generate go tool mockgen -source=handler_par.go -destination=handler_par_mock_test.go -package handler_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/oauth"
	"github.com/authgear/authgear-server/pkg/lib/oauth/par"
	"github.com/authgear/authgear-server/pkg/lib/oauth/protocol"
	"github.com/authgear/authgear-server/pkg/lib/ratelimit"
	"github.com/authgear/authgear-server/pkg/util/httputil"
	"github.com/authgear/authgear-server/pkg/util/pkce"
	"github.com/authgear/authgear-server/pkg/util/slice"
	"github.com/authgear/authgear-server/pkg/util/slogutil"
)

var PushedAuthorizationRequestHandlerLogger = slogutil.NewLogger("handler-par")

type PushedAuthorizationRequestHandlerRateLimiter interface {
	Allow(ctx context.Context, spec ratelimit.BucketSpec) (*ratelimit.FailedReservation, error)
}

type PushedAuthorizationRequestStore interface {
	Save(ctx context.Context, entry *par.Entry) error
}

// PushedAuthorizationRequestHandler implements POST /oauth2/par.
// See docs/specs/oidc.md § Pushed Authorization Request.
type PushedAuthorizationRequestHandler struct {
	Database               AuthorizationHandlerDatabase
	OAuthClientCredentials *config.OAuthClientCredentials
	ClientResolver         OAuthClientResolver
	IDTokenIssuer          IDTokenIssuer
	ResourceScopeService   ResourceAccessPolicyService
	RateLimiter            PushedAuthorizationRequestHandlerRateLimiter
	Store                  PushedAuthorizationRequestStore
	RemoteIP               httputil.RemoteIP
}

func (h *PushedAuthorizationRequestHandler) Handle(ctx context.Context, req *http.Request, r protocol.AuthorizationRequest) httputil.Result {
	logger := PushedAuthorizationRequestHandlerLogger.GetLogger(ctx)
	errorResult := func(err error) httputil.Result {
		var oauthError *protocol.OAuthProtocolError
		resultErr := tokenResultError{}
		if errors.As(err, &oauthError) {
			resultErr.StatusCode = oauthError.StatusCode
			resultErr.Response = oauthError.Response
		} else {
			logger.WithError(err).Error(ctx, "pushed authorization request handler failed")
			resultErr.Response = protocol.NewErrorResponse("server_error", "internal server error")
			resultErr.InternalError = true
		}
		return resultErr
	}

	if err := checkRateLimit(ctx, h.RateLimiter, NewBucketSpecOAuthAuthorizePerIP(string(h.RemoteIP))); err != nil {
		return errorResult(err)
	}

	// The body takes precedence over the Authorization header, as at the token endpoint.
	usedBasicAuth := false
	if r.ClientID() == "" && r["client_secret"] == "" {
		clientID, clientSecret, ok, err := parseClientBasicAuth(req)
		if err != nil {
			return errorResult(err)
		}
		if ok {
			usedBasicAuth = true
			r["client_id"] = clientID
			r["client_secret"] = clientSecret
		}
	}

	// RFC 6749 Section 5.2: invalid_client is 400, unless the client
	// authenticated with the Authorization header, which gets 401 and the scheme.
	invalidClient := func(description string) httputil.Result {
		result := tokenResultError{
			StatusCode: http.StatusBadRequest,
			Response:   protocol.NewErrorResponse("invalid_client", description),
		}
		if usedBasicAuth {
			result.StatusCode = http.StatusUnauthorized
			result.WWWAuthenticate = `Basic realm="authgear"`
		}
		return result
	}

	// CIMD clients are not resolved here: they are third-party, which is
	// rejected below, so this endpoint makes no outbound request.
	ctx, client := resolveClient(ctx, h.ClientResolver, r.ClientID())
	if client == nil {
		return invalidClient("invalid client ID")
	}

	// A pushed request can only create an Authentication Flow, which runs in
	// the client's own native UI. There is no browser page to show a consent
	// screen on, and the flow grants the authorization without asking, as
	// /oauth2/consent does only for first-party clients. A third-party client
	// is not trusted with the user's credentials either, and here it would
	// collect them in its own UI.
	//
	// To support third-party clients here:
	//  1. Add a way to ask the user for consent (a flow step or a browser hop),
	//     and have the code issuer call Authorizations.Check instead of
	//     CheckAndGrant until the user consents.
	//  2. Resolve CIMD clients (CIMDService.EnsureClientResolved), which this
	//     endpoint skips.
	//  3. Repeat the third-party checks in the create-flow handler and in
	//     AuthenticationFlowCodeService.
	//  4. Change the spec, which rejects third-party clients.
	if client.IsThirdParty() {
		return errorResult(protocol.NewError("unauthorized_client", "third-party clients are not allowed"))
	}
	// This also rejects M2M clients, as the authorization endpoint does.
	if !slice.ContainsString(oauth.GetAllowedGrantTypes(client), oauth.AuthorizationCodeGrantType) {
		return errorResult(protocol.NewError("unauthorized_client", fmt.Sprintf("this client's grant types do not include %s", oauth.AuthorizationCodeGrantType)))
	}

	if client.IsConfidential() {
		if r["client_secret"] == "" {
			return invalidClient("client secret is required")
		}
		if _, err := validateClientSecret(h.OAuthClientCredentials, client, r["client_secret"]); err != nil {
			var oauthError *protocol.OAuthProtocolError
			if errors.As(err, &oauthError) {
				return invalidClient(oauthError.Response["error_description"])
			}
			return errorResult(err)
		}
	}
	// The secret must never reach Redis.
	delete(r, "client_secret")

	if err := validatePushedAuthorizationRequest(client, h.IDTokenIssuer, r); err != nil {
		return errorResult(err)
	}

	err := h.Database.ReadOnly(ctx, func(ctx context.Context) error {
		_, known, granted, err := validateAuthorizationResource(ctx, h.Database, h.IDTokenIssuer.Iss(), h.ResourceScopeService, client, r)
		if err != nil {
			return err
		}
		return narrowScopes(client, r, known, granted)
	})
	if err != nil {
		return errorResult(err)
	}

	entry := par.NewEntry(r)
	if err := h.Store.Save(ctx, entry); err != nil {
		return errorResult(err)
	}

	return parResultCreated{
		RequestURI: entry.RequestURI(),
		ExpiresIn:  int(par.Lifetime.Seconds()),
	}
}

func validatePushedAuthorizationRequest(client *config.OAuthClientConfig, idTokenIssuer IDTokenIssuer, r protocol.AuthorizationRequest) error {
	if r["request_uri"] != "" {
		return protocol.NewError("invalid_request", "request_uri must not be present")
	}
	if !r.ResponseType().Equal(CodeResponseType) {
		return protocol.NewError("unsupported_response_type", "response_type must be code")
	}
	if r.RedirectURI() != "" {
		return protocol.NewError("invalid_request", "redirect_uri must not be present")
	}
	if r.ResponseMode() != "" {
		return protocol.NewError("invalid_request", "response_mode must not be present")
	}
	if slice.ContainsString(r.Prompt(), "none") {
		return protocol.NewError("invalid_request", "prompt=none is not supported")
	}
	if len(r.Scope()) == 0 {
		return protocol.NewError("invalid_request", "scope is required")
	}
	if r.CodeChallenge() == "" {
		return protocol.NewError("invalid_request", "PKCE code challenge is required")
	}
	if r.CodeChallengeMethod() != string(pkce.CodeChallengeMethodS256) {
		return protocol.NewError("invalid_request", "only 'S256' PKCE transform is supported")
	}
	if r.SSOEnabled() && client.MaxConcurrentSession == 1 {
		return protocol.NewError("invalid_request", "'sso_enabled' must be false if config 'x_max_concurrent_session' is 1")
	}
	// Verify the hint now. Creating the flow verifies it again, but by then
	// the request_uri is the only thing the client holds.
	if idTokenHint, ok := r.IDTokenHint(); ok {
		if _, err := idTokenIssuer.VerifyIDToken(idTokenHint); err != nil {
			return protocol.NewError("invalid_request", "invalid id_token_hint")
		}
	}
	return nil
}
