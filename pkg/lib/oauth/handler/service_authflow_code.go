package handler

import (
	"context"
	"errors"

	"github.com/authgear/authgear-server/pkg/api/apierrors"
	authflow "github.com/authgear/authgear-server/pkg/lib/authenticationflow"
	"github.com/authgear/authgear-server/pkg/lib/authn/authenticationinfo"
	"github.com/authgear/authgear-server/pkg/lib/oauth/oauthsession"
	"github.com/authgear/authgear-server/pkg/lib/oauth/protocol"
	"github.com/authgear/authgear-server/pkg/lib/session"
)

// AuthenticationFlowCodeService issues the code of an Authentication Flow
// created with an authorization request.
// See docs/specs/oidc.md § Code from an Authentication Flow.
type AuthenticationFlowCodeService struct {
	Database                  AuthorizationHandlerDatabase
	IDTokenIssuer             IDTokenIssuer
	ResourceScopeService      ResourceAccessPolicyService
	ClientResolver            OAuthClientResolver
	UIInfoResolver            UIInfoResolver
	OAuthSessionService       OAuthSessionService
	AuthenticationInfoService AuthenticationInfoService
	Authorizations            AuthorizationService
	CodeGrantService          TokenHandlerCodeGrantService
}

// IssueCodeForAuthenticationFlow does what /oauth2/consent does for a
// first-party client, without the redirect.
func (s *AuthenticationFlowCodeService) IssueCodeForAuthenticationFlow(
	ctx context.Context,
	oauthSessionID string,
	authInfoEntry *authenticationinfo.Entry,
) (string, error) {
	entry, err := s.OAuthSessionService.Get(ctx, oauthSessionID)
	if err != nil {
		if errors.Is(err, oauthsession.ErrNotFound) {
			return "", authflow.ErrOAuthSessionExpired
		}
		return "", err
	}
	if !entry.T.FromPushedAuthorizationRequest {
		return "", errors.New("oauth session is not from a pushed authorization request")
	}

	r := entry.T.AuthorizationRequest
	ctx, client := resolveClient(ctx, s.ClientResolver, r.ClientID())
	if client == nil || client.IsThirdParty() {
		return "", authflow.ErrOAuthRequestInvalid.NewWithInfo("invalid client", apierrors.Details{"error": "unauthorized_client"})
	}

	// Narrow again: the access policy may have changed since /oauth2/par.
	resourceID, known, granted, err := validateAuthorizationResource(ctx, s.Database, s.IDTokenIssuer.Iss(), s.ResourceScopeService, client, r)
	if err != nil {
		return "", toAuthflowOAuthError(err)
	}
	if err := narrowScopes(client, r, known, granted); err != nil {
		return "", toAuthflowOAuthError(err)
	}

	uiInfo, _, err := s.UIInfoResolver.ResolveForAuthorizationEndpoint(ctx, client, r)
	if err != nil {
		return "", err
	}
	if uiInfo.UserIDHint != "" && authInfoEntry.T.UserID != uiInfo.UserIDHint {
		return "", authflow.ErrDifferentUserID
	}

	// The client is first-party, so the authorization is granted without
	// asking, as /oauth2/consent does.
	authz, err := s.Authorizations.CheckAndGrant(ctx, r.ClientID(), authInfoEntry.T.UserID, resourceID, r.Scope())
	if err != nil {
		return "", toAuthflowOAuthError(err)
	}

	// The flow created no IdP session, so the session type and ID are empty,
	// unless a reauth flow recorded the hinted session.
	code, _, err := s.CodeGrantService.CreateCodeGrant(ctx, &CreateCodeGrantOptions{
		Authorization:        authz,
		SessionType:          session.Type(authInfoEntry.T.AuthenticatedBySessionType),
		SessionID:            authInfoEntry.T.AuthenticatedBySessionID,
		AuthenticationInfo:   authInfoEntry.T,
		RedirectURI:          "",
		AuthorizationRequest: r,
		DPoPJKT:              r.DPoPJKT(),
	})
	if err != nil {
		return "", err
	}

	return code, nil
}

// DeleteConsumedState deletes the OAuth session and the authentication info
// entry the code was issued from. They are Redis keys, which the transaction
// that issued the code does not cover, so this runs after it commits.
func (s *AuthenticationFlowCodeService) DeleteConsumedState(
	ctx context.Context,
	oauthSessionID string,
	authInfoEntry *authenticationinfo.Entry,
) error {
	sessionErr := s.OAuthSessionService.Delete(ctx, oauthSessionID)
	infoErr := s.AuthenticationInfoService.Delete(ctx, authInfoEntry.ID)
	return errors.Join(sessionErr, infoErr)
}

// toAuthflowOAuthError returns an OAuth error as a 400 with the error in info.
func toAuthflowOAuthError(err error) error {
	var oauthErr *protocol.OAuthProtocolError
	if errors.As(err, &oauthErr) {
		return authflow.ErrOAuthRequestInvalid.NewWithInfo(
			oauthErr.Response["error_description"],
			apierrors.Details{"error": oauthErr.Response["error"]},
		)
	}
	return err
}
