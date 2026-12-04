# SDK Authflow Part 1 — Pushed Authorization Request endpoint

ref DEV-4074

## 1. Goal / Scope

Implement `POST /oauth2/par` as specified in
[oidc.md § Pushed Authorization Request](../../specs/oidc.md#pushed-authorization-request).
The SDK Authflow API ([sdk-authflow.md](../../specs/sdk-authflow.md)) sends the
authorization request here first, and later creates an Authentication Flow with
the returned `request_uri`.

In scope:

- The endpoint: client authentication, request validation, storage of the
  validated request, the `201` response.
- A Redis store for pushed requests, with a 60-second TTL.
- A per-IP rate limit `oauth.authorize.per_ip` (120/minute, hard-coded),
  shared by `/oauth2/par` and `/oauth2/authorize`.

Out of scope (later parts of this plan):

- Consuming a `request_uri` in `POST /api/v1/authentication_flows`
  ([Create with an authorization request](../../specs/authentication-flow-api-reference.md#create-with-an-authorization-request)).
  The store's one-time consume method is added there, where it is first called.
  See [Part 2](./2026-12-04-02-create-flow-with-request-uri.md).
- Finishing the flow with a `code`, and exchanging that code at the token
  endpoint ([Code from an Authentication Flow](../../specs/oidc.md#code-from-an-authentication-flow)).
  See [Part 3](./2026-12-04-03-finish-with-code.md).
- `request_uri` at the authorization endpoint, and listing the endpoint in the
  metadata endpoint. The spec leaves both as future work.

Until part 2 lands, a stored request is never read. It expires after 60 seconds.

## 2. Config Model and Schema

No config change. The endpoint has no project switch. Any first-party client
that may use `authorization_code` can call it, as the spec says. The rate
limit is hard-coded, like `oauth.token.general.per_ip`.

## 3. Runtime Flow

### 3.1 Route

`pkg/auth/routes.go`, next to the register route:

```go
router.Add(oauthhandler.ConfigurePushedAuthorizationRequestRoute(oauthAPIRoute), p.Handler(newOAuthPushedAuthorizationRequestHandler))
```

It uses `oauthAPIRoute` (the same chain as `/oauth2/register`), not
`dpopOauthAPIRoute`. A DPoP proof at PAR (RFC 9449 §10.1) is not part of the
spec. A `dpop_jkt` parameter is stored like every other parameter.

### 3.2 HTTP adapter — `pkg/auth/handler/oauth/par.go` (new)

```go
func ConfigurePushedAuthorizationRequestRoute(route httproute.Route) httproute.Route {
	return route.
		WithMethods("POST", "OPTIONS").
		WithPathPattern("/oauth2/par")
}

type ProtocolPushedAuthorizationRequestHandler interface {
	Handle(ctx context.Context, req *http.Request, r protocol.AuthorizationRequest) httputil.Result
}

var PushedAuthorizationRequestHandlerLogger = slogutil.NewLogger("handler-par")

type PushedAuthorizationRequestHandler struct {
	PARHandler ProtocolPushedAuthorizationRequestHandler
}

func (h *PushedAuthorizationRequestHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request)
```

`ServeHTTP`:

1. `r.ParseForm()` (with the same `#nosec G120` comment as `token.go`). On
   error, `400` as `token.go` does.
2. Builds `protocol.AuthorizationRequest` from **`r.PostForm`** only, taking
   `values[0]` as `authorize.go` does. RFC 9126 §2.1 puts the parameters in
   the body. Query parameters are ignored.
3. `result := h.PARHandler.Handle(r.Context(), r, req)`, then
   `result.WriteResponse(rw, r)`. The internal-error branch mirrors
   `token.go`.

Register it in `pkg/auth/handler/oauth/deps.go`:
`wire.Struct(new(PushedAuthorizationRequestHandler), "*")`.

### 3.3 Protocol handler — `pkg/lib/oauth/handler/handler_par.go` (new)

```go
//go:generate go tool mockgen -source=handler_par.go -destination=handler_par_mock_test.go -package handler_test

type PushedAuthorizationRequestHandlerRateLimiter interface {
	Allow(ctx context.Context, spec ratelimit.BucketSpec) (*ratelimit.FailedReservation, error)
}

type PushedAuthorizationRequestStore interface {
	Save(ctx context.Context, entry *par.Entry) error
}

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

func (h *PushedAuthorizationRequestHandler) Handle(ctx context.Context, req *http.Request, r protocol.AuthorizationRequest) httputil.Result
```

`Handle` call sequence (each failure returns `tokenResultError`, the JSON error
result the token endpoint uses, as RFC 9126 §2.3 requires):

1. `checkRateLimit(ctx, h.RateLimiter, NewBucketSpecOAuthAuthorizePerIP(string(h.RemoteIP)))`.
   Rate limited → `429 x_rate_limited`. Called once per request.
2. Client credentials from HTTP Basic: when `r.ClientID() == "" && r["client_secret"] == ""`,
   `clientID, clientSecret, ok, err := parseClientBasicAuth(req)`. On `err`,
   `400 invalid_request`. When `ok`, it sets `r["client_id"]` and `r["client_secret"]`.
   The body takes precedence, as at the token endpoint.
3. `ctx, client := resolveClient(ctx, h.ClientResolver, r.ClientID())`.
   `nil` → `invalid_client "invalid client ID"`.
   `CIMDService.EnsureClientResolved` is **not** called. A CIMD client is
   third-party, so step 4 rejects it anyway. Without the fetch, the endpoint
   makes no outbound request.
4. Client type:
   - `client.IsThirdParty()` → `400 unauthorized_client "third-party clients are not allowed"`.
     This check gets a code comment that says:
     - **Why it is rejected.** A pushed request can only create an
       Authentication Flow, which runs in the client's own native UI. There is
       no browser page to show the consent screen on, and Part 3 grants the
       authorization without asking, as `/oauth2/consent` does only for
       first-party clients. A third-party client is not trusted with the
       user's credentials either, and in this flow it would collect them in
       its own UI.
     - **What must change to support third-party clients here.** (1) A way to
       ask the user for consent: a flow step or a browser hop, with Part 3
       calling `Authorizations.Check` instead of `CheckAndGrant` until the user
       consents. (2) Resolving CIMD clients (`CIMDService.EnsureClientResolved`),
       which this endpoint skips. (3) The third-party checks repeated in Part 2's
       create handler and in Part 3's `AuthenticationFlowCodeService`. (4) The
       spec, which rejects third-party clients.
   - `!slice.ContainsString(oauth.GetAllowedGrantTypes(client), oauth.AuthorizationCodeGrantType)` →
     `400 unauthorized_client`, with the message `validateGrantTypeForResponseType` uses.
     This rejects M2M clients, the same way the authorization endpoint does.
5. Client authentication: when `client.IsConfidential()`:
   - `r["client_secret"] == ""` → `invalid_client "client secret is required"`.
   - `validateClientSecret(h.OAuthClientCredentials, client, r["client_secret"])`
     fails → `invalid_client`.
6. `delete(r, "client_secret")`. The secret must never reach Redis.
7. `validatePushedAuthorizationRequest(client, r)` (§3.4). The returned
   `*protocol.OAuthProtocolError` is returned as is (`400`).
8. `h.Database.ReadOnly(ctx, func(ctx) error { ... })`, which runs:
   - `resourceID, known, granted, err := validateAuthorizationResource(ctx, h.Database, h.IDTokenIssuer.Iss(), h.ResourceScopeService, client, r)`
   - `narrowScopes(client, r, known, granted)`

   The stored request then carries the granted scopes, exactly as the
   authorization endpoint stores its `oauthsession.Entry` after the same two
   calls in `doHandleRequestWithTx`. `resourceID` is not used here: the token
   endpoint resolves it again from the stored `resource`.
9. `entry := par.NewEntry(r)`, then `h.Store.Save(ctx, entry)`.
10. Returns `parResultCreated{RequestURI: entry.RequestURI(), ExpiresIn: int(par.Lifetime.Seconds())}`.

Errors that are not `*protocol.OAuthProtocolError` are logged and return
`500 server_error`, the same as the `errorResult` closure in `TokenHandler.Handle`.

`parResultCreated` goes in `pkg/lib/oauth/handler/result_par.go` (new). Its
`WriteResponse` writes `201`, `Content-Type: application/json`,
`Cache-Control: no-store`, and `{"request_uri": ..., "expires_in": 60}`.
`IsInternalError()` returns `false`.

### 3.4 Request validation — `validatePushedAuthorizationRequest`

A package function in `handler_par.go`. The checks run in this order, and the
first failure is returned:

| Check | Error |
|---|---|
| `r["request_uri"] != ""` (RFC 9126 §2.1) | `invalid_request "request_uri must not be present"` |
| `!r.ResponseType().Equal(CodeResponseType)` | `unsupported_response_type "response_type must be code"` |
| `r.RedirectURI() != ""` | `invalid_request "redirect_uri must not be present"` |
| `r.ResponseMode() != ""` | `invalid_request "response_mode must not be present"` |
| `slice.ContainsString(r.Prompt(), "none")` | `invalid_request "prompt=none is not supported"` |
| `len(r.Scope()) == 0` | `invalid_request "scope is required"` |
| `r.CodeChallenge() == ""` | `invalid_request "PKCE code challenge is required"` |
| `r.CodeChallengeMethod() != pkce.CodeChallengeMethodS256` | `invalid_request "only 'S256' PKCE transform is supported"` |
| `r.SSOEnabled() && client.MaxConcurrentSession == 1` | the same message as `doValidateRequestWithoutTx` |

`prompt=none` is rejected outright, so `validatePrompt`'s `max_age` rule does
not apply. Unlike at the authorization endpoint, PKCE is required for every
client, confidential ones included, as the spec says.

### 3.5 Shared helpers extracted from existing handlers

The PAR handler must validate exactly as the token and authorization endpoints
do. These are moved, not copied. Callers keep their behaviour.

| New package function | File | Extracted from | Callers after the change |
|---|---|---|---|
| `parseClientBasicAuth(req *http.Request) (clientID string, clientSecret string, ok bool, err error)` | `pkg/lib/oauth/handler/client_auth.go` (new) | the Basic-auth block in `TokenHandler.Handle` | `TokenHandler.Handle`, `PushedAuthorizationRequestHandler.Handle` |
| `validateClientSecret(credentials *config.OAuthClientCredentials, client *config.OAuthClientConfig, clientSecret string) (maskedSecret string, err error)` | `pkg/lib/oauth/handler/client_auth.go` | `TokenHandler.validateClientSecret` | `IssueTokensForAuthorizationCode`, `handleClientCredentials`, `PushedAuthorizationRequestHandler.Handle` |
| `checkRateLimit(ctx context.Context, limiter RateLimiter, spec ratelimit.BucketSpec) error` | `pkg/lib/oauth/handler/ratelimit.go` | `TokenHandler.checkRateLimit` and `RegistrationHandler.checkRateLimit`, which are identical | `TokenHandler`, `RegistrationHandler`, `PushedAuthorizationRequestHandler` (and not `AuthorizationHandler`, see §3.6) |
| `validateAuthorizationResource(ctx context.Context, db AuthorizationHandlerDatabase, issuer string, svc ResourceAccessPolicyService, client *config.OAuthClientConfig, r protocol.AuthorizationRequest) (resourceID string, knownScopes []string, grantedScopes []string, err error)` | `pkg/lib/oauth/handler/handler_authz.go` | the body of `AuthorizationHandler.validateResource` | `AuthorizationHandler.validateResource` (a one-line delegate), `PushedAuthorizationRequestHandler.Handle` |

`RateLimiter` in the `checkRateLimit` signature is a new interface in
`ratelimit.go` with the single `Allow` method. `TokenHandlerRateLimiter`,
`RegistrationHandlerRateLimiter` and the new limiter interfaces all satisfy it.

`TokenHandler.validateClientSecret` is deleted, and both of its call sites call
the package function with `h.OAuthClientCredentials`.

### 3.6 Rate limit on `/oauth2/authorize`

`pkg/lib/oauth/handler/handler_authz.go`:

- New fields on `AuthorizationHandler`: `RateLimiter AuthorizationHandlerRateLimiter` and
  `RemoteIP httputil.RemoteIP`. `AuthorizationHandlerRateLimiter` is a new
  interface with the `Allow` method.
- `ValidateRequestWithoutTx` calls `h.RateLimiter.Allow` with
  `NewBucketSpecOAuthAuthorizePerIP(string(h.RemoteIP))` **first**, before
  `CIMDService.EnsureClientResolved`, so a limited request does no CIMD fetch.
  It does not use `checkRateLimit`, because the authorization endpoint renders
  errors as `AuthorizationResultError`, not as an `OAuthProtocolError` status:
  - `apierrors.IsKind(err, ratelimit.RateLimited)` →
    `&AuthorizationResultError{ResponseMode: r.ResponseMode(), Response: protocol.NewErrorResponse("x_rate_limited", "rate limit exceeded, please try again later.")}`.
    This is the same response as the CIMD rate-limit branch in `cimdResolutionError`.
    It has no `RedirectURI`, because the client is not resolved yet.
  - any other error → logged, `server_error` with `InternalError: true`.
- `HandleConsent*` (`/oauth2/consent`) is not limited. It continues a request
  that has already been counted.

### 3.7 Rate limit definitions

`pkg/lib/ratelimit/ratelimits.go`, following the `oauth.register` entries:

```go
// Authorization endpoint rate limits
RateLimitGroupOAuthAuthorize RateLimitGroup = "oauth.authorize"

// Authorization endpoint and Pushed Authorization Request
RateLimitOAuthAuthorizePerIP RateLimitName = "oauth.authorize.per_ip"

OAuthAuthorizePerIP BucketName = "OAuthAuthorizePerIP"
```

The group is not added to `ResolveBucketSpecs` or `perIPName`, as with
`oauth.register`. It is only used through `NewBucketSpec`.

`pkg/lib/oauth/handler/ratelimit.go`:

```go
func NewBucketSpecOAuthAuthorizePerIP(ip string) ratelimit.BucketSpec {
	return ratelimit.NewBucketSpec(ratelimit.RateLimitOAuthAuthorizePerIP, ratelimit.RateLimitGroupOAuthAuthorize, &config.RateLimitConfig{
		Enabled: func() *bool { var t = true; return &t }(),
		Period:  "1m",
		Burst:   120,
	}, ratelimit.OAuthAuthorizePerIP, ip)
}
```

Both endpoints pass the same bucket name and IP, so they share one bucket per
project per IP.

## 4. Storage

### 4.1 Package `pkg/lib/oauth/par` (new)

`model.go`:

```go
const Lifetime = 60 * time.Second

const RequestURIPrefix = "urn:ietf:params:oauth:request_uri:"

type Entry struct {
	ID                   string                        `json:"id"`
	AuthorizationRequest protocol.AuthorizationRequest `json:"authorization_request"`
}

func NewEntry(r protocol.AuthorizationRequest) *Entry // ID: rand.StringWithAlphabet(32, base32.Alphabet, rand.SecureRand), as oauthsession.NewEntry

func (e *Entry) RequestURI() string // RequestURIPrefix + e.ID
```

`store_redis.go`:

```go
type StoreRedis struct {
	Redis *appredis.Handle
	AppID config.AppID
}

func (s *StoreRedis) Save(ctx context.Context, entry *Entry) error // SET key json EX Lifetime

func parEntryKey(appID config.AppID, id string) string // fmt.Sprintf("app:%s:oauth-par:%s", appID, id)
```

`deps.go`: `wire.Struct(new(StoreRedis), "*")`, added to `pkg/lib/deps/deps_common.go`
next to `oauthsession.DependencySet`.

### 4.2 Storage compatibility

- New key prefix `app:{appID}:oauth-par:`, used by no existing code. No
  migration, backfill, dual-read or dual-write.
- During a rolling deploy, an old pod returns `404` for `/oauth2/par`. Nothing
  calls the endpoint until the SDK ships.
- An entry holds the authorization request without `client_secret`. It holds
  no PKCE verifier, only the challenge.

## 5. Wiring

- `pkg/lib/oauth/handler/deps.go`: `wire.Struct(new(PushedAuthorizationRequestHandler), "*")`.
- `pkg/auth/deps.go`:
  - `wire.Bind(new(handleroauth.ProtocolPushedAuthorizationRequestHandler), new(*oauthhandler.PushedAuthorizationRequestHandler))`
  - `wire.Bind(new(oauthhandler.PushedAuthorizationRequestStore), new(*par.StoreRedis))`
- `pkg/lib/deps/deps_common.go`, next to the existing limiter bindings:
  - `wire.Bind(new(oauthhandler.PushedAuthorizationRequestHandlerRateLimiter), new(*ratelimit.Limiter))`
  - `wire.Bind(new(oauthhandler.AuthorizationHandlerRateLimiter), new(*ratelimit.Limiter))`
- `pkg/auth/wire_handler.go`: `newOAuthPushedAuthorizationRequestHandler`,
  in the same shape as `newOAuthRegisterHandler`.
- Regenerate: `make generate`, which updates `pkg/auth/wire_gen.go` and the mocks.

## 6. Compatibility and Deployment

- `/oauth2/par` is new. It is not in the metadata endpoint, so discovery-driven
  clients do not start using it.
- `/oauth2/authorize` gains `oauth.authorize.per_ip`. Over 120 requests a
  minute from one IP to one project now fail with `x_rate_limited`, which
  worked before. This is stricter validation of existing requests, so it gets
  an entry under `## [Unreleased]` in `docs/BREAKING-CHANGES.md`, in the same
  commit. The entry says who is affected (many users behind one NAT or proxy
  signing in at once, and load tests), what it looks like (the authorization
  endpoint renders `error: x_rate_limited`), and what to do: make sure the
  real client IP reaches Authgear through the trusted proxy configuration.
- `docs/specs/rate-limit.md` gets a row for `oauth.authorize` /
  `oauth.authorize.per_ip` ("Authorization request, at the authorization
  endpoint or the Pushed Authorization Request endpoint", 120/minute,
  hard-coded). Load the `api-design` skill before editing it.

## 7. Test Plan

Unit tests, in Convey style with gomock, as in `handler_register_test.go` and
`handler_token_test.go`.

`pkg/lib/oauth/handler/handler_par_test.go` (new). Mocks come from
`handler_par_mock_test.go`. `ClientResolver` and `ResourceScopeService` use
the mocks or stubs the token and authz tests already use. Cases:

- A public (`native`) client with a valid request → `201`, a body with
  `request_uri` starting with `urn:ietf:params:oauth:request_uri:` and
  `expires_in: 60`, and `Save` called once with the request.
- A confidential client: the secret in the body → `201`. The secret in HTTP
  Basic → `201`. A wrong secret → `400 invalid_client`. No secret →
  `400 invalid_client`. A wrong secret in HTTP Basic → `401 invalid_client` with `WWW-Authenticate`. The saved request has no `client_secret`.
- An unknown `client_id` → `400 invalid_client`.
- A `third_party_app` client → `400 unauthorized_client`.
- An `m2m` client → `400 unauthorized_client`.
- One case for each row of §3.4, each expecting its error.
- `resource` with granted scopes → the saved request's `scope` is narrowed.
- An unknown `resource` → `invalid_target`.
- Rate limited → `429 x_rate_limited`, with no client resolution and no `Save`.
- `Save` fails → `500 server_error`.

`pkg/lib/oauth/handler/handler_authz_test.go`:

- Set a limiter that allows on the existing `AuthorizationHandler` fixture.
- New case: the limiter returns `ratelimit.ErrRateLimited` → the body is
  `error: x_rate_limited`, and `CIMDService.EnsureClientResolved` is not called.

`pkg/lib/oauth/par/store_redis_test.go` (new) is not added. The store has no
logic beyond `SET`, and the e2e test covers it.

E2E tests, in YAML. New directory `e2e/tests/par/`, using `http_request`
against `/oauth2/par` with the clients in `e2e/var/authgear.yaml`:

- `par.test.yaml`:
  - `e2e` (SPA, public), a valid request → `201`, with `request_uri`
    `[[string]]` and `expires_in` `60`.
  - `e2econfidential`: with the secret from `e2e/var/authgear.secrets.yaml`
    → `201`. Without it → `400 invalid_client`.
  - `e2ethirdparty` → `400 unauthorized_client`.
  - `e2em2mclient` → `400 unauthorized_client`.
  - `redirect_uri` present → `400 invalid_request`.
  - No `code_challenge` → `400 invalid_request`.
  - `prompt=none` → `400 invalid_request`.

There is no e2e test for the rate limit: 121 requests in one test is slow, and
the unit tests cover the mapping.

Before the change is complete, run the `review-pr` skill (`AGENTS.md`,
Verification).

## 8. Fixed Behavioral Decisions

- Storage: its own Redis store, key `app:{appID}:oauth-par:{id}`, TTL 60s.
  Part 2 consumes an entry and creates an ordinary `oauthsession.Entry` from it.
- Rate limit: `oauth.authorize.per_ip`, 120/minute, hard-coded, one bucket
  shared by `/oauth2/authorize` and `/oauth2/par`.
- Parameters are read from the body only, as RFC 9126 says.
- A repeated parameter takes its first value, as at the authorization endpoint.
- CIMD clients are not resolved at PAR.
- The stored request has the granted scopes and no `client_secret`.
- Errors are JSON, as at the token endpoint. `invalid_client` is `400`, or `401` with `WWW-Authenticate: Basic` when the client authenticated with the Authorization header (RFC 6749 §5.2).
  Rate limiting is `429`. Every other error is `400`.

## 9. Implementation Order

Each step builds and passes tests on its own:

1. Extract the shared helpers (§3.5). No behaviour change.
2. Add the rate limit definitions, and the limit on `/oauth2/authorize`.
3. Add the `par` store.
4. Add the PAR handler, the route and the wiring.
5. Add the e2e tests.

## 10. Atomic Commit Plan

1. **`Extract OAuth client authentication and rate limit helpers`**
   - Files: `pkg/lib/oauth/handler/client_auth.go` (new),
     `pkg/lib/oauth/handler/ratelimit.go`, `pkg/lib/oauth/handler/handler_token.go`,
     `pkg/lib/oauth/handler/handler_register.go`, `pkg/lib/oauth/handler/handler_authz.go`.
   - Moves `parseClientBasicAuth`, `validateClientSecret`, `checkRateLimit` and
     `validateAuthorizationResource` (§3.5). This is a refactor only, and the
     existing tests pass unchanged.
   - No generated files.

2. **`Rate limit the authorization endpoint per IP`**
   - Files: `pkg/lib/ratelimit/ratelimits.go`, `pkg/lib/oauth/handler/ratelimit.go`,
     `pkg/lib/oauth/handler/handler_authz.go`, `pkg/lib/oauth/handler/handler_authz_test.go`,
     `pkg/lib/oauth/handler/handler_authz_mock_test.go` (generated),
     `pkg/lib/deps/deps_common.go`, `pkg/auth/wire_gen.go` (generated),
     `docs/specs/rate-limit.md`, `docs/BREAKING-CHANGES.md`.
   - Adds §3.6 and §3.7, the authorize unit test, the spec row and the
     breaking-change entry.
   - Wire and mock regeneration go in this commit.

3. **`Add the Pushed Authorization Request store`**
   - Files: `pkg/lib/oauth/par/model.go`, `pkg/lib/oauth/par/store_redis.go`,
     `pkg/lib/oauth/par/deps.go` (all new), `pkg/lib/deps/deps_common.go`.
   - Adds §4.1. Nothing injects `*par.StoreRedis` yet, so `wire_gen.go` does not change.

4. **`Add the Pushed Authorization Request endpoint`**
   - Files: `pkg/lib/oauth/handler/handler_par.go`, `pkg/lib/oauth/handler/result_par.go`,
     `pkg/lib/oauth/handler/handler_par_test.go`, `pkg/lib/oauth/handler/handler_par_mock_test.go` (generated),
     `pkg/lib/oauth/handler/deps.go`, `pkg/auth/handler/oauth/par.go`,
     `pkg/auth/handler/oauth/deps.go`, `pkg/auth/deps.go`, `pkg/lib/deps/deps_common.go`,
     `pkg/auth/wire_handler.go`, `pkg/auth/routes.go`, `pkg/auth/wire_gen.go` (generated).
   - Adds §3.2–§3.4 and §5, with the unit tests.
   - Wire and mock regeneration go in this commit.

5. **`Add e2e tests for the Pushed Authorization Request endpoint`**
   - Files: `e2e/tests/par/par.test.yaml` (new).
   - Covers the cases in §7.

6. **`chore: Update vettedpositions`**, only if `make update-vettedpositions`
   changes `.vettedpositions`.
