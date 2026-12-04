# SDK Authflow Part 2 — Create an Authentication Flow with a `request_uri`

ref DEV-4074

## 1. Goal / Scope

Implement [Create with an authorization request](../../specs/authentication-flow-api-reference.md#create-with-an-authorization-request):
`POST /api/v1/authentication_flows` accepts `oauth.request_uri`, the
`request_uri` that [Part 1](./2026-12-04-01-par-endpoint.md) returns, and binds
the new flow to that authorization request.

In scope:

- The `oauth` property of the create request, and the rejections the spec lists.
- Consuming a pushed request once.
- Turning it into an ordinary `oauthsession.Entry`, so every later read of the
  authorization request (UI info, `id_token_hint`, `login_hint`, the client
  allowlist) works as it does for a flow started from `/oauth2/authorize`.
- Marking the flow so that it creates no IdP session, and so that
  [Part 3](./2026-12-04-03-finish-with-code.md) finishes it with a `code`.

Out of scope:

- Finishing with a `code` and exchanging it. That is Part 3. Until Part 3
  lands, a flow created this way finishes with the `finish_redirect_uri` it
  computes today, which no client can use: the consent endpoint rejects it
  (§3.5).
- The new `url_query` rejections documented next to this section of the spec
  (`client_id` names no client, or differs from the bound request). They are
  about `url_query`, not `oauth`, and get their own change.

## 2. Config Model and Schema

No project config change.

The request schema `AuthenticationFlowV1NonRestfulCreateRequestSchema` in
`pkg/auth/handler/api/authenticationflow_v1_create.go` gains:

```go
b.Properties().Property("oauth", validation.SchemaBuilder{}.
	Type(validation.TypeObject).
	AdditionalPropertiesFalse().
	Required("request_uri").
	Properties().
	Property("request_uri", validation.SchemaBuilder{}.Type(validation.TypeString).MinLength(1)))

// oauth and url_query are mutually exclusive.
b.Not(validation.SchemaBuilder{}.Required("oauth", "url_query"))

// account_recovery issues no tokens, so it cannot take an authorization request.
b.If(validation.SchemaBuilder{}.Properties().Property("type", validation.SchemaBuilder{}.Const(string(authflow.FlowTypeAccountRecovery)))).
	Then(validation.SchemaBuilder{}.Not(validation.SchemaBuilder{}.Required("oauth")))
```

`Properties()` returns a builder for the `properties` object, so the code
builds the nested schemas the same way the existing `init()` does. These two
spec rejections then fail as the standard `ValidationFailed` error, with the
same shape as every other malformed create request, and they fail before a
`request_uri` is consumed.

The request struct gains:

```go
type AuthenticationFlowV1NonRestfulCreateRequest struct {
	// existing fields
	OAuth *AuthenticationFlowV1CreateRequestOAuth `json:"oauth,omitempty"`
}

type AuthenticationFlowV1CreateRequestOAuth struct {
	RequestURI string `json:"request_uri"`
}
```

## 3. Runtime Flow

### 3.1 Storage additions

`pkg/lib/oauth/par/store_redis.go`:

```go
var ErrNotFound = errors.New("pushed authorization request not found")

func (s *StoreRedis) Consume(ctx context.Context, id string) (*Entry, error)
```

`Consume` does `GET` and then `DEL` on `parEntryKey(s.AppID, id)`:

- `GET` returns `redis.Nil` → `ErrNotFound`.
- `DEL` returns `0` → `ErrNotFound`. Another request consumed the entry
  between the two commands. Only the caller whose `DEL` removed the key gets
  the entry, the same guarantee `ConsumeCodeGrant` relies on. No Lua script is
  needed, and the `Redis_6_0_Cmdable` interface has no `GETDEL`.
- Otherwise it unmarshals and returns the entry.

`pkg/lib/oauth/par/model.go`:

```go
// ParseRequestURI returns the entry ID of a request_uri, and false when the
// value does not start with RequestURIPrefix or has nothing after it.
func ParseRequestURI(requestURI string) (id string, ok bool)
```

`pkg/lib/oauth/oauthsession/model.go`, on `T`:

```go
// FromPushedAuthorizationRequest is true when the request came from
// /oauth2/par. Such a session is finished by its Authentication Flow, never
// by /oauth2/consent.
FromPushedAuthorizationRequest bool `json:"from_pushed_authorization_request,omitempty"`
```

### 3.2 Authflow session additions

`pkg/lib/authenticationflow/session.go`: add to `Session` and `SessionOptions`
(and copy it in `NewSession` and `PartiallyMergeFrom`, as with the other
fields):

```go
// FinishWithOAuthCode is true when the flow was created with an
// authorization request. It finishes with a code instead of a redirect URI.
FinishWithOAuthCode bool `json:"finish_with_oauth_code,omitempty"`
```

Part 3 reads it in `Service`. This part only sets it.

`pkg/lib/authenticationflow/errors.go`:

```go
var ErrOAuthRequestURIInvalid = apierrors.BadRequest.WithReason("AuthenticationFlowInvalidOAuthRequestURI").New("invalid oauth request_uri")
```

The error does not say whether the `request_uri` was malformed, unknown,
expired or used. The client restarts with `/oauth2/par` in every case.

### 3.3 Create handler — `pkg/auth/handler/api/authenticationflow_v1_create.go`

New dependency interfaces and fields:

```go
type AuthenticationFlowV1PushedAuthorizationRequestStore interface {
	Consume(ctx context.Context, id string) (*par.Entry, error)
}

type AuthenticationFlowV1OAuthClientResolver interface {
	ResolveClient(ctx context.Context, clientID string) *config.OAuthClientConfig
}

type AuthenticationFlowV1CreateHandler struct {
	// existing fields
	PushedAuthorizationRequests AuthenticationFlowV1PushedAuthorizationRequestStore
	OAuthClientResolver         AuthenticationFlowV1OAuthClientResolver
}
```

`AuthenticationFlowV1OAuthSessionService` gains `Save(ctx context.Context, entry *oauthsession.Entry) error`.

`create0` branches at the top:

```go
if request.OAuth != nil {
	sessionOptions, err := h.makeSessionOptionsFromPushedAuthorizationRequest(ctx, request.OAuth.RequestURI)
	if err != nil {
		return nil, err
	}
	return h.Workflows.CreateNewFlow(ctx, flow, sessionOptions)
}
// the existing url_query / x_ref path, unchanged
```

So the `oauth` path never reads `x_ref`, the cookie or `url_query`.
`url_query` is already excluded by the schema.

```go
func (h *AuthenticationFlowV1CreateHandler) makeSessionOptionsFromPushedAuthorizationRequest(ctx context.Context, requestURI string) (*authflow.SessionOptions, error)
```

Call sequence:

1. `id, ok := par.ParseRequestURI(requestURI)`. `!ok` → `authflow.ErrOAuthRequestURIInvalid`.
2. `entry, err := h.PushedAuthorizationRequests.Consume(ctx, id)`.
   `errors.Is(err, par.ErrNotFound)` → `authflow.ErrOAuthRequestURIInvalid`.
   Any other error is returned.
3. `client := h.OAuthClientResolver.ResolveClient(ctx, entry.AuthorizationRequest.ClientID())`.
   `client == nil || client.IsThirdParty()` → `authflow.ErrOAuthRequestURIInvalid`.
   The config can change in the 60 seconds after the push.
4. `oauthSessionEntry := oauthsession.NewEntry(oauthsession.T{AuthorizationRequest: entry.AuthorizationRequest, FromPushedAuthorizationRequest: true})`,
   then `h.OAuthSessions.Save(ctx, oauthSessionEntry)`. It uses the existing
   TTL (`duration.UserInteraction + duration.Consent`), the same lifetime a
   flow started from `/oauth2/authorize` has.
5. `sessionOptions, err := h.makeSessionOptionsFromOAuth(ctx, oauthSessionEntry.ID)`,
   the existing method. It resolves `id_token_hint` (failing as it does today
   when the hint is invalid), `login_hint`, `prompt`, `state`, `x_state` and
   `ui_locales` from the request.
6. `sessionOptions.SuppressIDPSessionCookie = true`. The spec says the flow
   creates no IdP session. Every flow intent that creates a session already
   reads it: `intent_login_flow.go`, `intent_signup_flow.go`, `intent_promote_flow.go`.
7. `sessionOptions.FinishWithOAuthCode = true`.
8. Returns `sessionOptions`.

`Workflows.CreateNewFlow` then runs `validateNewFlow`, which applies the
client's flow allowlist with `sessionOptions.ClientID`, as for every other flow.

A failure after step 2 leaves the pushed request consumed. The client starts
again with `/oauth2/par`, as the spec says a `request_uri` creates one flow.

### 3.4 Wiring

`pkg/lib/deps` does not import `pkg/auth/handler/api`, so both bindings go in
`pkg/auth/deps.go`, next to the other `handlerapi` bindings:

- `wire.Bind(new(handlerapi.AuthenticationFlowV1PushedAuthorizationRequestStore), new(*par.StoreRedis))`
- `wire.Bind(new(handlerapi.AuthenticationFlowV1OAuthClientResolver), new(*oauthclient.Resolver))`,
  the same resolver that `oauthhandler.OAuthClientResolver` and
  `authenticationflow.OAuthClientResolver` are bound to in `pkg/lib/deps/deps_common.go`.

`make generate` updates `pkg/auth/wire_gen.go`.

### 3.5 Consent endpoint guard

`pkg/lib/oauth/handler/handler_authz.go`, in `prepareConsentRequest`, right
after the OAuth session entry is loaded:

```go
if entry.T.FromPushedAuthorizationRequest {
	return ctx, nil, protocol.NewError("invalid_request", "this authorization request is finished by its authentication flow")
}
```

The entry ID never leaves the server, so this cannot normally happen. It
makes sure a `code` for such a request can only come from Part 3, which
enforces PKCE and has no `redirect_uri`. Without it, a flow that finishes
before Part 3 lands could be completed through `/oauth2/consent`, which
redirects to the client's default redirect URI.

## 4. Compatibility and Deployment

- `oauth` is a new optional property. Requests without it take the existing
  path unchanged. The new schema rules only constrain requests that have `oauth`.
- New JSON fields are `omitempty` on `oauthsession.T` and `authflow.Session`.
  An old pod reading a new entry ignores them. During a rolling deploy a flow
  created on a new pod and finished on an old pod would finish with a
  `finish_redirect_uri`. Nothing calls this path until the SDK ships, so it
  needs no special handling. Mention this in the PR description.
- No storage migration.

## 5. Test Plan

Unit tests in Convey style, matching the local files.

`pkg/auth/handler/api/authenticationflow_v1_create_test.go` (new), with mocks
from `go:generate go tool mockgen -source=authenticationflow_v1_create.go -destination=authenticationflow_v1_create_mock_test.go -package api`
(added to the file as a `//go:generate` line):

- A valid `request_uri` → `Consume` is called with the ID, `Save` is called
  with `FromPushedAuthorizationRequest: true` and the pushed request, and
  `CreateNewFlow` gets `SuppressIDPSessionCookie: true`, `FinishWithOAuthCode: true`
  and the session's `OAuthSessionID`.
- A `request_uri` without the prefix → `AuthenticationFlowInvalidOAuthRequestURI`, and `Consume` is not called.
- `Consume` returns `par.ErrNotFound` → `AuthenticationFlowInvalidOAuthRequestURI`.
- The client no longer exists, or is third-party → `AuthenticationFlowInvalidOAuthRequestURI`.
- `oauth` together with `url_query` → `ValidationFailed`, and `Consume` is not called.
- `type: account_recovery` with `oauth` → `ValidationFailed`.
- No `oauth` → the existing path. The `x_ref` lookup is called, and `Consume` is not.

`pkg/lib/oauth/par/model_test.go` (new): `ParseRequestURI` with a valid value,
another URN, the bare prefix, and an empty string.

`pkg/lib/oauth/handler/handler_authz_test.go`: `/oauth2/consent` with an OAuth
session that has `FromPushedAuthorizationRequest` → `invalid_request`.

E2E tests in `e2e/tests/par/`, using `http_request` for `/oauth2/par` and
`create` for the flow. `create`'s `input` is the request body, so it can carry
`oauth`. File: `create_flow.test.yaml`:

- Push for `e2e`, create a `login` flow with the `request_uri` → the first
  step of the flow is returned.
- Create a second flow with the same `request_uri` → `AuthenticationFlowInvalidOAuthRequestURI`.
- An unknown `request_uri` → `AuthenticationFlowInvalidOAuthRequestURI`.
- `oauth` with `url_query` → `ValidationFailed`.
- `type: account_recovery` with `oauth` → `ValidationFailed`.
- A client whose allowlist excludes the flow (an `authgear.yaml` override on
  `e2e` with `x_authentication_flow_allowlist`) → `AuthenticationFlowNotAllowed`.

Expiry after 60 seconds is not tested in e2e. It would need a 60-second
`sleep`, and the TTL is set in one place.

## 6. Fixed Behavioral Decisions

- A pushed request becomes an ordinary OAuth session with
  `FromPushedAuthorizationRequest`, rather than the flow reading the
  `par.Entry` directly. All existing code that reads the authorization request
  through `OAuthSessionID` then works unchanged.
- The `request_uri` is consumed before the flow is created, and is not given
  back on a later failure.
- The flow always suppresses the IdP session, whatever the request says.
- The two schema-expressible rejections are `ValidationFailed`. Every
  `request_uri` failure is `AuthenticationFlowInvalidOAuthRequestURI`.
- `/oauth2/consent` refuses an OAuth session that came from a pushed request.

## 7. Atomic Commit Plan

1. **`Consume a pushed authorization request once`**
   - Files: `pkg/lib/oauth/par/model.go`, `pkg/lib/oauth/par/store_redis.go`,
     `pkg/lib/oauth/par/model_test.go` (new).
   - Adds `ErrNotFound`, `Consume` and `ParseRequestURI`.
   - No generated files.

2. **`Mark OAuth sessions and authflow sessions created from a pushed request`**
   - Files: `pkg/lib/oauth/oauthsession/model.go`, `pkg/lib/authenticationflow/session.go`,
     `pkg/lib/authenticationflow/errors.go`, `pkg/lib/oauth/handler/handler_authz.go`,
     `pkg/lib/oauth/handler/handler_authz_test.go`.
   - Adds the two fields, `ErrOAuthRequestURIInvalid` and the consent guard (§3.5) with its test.
   - No generated files.

3. **`Create an Authentication Flow with a request_uri`**
   - Files: `pkg/auth/handler/api/authenticationflow_v1_create.go`,
     `pkg/auth/handler/api/authenticationflow_v1_create_test.go` (new),
     `pkg/auth/handler/api/authenticationflow_v1_create_mock_test.go` (generated),
     `pkg/auth/deps.go`, `pkg/auth/wire_gen.go` (generated).
   - Adds §2 and §3.3–§3.4.
   - Wire and mock regeneration go in this commit.

4. **`Add e2e tests for creating a flow with a request_uri`**
   - Files: `e2e/tests/par/create_flow.test.yaml` (new).
