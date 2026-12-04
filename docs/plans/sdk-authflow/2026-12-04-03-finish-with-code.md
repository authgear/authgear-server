# SDK Authflow Part 3 — Finish with a `code`, and exchange it

ref DEV-4074

## 1. Goal / Scope

A flow created with a `request_uri` ([Part 2](./2026-12-04-02-create-flow-with-request-uri.md))
finishes with an authorization `code` instead of a `finish_redirect_uri`
([Finish response](../../specs/authentication-flow-api-reference.md#finish-response)).
The client exchanges the code at the token endpoint
([Code from an Authentication Flow](../../specs/oidc.md#code-from-an-authentication-flow)).

In scope:

- Issuing the code when the flow finishes. This does what `/oauth2/consent`
  does for a first-party client after Auth UI finishes a flow: grant the
  authorization, then create a code grant.
- The finish response `{"code": "..."}`.
- Confirming, with tests, that the token endpoint already enforces the spec's
  two rules for this code. No token endpoint code changes (§3.5).

## 2. Config Model and Schema

None.

## 3. Runtime Flow

### 3.1 Where the flow finishes today

`authenticationflow.Service` finishes a flow in three places:
`createNewFlowWithSession`, `FeedInput` and `FeedSyntheticInput`. Each one:

1. computes `flowAction` through `getFlowAction` inside `Database.ReadOnly`.
   At EOF that is a `DataFinishRedirectURI`.
2. on EOF, runs `finishFlow` (apply all effects, collect cookies) in `Database.WithTx`.
3. deletes the authflow session and the flow from the store.

The flow is deleted at the end, so a finished state is returned only once, in
the response to the input that finished it. The code is therefore created
exactly once, in step 2, and returned in that response.

### 3.2 Authflow side — `pkg/lib/authenticationflow`

`output.go`:

```go
type DataFinishCode struct {
	Code string `json:"code"`
}

var _ Data = &DataFinishCode{}

func (*DataFinishCode) Data() {}
```

`service.go`:

```go
type OAuthCodeIssuer interface {
	IssueCodeForAuthenticationFlow(ctx context.Context, oauthSessionID string, authInfoEntry *authenticationinfo.Entry) (code string, err error)
}

type Service struct {
	// existing fields
	OAuthCodeIssuer OAuthCodeIssuer
}
```

The three EOF blocks are identical today, so they are replaced with one call:

```go
// finish finishes flow and, for a flow created with an authorization
// request, replaces the finish data of flowAction with a code.
func (s *Service) finish(ctx context.Context, session *Session, flow *Flow, flowAction *FlowAction) (cookies []*http.Cookie, err error)
```

Call sequence:

1. `s.Database.WithTx(ctx, func(ctx) error { ... })`, which runs:
   1. `cookies, err = s.finishFlow(ctx, flow)` (unchanged).
   2. If `session.FinishWithOAuthCode`:
      1. `e, ok := GetAuthenticationInfoEntry(ctx, s.Deps, NewFlows(flow))`.
         `!ok` → return `ErrNoAuthenticationInfo` (below). Every flow type that
         Part 2 accepts ends with `NodeDoCreateSession` or
         `NodeDidReauthenticate`, which both carry an entry, so this is an
         internal error.
      2. `code, err := s.OAuthCodeIssuer.IssueCodeForAuthenticationFlow(ctx, session.OAuthSessionID, e)`.
      3. `flowAction.Data = &DataFinishCode{Code: code}`.
2. `s.Store.DeleteSession(ctx, session)`, then `s.Store.DeleteFlow(ctx, flow)` (unchanged).

Issuing the code inside the same transaction means that the authorization
grant and the flow's own database effects commit or roll back together.

```go
var ErrNoAuthenticationInfo = errors.New("authentication flow finished without authentication info")
```

It is a plain error, not an API error: it can only be a server bug, and it is
reported as `500`.

`getFlowAction` is unchanged. For such a flow it still builds a
`DataFinishRedirectURI`, which `finish` replaces. The redirect URI is never sent.

### 3.3 OAuth side — `pkg/lib/oauth/handler/service_authflow_code.go` (new)

```go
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

func (s *AuthenticationFlowCodeService) IssueCodeForAuthenticationFlow(
	ctx context.Context,
	oauthSessionID string,
	authInfoEntry *authenticationinfo.Entry,
) (string, error)
```

All of these interfaces exist in the package. `TokenHandlerCodeGrantService` is the existing interface with `CreateCodeGrant`, which `*CodeGrantService` is already bound to. `pkg/lib/oauth/handler` may
import `pkg/lib/authenticationflow`: `authenticationflow` does not depend on
`oauth/handler`, so there is no cycle.

Call sequence. It mirrors `doHandleConsentRequest` for a first-party client,
without the redirect:

1. `entry, err := s.OAuthSessionService.Get(ctx, oauthSessionID)`.
   `oauthsession.ErrNotFound` → `authflow.ErrOAuthSessionExpired` (below).
2. `!entry.T.FromPushedAuthorizationRequest` → a plain error. The authflow
   service only calls this method for sessions Part 2 created.
3. `r := entry.T.AuthorizationRequest`.
   `ctx, client := resolveClient(ctx, s.ClientResolver, r.ClientID())`.
   `client == nil || client.IsThirdParty()` → `authflow.ErrOAuthRequestInvalid`.
4. `resourceID, known, granted, err := validateAuthorizationResource(ctx, s.Database, s.IDTokenIssuer.Iss(), s.ResourceScopeService, client, r)`,
   then `narrowScopes(client, r, known, granted)`. As at consent, this narrows
   again because the access policy may have changed since the push.
   `validateAuthorizationResource` is the Part 1 extraction.
5. `uiInfo, _, err := s.UIInfoResolver.ResolveForAuthorizationEndpoint(ctx, client, r)`.
   `uiInfo.UserIDHint != "" && authInfoEntry.T.UserID != uiInfo.UserIDHint` →
   `authflow.ErrDifferentUserID` (existing). This is the same `id_token_hint`
   check that `doHandleConsentRequest` makes before it issues a code.
6. `authz, err := s.Authorizations.CheckAndGrant(ctx, r.ClientID(), authInfoEntry.T.UserID, resourceID, r.Scope())`.
   Always `CheckAndGrant`: the client is first-party, which is what
   `autoGrantAuthz` means at consent.
7. `code, _, err := s.CodeGrantService.CreateCodeGrant(ctx, &CreateCodeGrantOptions{...})`:
   - `Authorization: authz`
   - `SessionType` and `SessionID` from `authInfoEntry.T.AuthenticatedBySessionType` and
     `authInfoEntry.T.AuthenticatedBySessionID`, as at consent. Both are empty
     here, since the flow created no IdP session.
   - `AuthenticationInfo: authInfoEntry.T`. It carries `IDTokenHintSID` when a
     reauth flow verified the hinted user (`NodeDidReauthenticate`), and
     `ShouldFireAuthenticatedEventWhenIssueOfflineGrant` for login.
   - `RedirectURI: ""`. The code is not delivered by redirect (§3.5).
   - `AuthorizationRequest: r`
   - `DPoPJKT: r.DPoPJKT()`
8. Best effort, as `doHandleConsent` does after a code is issued: delete the
   OAuth session (`s.OAuthSessionService.Delete`) and the authentication info
   entry (`s.AuthenticationInfoService.Delete`). A failure is logged with
   `logger.WithError(err).Warn(...)` and does not fail the request. Both are
   Redis keys, which the transaction does not cover.
9. Returns `code`.

`*protocol.OAuthProtocolError` returned by steps 4 and 6 (`invalid_target`,
`invalid_scope`, `access_denied`) is converted to
`authflow.ErrOAuthRequestInvalid.NewWithInfo(oauthErr.Response["error_description"], apierrors.Details{"error": oauthErr.Response["error"]})`,
so the authflow API returns a `400` with the OAuth error in `info` instead of a `500`.

`pkg/lib/authenticationflow/errors.go` adds:

```go
var ErrOAuthSessionExpired = apierrors.BadRequest.WithReason("AuthenticationFlowOAuthSessionExpired").New("oauth session expired")

var ErrOAuthRequestInvalid = apierrors.BadRequest.WithReason("AuthenticationFlowInvalidOAuthRequest")
```

`ErrOAuthRequestInvalid` is a `Kind`, so step 4's conversion can attach `info`.

### 3.4 Wiring

- `pkg/lib/oauth/handler/deps.go`: `wire.Struct(new(AuthenticationFlowCodeService), "*")`.
- `pkg/lib/deps/deps_common.go`, next to the other `authenticationflow` bindings:
  `wire.Bind(new(authenticationflow.OAuthCodeIssuer), new(*oauthhandler.AuthenticationFlowCodeService))`.
- `make generate` updates `pkg/auth/wire_gen.go`. Every handler that builds an
  `authenticationflow.Service` (the authflow API and the Auth UI authflow
  handlers) gains this dependency, so the generated diff is large but mechanical.
- `make generate` also updates `pkg/lib/authenticationflow/service_mock_test.go`
  with `MockOAuthCodeIssuer`.

### 3.5 Token endpoint — no code change

The spec's two rules for this code already hold in `TokenHandler.IssueTokensForAuthorizationCode`:

| Spec rule | Existing check |
|---|---|
| `redirect_uri` must be absent | `codeGrant.RedirectURI != r.RedirectURI()` → `invalid_request "invalid redirect URI"`. The grant has `RedirectURI: ""`, so any `redirect_uri` fails. |
| `code_verifier` is required | `needVerifyPKCE` is true because the grant's request always has `code_challenge` (Part 1 requires it). An empty verifier fails `pkce.NewS256Verifier` → `invalid_grant`. |

A confidential client still needs its secret (`validateRequestWithoutTx` and
`validateClientSecret`). Without an IdP session, the branch that issues an
offline grant (with `offline_access`) or a refresh-token-less offline grant
(without it) is the same as for a flow with `x_suppress_idp_session_cookie`
today. With `IDTokenHintSID` (reauth), the existing branch reuses the hinted
session. No branch needs a change.

Part 3 adds tests for these rules (§4) instead of code. The spec's removed
grant type `urn:authgear:params:oauth:grant-type:authorization_code` is not in
the code, so nothing is removed.

## 4. Test Plan

Unit tests, Convey style.

`pkg/lib/authenticationflow/service_test.go`, with the existing intents in that
file and a `MockOAuthCodeIssuer`:

- A flow whose session has `FinishWithOAuthCode` and an authentication info
  entry finishes → `IssueCodeForAuthenticationFlow` is called once with the
  session's `OAuthSessionID` and the entry, the action data is
  `DataFinishCode`, and the session and flow are deleted.
- The same without `FinishWithOAuthCode` → the issuer is not called, and the
  data stays `DataFinishRedirectURI`.
- The issuer fails → the error is returned, and the session and flow are not deleted.
- With `FinishWithOAuthCode` but no entry → `ErrNoAuthenticationInfo`.

The test intents in `service_test.go` do not produce an authentication info
entry today. Add a test node implementing `AuthenticationInfoEntryGetter`,
registered in the file's `init()` like the existing ones.

`pkg/lib/oauth/handler/service_authflow_code_test.go` (new), with mocks from
`//go:generate go tool mockgen -source=service_authflow_code.go -destination=service_authflow_code_mock_test.go -package handler_test`
where the existing package mocks do not already cover an interface:

- The happy path → `CheckAndGrant` with the narrowed scopes and `resourceID`,
  then `CreateCodeGrant` with `RedirectURI: ""`, the request's `DPoPJKT` and
  `AuthenticationInfo` unchanged, then both deletes, and the code returned.
- The OAuth session is missing → `AuthenticationFlowOAuthSessionExpired`.
- The session is not from a pushed request → an error, and no grant.
- `id_token_hint` names another user → `AuthenticationFlowDifferentUserID`, and no grant.
- The resource is no longer allowed → `AuthenticationFlowInvalidOAuthRequest` with `info.error` `invalid_target`.
- A delete fails → the code is still returned.

`pkg/lib/oauth/handler/handler_token_test.go`, for a code grant with
`RedirectURI: ""` and a `code_challenge`:

- With the matching verifier and no `redirect_uri` → tokens.
- With a `redirect_uri` → `invalid_request`.
- Without `code_verifier`, for a confidential client (whose request skips the
  up-front verifier check) → `invalid_grant`.

E2E tests in `e2e/tests/par/`, each starting with `generate_pkce`, then
`http_request` to `/oauth2/par`, then `create` with `oauth.request_uri`, then
`input` steps, then `http_request` to `/oauth2/token` with
`code={{ .steps.<last input>.result.action.data.code }}`:

- `login.test.yaml`: an imported user signs in with a password. The last step
  returns `code`, and no `finish_redirect_uri`. The token exchange with
  `code_verifier` returns an access token and, with `offline_access`, a refresh
  token. A second exchange of the same code → `invalid_grant`.
- `token_rules.test.yaml`: the exchange with `redirect_uri` →
  `invalid_request`. The exchange without `code_verifier` → `invalid_grant`.
- `signup.test.yaml`: `signup_login` with a new email and password → `code`,
  and the exchange creates a user. The `user.authenticated` and
  `user.created` audit entries are checked with `audit_query`, as other
  signup tests do.
- `confidential.test.yaml`: `e2econfidential` pushes and exchanges with its
  secret → tokens. The exchange without the secret → `invalid_client`.
- `reauth.test.yaml`: sign in through PAR, take the `id_token` from the token
  response, push a `reauth` request with `id_token_hint`, finish it, and
  exchange → a new ID token with the same `sid`. Follows
  `e2e/tests/oauth/id_token_hint_reauth_uses_trusted_sid.test.yaml`.

That no IdP session is created is covered by the unit tests: the flow intents
already skip the session when `SuppressIDPSessionCookie` is set, and Part 2's
test asserts it is set.

## 5. Compatibility and Deployment

- Flows without `FinishWithOAuthCode` take the existing path. `finish` only
  merges three identical blocks.
- `authenticationflow.Service` has a new dependency. Nothing outside
  `pkg/auth` constructs it.
- Rolling deploy: a PAR flow finishing on an old pod returns
  `finish_redirect_uri`, as noted in Part 2. The SDK is not released until all
  three parts are deployed.
- No storage change. The code grant uses the existing code grant store and
  `CodeGrantValidDuration`.

## 6. Fixed Behavioral Decisions

- The code is issued once, inside the transaction that finishes the flow, and
  only appears in the response to the final input.
- The authorization is granted automatically (`CheckAndGrant`), and the user
  is never asked for consent. Only first-party clients reach this path, and
  first-party clients skip the consent screen
  ([oidc.md § Consent Screen](../../specs/oidc.md#consent-screen)), as
  `doHandleConsent` does with `autoGrantAuthz := client.IsFirstParty()`.
  Part 1 rejects third-party clients at `/oauth2/par`, and Part 2 and step 3
  of §3.3 check again.
- Resource and scopes are checked again at finish, as at consent.
- The OAuth session and the authentication info entry are deleted best effort,
  as at consent.
- Token endpoint behaviour is unchanged. It is covered by tests only.

## 7. Atomic Commit Plan

1. **`Merge the three ends of an authentication flow`**
   - Files: `pkg/lib/authenticationflow/service.go`.
   - Moves the identical EOF blocks into `finish`, without the code branch.
     This is a refactor only, and the existing tests pass unchanged.

2. **`Issue a code for an authentication flow created with an authorization request`**
   - Files: `pkg/lib/authenticationflow/output.go`, `pkg/lib/authenticationflow/service.go`,
     `pkg/lib/authenticationflow/errors.go`, `pkg/lib/authenticationflow/service_test.go`,
     `pkg/lib/authenticationflow/service_mock_test.go` (generated),
     `pkg/lib/oauth/handler/service_authflow_code.go` (new),
     `pkg/lib/oauth/handler/service_authflow_code_test.go` (new),
     `pkg/lib/oauth/handler/service_authflow_code_mock_test.go` (generated),
     `pkg/lib/oauth/handler/deps.go`, `pkg/lib/deps/deps_common.go`,
     `pkg/auth/wire_gen.go` (generated).
   - Adds §3.2–§3.4 with the unit tests.
   - Wire and mock regeneration go in this commit.

3. **`Test exchanging a code from an authentication flow`**
   - Files: `pkg/lib/oauth/handler/handler_token_test.go`.
   - Adds the token endpoint tests in §4.

4. **`Add e2e tests for finishing a flow with a code`**
   - Files: `e2e/tests/par/login.test.yaml`, `e2e/tests/par/token_rules.test.yaml`,
     `e2e/tests/par/signup.test.yaml`, `e2e/tests/par/confidential.test.yaml`,
     `e2e/tests/par/reauth.test.yaml` (all new), and the `users.json` fixture
     they import.

5. **`chore: Update vettedpositions`**, only if `make update-vettedpositions`
   changes `.vettedpositions`.
