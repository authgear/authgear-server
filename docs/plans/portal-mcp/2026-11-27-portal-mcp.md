# Portal MCP server — implementation plan

Spec: [docs/specs/portal-mcp.md](../../specs/portal-mcp.md).

## 1. Goal and scope

Implement, in the portal binary:

1. **Token isolation** for the endpoints that already accept portal bearer tokens: portal GraphQL, the portal Admin API proxy, and the Site Admin API. Where the portal verifies bearer tokens itself (`refresh_token` mode, and siteadmin always), it accepts only a JWT access token (`typ: at+jwt`) whose `aud` contains its authorization server's endpoint. Cookie mode keeps delegating to `/resolve`, which accepts first-party opaque tokens and rejects every third-party token. Either way, the opaque token a third-party client receives without `resource` is rejected (§3).

Opaque tokens from the portal's own client: the portal client is a static first-party SPA. It issues opaque tokens unless `issue_jwt_access_token: true`. Every generated portal/siteadmin client sets it: `config.GenerateOAuthConfigFromOptions` (`pkg/lib/config/generate.go`), used by `authgear init` and therefore ONCE, and `e2e/var/authgear.yaml`. `refresh_token` mode already rejects opaque tokens today, because `jwtutil.SplitWithoutVerify` fails, so a `refresh_token` deployment whose portal client issues opaque tokens does not work now either. Cookie mode, the default and the one that tolerates an opaque portal client, is not touched by this plan. No deployment that works today loses access.
2. **The MCP endpoint**: `POST <portal origin>/api/mcp` with three tools, plus the Protected Resource Metadata endpoint (§4).
3. **The `authgear-portal internal mcp setup` command**, and running it from local dev setup (§5). Authgear ONCE is not changed.

Out of scope: everything the spec lists as out of scope or future work.

## 2. Fixed behavioral decisions

| Decision | Choice |
|---|---|
| MCP protocol library | `github.com/modelcontextprotocol/go-sdk` v1.8.0, stateless Streamable HTTP, JSON responses |
| Portal/siteadmin audience check | `aud` must contain the origin of `AUTHGEAR_ENDPOINT` (or `SITEADMIN_AUTHGEAR_ENDPOINT`). No `iss` check: the spec only requires `aud`, and Authgear's default `aud` and `iss` are the same origin. |
| MCP token check | A JWT access token (`typ: at+jwt`); an opaque bearer gives 401, signature against the portal project's JWKS, `iss` = origin of `AUTHGEAR_ENDPOINT`, `aud` contains `<request origin>/api/mcp`, `exp` required and not passed |
| Request origin for MCP | `httputil.GetProto(r, trustProxy)` + `://` + `httputil.GetHost(r, trustProxy)` |
| Per-tool scope → HTTP 403 | The handler reads the JSON-RPC body before the SDK does. For `tools/call` it checks the tool's scope, and returns 403 + `insufficient_scope` when the scope is missing. Each tool handler checks the scope again as defense in depth. |
| JSON-RPC batch (array body) | Rejected with 400 before the SDK sees it, so the scope peek cannot be bypassed |
| `tools/list` | Lists all three tools regardless of scope |
| User identity for reused services | The verified token becomes `session.WithSessionInfo(ctx, &model.SessionInfo{IsValid: true, UserID: sub})`, so `AuthzService.CheckAccessOfViewer` and `AuditService.Log` work unchanged |
| Checksum | `checksum.CRC32IEEEInHex` of the stored `authgear.yaml` bytes. This is the same value as `AppResource.checksum` in portal GraphQL. |
| Audit payload on update | `ProjectAppUpdatedEventPayload{AppConfigOld, AppConfigNew, AppConfigDiff}` with `UpdatedSecrets`/`UpdatedResources` nil. This matches the portal's `updateApp(appConfig:)` save. |
| Unexpected errors in tools | Logged, then returned as a JSON-RPC internal error (not `isError`). `isError` is reserved for the failures in the spec's Errors table. |
| Setup command and http origins | Resource URI is registered as given, http included, without `FormatResourceURI` (spec: Registering the MCP resource) |
| Setup command and app DB | App DB credentials come from the portal project's effective secrets, resolved through the config source (DB) plus `APP_CUSTOM_RESOURCE_DIRECTORY` base resources, as the portal server resolves them |
| Setup command and Resource name / Scope descriptions | Not set and not touched. The spec's target state does not include them. |

## 3. Access token isolation (portal and siteadmin)

### 3.1 Audit of the current state

All three bearer surfaces go through `session.SessionInfoMiddleware`:

| Surface | Route chain | Session mode |
|---|---|---|
| Portal GraphQL `/api/graphql` | `graphqlChain` (`pkg/portal/routes.go`) | `AUTHGEAR_WEB_SDK_SESSION_TYPE` (default `cookie`) |
| Portal Admin API proxy `/api/apps/:appid/*path` | `adminAPIChain` | same |
| Site Admin API | `apiChain` (`pkg/siteadmin/routes.go`) | always `refresh_token` (`provideSiteAdminSessionInfoMiddleware`) |

Findings:

| Mode / token | Today | Correct per spec? |
|---|---|---|
| `refresh_token`: JWT from a **third-party** client bound to a Resource (MCP token, CIMD/DCR client, any other Resource) | **Accepted.** `jwtToSessionInfo` (`pkg/portal/session/middleware_session_info.go`) checks only the signature, `typ`, `exp`/`nbf`. There is no `aud` or `iss` check. | **No: isolation gap.** It affects portal GraphQL and the Admin API proxy in refresh_token deployments (ONCE sets `refresh_token`, `once/bashrc:8`) and the Site Admin API everywhere. A third-party MCP client a user consented to could call siteadmin or the whole portal API as that user. |
| `refresh_token`: JWT from a **first-party** client bound to a Resource | Accepted | No: same gap |
| `refresh_token`: opaque token, e.g. from a third-party client (dynamic or static) that omitted `resource` | Rejected, but only implicitly: `jwtutil.SplitWithoutVerify` fails on a non-JWT, giving an invalid session | Yes. The plan makes this an explicit, tested requirement so the `aud` change cannot loosen it. |
| `refresh_token`: dynamic first-party client, no `resource` (`aud = [endpoint]`) | Accepted | Yes: a first-party IAT is trusted by the project (spec: client.md) |
| `cookie`: any third-party token as bearer, opaque or JWT | `/resolve` returns invalid (`pkg/resolver/handler/resolve.go`, `!clientLike.IsFirstParty`, checked for both `TokenTypeOpaque` and `TokenTypeJWT`) | Yes |
| `cookie`: first-party token, resource-bound or not | Accepted by `/resolve` | Yes, by design (`/resolve` accepts any first-party token) |

Pre-existing bug found along the way: `getJWKs` caches under the single key `"jwks"` in a package-level cache. Portal and siteadmin run in the same process (`cmd/portal/server/server.go`, `ServeSiteadmin`) with separate `AuthgearConfig`s. When `SITEADMIN_AUTHGEAR_ENDPOINT` differs from `AUTHGEAR_ENDPOINT`, whichever server fetches first poisons the other's keys. It is fixed in the same refactor by keying the cache by JWKS URI.

### 3.2 Changes

**New file `pkg/portal/session/jwks.go`.** Move JWKS fetching out of the middleware so the MCP verifier can share it:

```go
// EndpointOrigin returns scheme://host of an Authgear endpoint, the value of
// iss and of the default aud of its JWT access tokens.
func EndpointOrigin(endpoint string) (string, error)

type JWKSProvider struct {
	AuthgearConfig *portalconfig.AuthgearConfig
	HTTPClient     HTTPClient
}

// GetJWKs is the current SessionInfoMiddleware.getJWKs body. The cache key is
// now the JWKS URI instead of the constant "jwks".
func (p *JWKSProvider) GetJWKs(ctx context.Context) (jwk.Set, error)
```

- `EndpointOrigin`: `url.Parse`, require a non-empty scheme and host, return `(&url.URL{Scheme: u.Scheme, Host: u.Host}).String()`.
- `session.DependencySet` gains `wire.Struct(new(JWKSProvider), "*")`.

**`pkg/portal/session/middleware_session_info.go`**

- `SessionInfoMiddleware` fields become `AuthgearConfig`, `JWKS *JWKSProvider`, `Clock`. `HTTPClient` moves into `JWKSProvider`.
- `handleAuthorizationHeader`:
  1. `jwkSet, err := m.JWKS.GetJWKs(ctx)`. It panics on error, as today.
  2. `audience, err := EndpointOrigin(m.AuthgearConfig.Endpoint)`. It panics on error, because this is a config error.
  3. `sessionInfo = jwtToSessionInfo(jwkSet, audience, m.Clock, r.Header)`.
- `jwtToSessionInfo` becomes `func jwtToSessionInfo(jwkSet jwk.Set, audience string, clk clock.Clock, header http.Header) *model.SessionInfo`. It adds `jwt.WithAudience(audience)` to `jwt.ParseString`. A failure returns the zero-value (invalid) `SessionInfo`, as with other verification failures.
- The acceptance order is fixed, and each step rejects on failure:
  1. `Bearer ` prefix
  2. parses as a JWS whose header `typ` is `at+jwt`. This is what rejects an opaque access token, so keep it before any lookup and never add an opaque-token fallback here, such as calling `/resolve` or introspection.
  3. signature
  4. `exp`/`nbf`
  5. `aud` contains the endpoint origin

**`pkg/siteadmin/deps.go`**: `provideSiteAdminSessionInfoMiddleware` builds `&session.JWKSProvider{AuthgearConfig: &cfg, HTTPClient: httpClient}` from the copied config, so siteadmin checks against `SITEADMIN_AUTHGEAR_ENDPOINT`.

Regenerate `pkg/portal/wire_gen.go` and `pkg/siteadmin/wire_gen.go`.

### 3.3 Compatibility

- No BREAKING-CHANGES entry. In a working deployment the portal SPA signs in against `AUTHGEAR_ENDPOINT` (served to it through `system-config.json`), so its tokens' `aud` is that origin. `EndpointOrigin` normalizes a trailing slash or path. A resource-bound token at the portal or siteadmin was never supported.
- Cookie-mode deployments are unaffected because the bearer path is not used. A portal client that issues opaque tokens keeps working there.
- Opaque bearers in `refresh_token` mode and at siteadmin were already rejected. This plan only makes that explicit and tested (see §1).

## 4. MCP endpoint

### 4.1 Dependency

- `go.mod`/`go.sum`: add `github.com/modelcontextprotocol/go-sdk v1.8.0`. Its requirements, such as `github.com/google/jsonschema-go` and `github.com/yosida95/uritemplate/v3`, come in as indirect dependencies.
- Run `govulncheck` on the new module set. Confirm no new import is listed in `.bandimportpackages`.

### 4.2 Package layout

New package `pkg/portal/mcp` (imported as `portalmcp` where it would clash with the SDK's `mcp`):

| File | Contents |
|---|---|
| `scope.go` | `ScopeProjectsRead = "projects:read"`, `ScopeProjectsWrite = "projects:write"`, `var AllScopes = []string{ScopeProjectsRead, ScopeProjectsWrite}`; tool names `ToolListProjects`, `ToolGetProjectConfig`, `ToolUpdateProjectConfig`; `func RequiredScope(toolName string) (scope string, ok bool)` |
| `resource.go` | `const Path = "/api/mcp"`, `const ProtectedResourceMetadataPath = "/.well-known/oauth-protected-resource/api/mcp"`, `func Origin(r *http.Request, trustProxy bool) string`, `func ResourceURI(origin string) string`, `func ProtectedResourceMetadataURL(origin string) string` |
| `token.go` | `AccessToken`, `ErrInvalidToken`, `TokenVerifier` |
| `context.go` | `withAccessToken(ctx, *AccessToken) context.Context`, `getAccessToken(ctx) *AccessToken` |
| `service.go` | `Service`: the three operations, independent of MCP types |
| `errors.go` | The tool failure types and their agent-facing messages |
| `server.go` | `NewServer(svc *Service) *mcp.Server`: builds the SDK server and registers tools |
| `tools.go` | Tool input/output structs and the SDK handler functions |

HTTP glue lives in `pkg/portal/transport` alongside the other handlers:

| File | Contents |
|---|---|
| `transport/mcp_handler.go` | `ConfigureMCPRoute`, `MCPHandler` |
| `transport/mcp_protected_resource_metadata_handler.go` | `ConfigureMCPProtectedResourceMetadataRoute`, `MCPProtectedResourceMetadataHandler` |

### 4.3 Token verification (`pkg/portal/mcp/token.go`)

```go
var ErrInvalidToken = errors.New("invalid MCP access token")

type AccessToken struct {
	UserID string
	Scopes []string
}

func (t *AccessToken) HasScope(scope string) bool

type TokenVerifier struct {
	AuthgearConfig *portalconfig.AuthgearConfig
	JWKS           *session.JWKSProvider
	Clock          clock.Clock
}

func (v *TokenVerifier) Verify(ctx context.Context, rawToken string, resourceURI string) (*AccessToken, error)
```

`Verify`:

1. `jwtutil.SplitWithoutVerify`. The header `typ` must be `at+jwt`, else `ErrInvalidToken`.
2. `jwkSet, err := v.JWKS.GetJWKs(ctx)`. An error is returned as is and becomes a 500.
3. `issuer, err := session.EndpointOrigin(v.AuthgearConfig.Endpoint)`. An error is returned as is.
4. `jwt.ParseString(rawToken, jwt.WithVerify(true), jwt.WithKeySet(jwkSet), jwt.WithClock(...), jwt.WithAcceptableSkew(duration.ClockSkew), jwt.WithIssuer(issuer), jwt.WithAudience(resourceURI), jwt.WithRequiredClaim(jwt.ExpirationKey))`. Any error gives `ErrInvalidToken` (wrapped with `fmt.Errorf("%w: %w", ErrInvalidToken, err)`).
5. `sub` must be non-empty, else `ErrInvalidToken`.
6. `scope` claim: a string split with `strings.Fields`. A missing scope gives no scopes.

The jwtClock adapter in `pkg/portal/session` is exported as `session.JWTClock` so it can be reused here.

### 4.4 HTTP handler (`pkg/portal/transport/mcp_handler.go`)

```go
func ConfigureMCPRoute(route httproute.Route) httproute.Route  // POST/GET/DELETE /api/mcp

type MCPTokenVerifier interface {
	Verify(ctx context.Context, rawToken string, resourceURI string) (*portalmcp.AccessToken, error)
}

type MCPHandler struct {
	TrustProxy config.TrustProxy
	Verifier   MCPTokenVerifier
	Service    *portalmcp.Service
}

func (h *MCPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request)
```

Method set: GET and DELETE are routed too, so that the SDK's stateless handler answers them with 405 as Streamable HTTP requires, instead of the static-assets fallback.

`ServeHTTP` call flow, once per request:

1. `origin := portalmcp.Origin(r, bool(h.TrustProxy))`, `resourceURI := portalmcp.ResourceURI(origin)`, `metadataURL := portalmcp.ProtectedResourceMetadataURL(origin)`.
2. Extract the bearer token: `Authorization` with a case-insensitive `Bearer` scheme and exactly one token. Missing or malformed → `writeMCPUnauthorized(w, metadataURL)`.
3. `token, err := h.Verifier.Verify(ctx, raw, resourceURI)`. `errors.Is(err, ErrInvalidToken)` → `writeMCPUnauthorized`. Any other error → `panic(err)`, handled by the panic middleware → 500, like the portal's other JWKS failures.
4. For `POST`, the scope peek: `body, err := io.ReadAll(r.Body)` (already bounded by the root chain's body-limit middleware). Restore with `r.Body = io.NopCloser(bytes.NewReader(body))`, then `requiredScope, rejectBatch := mcpRequiredScope(body)`.
   - `mcpRequiredScope(body []byte) (scope string, isBatch bool)`: the first non-whitespace byte `[` → `isBatch = true`. Otherwise it decodes `struct{ Method string; Params struct{ Name string } }`. When `Method == "tools/call"` it returns `portalmcp.RequiredScope(Params.Name)`. Undecodable JSON, other methods and unknown tool names return `""`, and the SDK then produces the proper JSON-RPC error.
   - `isBatch` → 400 with JSON-RPC error `-32600` "batch requests are not supported".
   - `requiredScope != "" && !token.HasScope(requiredScope)` → `writeMCPInsufficientScope(w, requiredScope, metadataURL)`.
5. `ctx = session.WithSessionInfo(ctx, &model.SessionInfo{IsValid: true, UserID: token.UserID})`, then `ctx = portalmcp.WithAccessToken(ctx, token)`.
6. `sdk := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return portalmcp.NewServer(h.Service) }, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, DisableLocalhostProtection: true})`, then `sdk.ServeHTTP(w, r.WithContext(ctx))`.
   - `DisableLocalhostProtection`: the portal sits behind a reverse proxy on loopback (e.g. nginx → `localhost:3003`), where the SDK's DNS-rebinding check would refuse every public `Host`. Requests are bearer-authenticated with no cookies, so the check protects nothing here.

Response helpers:

```go
func writeMCPUnauthorized(w http.ResponseWriter, metadataURL string)
// 401, WWW-Authenticate: Bearer resource_metadata="<metadataURL>"

func writeMCPInsufficientScope(w http.ResponseWriter, scope string, metadataURL string)
// 403, WWW-Authenticate: Bearer error="insufficient_scope", scope="<scope>", resource_metadata="<metadataURL>"
```

Header values are formatted as `key="%s"`. Every value is a scope constant or an origin from `GetHost`/`GetProto`, and the code must not insert any other input.

Route chain (`pkg/portal/routes.go`). The MCP route must **not** include `newSessionInfoMiddleware`, because the handler sets the session itself:

```go
mcpChain := httproute.Chain(
	rootChain,
	securityMiddleware,
	httproute.MiddlewareFunc(httputil.NoStore),
)
router.Add(transport.ConfigureMCPRoute(mcpRoute), p.Handler(newMCPHandler))
router.Add(transport.ConfigureMCPProtectedResourceMetadataRoute(mcpRoute), p.Handler(newMCPProtectedResourceMetadataHandler))
```

`pkg/portal/wire.go` gets the `newMCPHandler` and `newMCPProtectedResourceMetadataHandler` injectors. `pkg/portal/deps.go` gets:
- `portalmcp.DependencySet`: `wire.Struct(new(TokenVerifier), "*")`, `wire.Struct(new(Service), "*")`, and binds for the service interfaces
- `session.DependencySet`, for `JWKSProvider`
- `wire.Bind(new(transport.MCPTokenVerifier), new(*portalmcp.TokenVerifier))`

`transport.DependencySet` adds both handler structs. Regenerate `pkg/portal/wire_gen.go`.

### 4.5 Protected Resource Metadata

```go
func ConfigureMCPProtectedResourceMetadataRoute(route httproute.Route) httproute.Route // GET /.well-known/oauth-protected-resource/api/mcp

type MCPProtectedResourceMetadataHandler struct {
	TrustProxy     config.TrustProxy
	AuthgearConfig *portalconfig.AuthgearConfig
}
```

The handler writes JSON with `resource` = `ResourceURI(origin)`, `authorization_servers` = `[EndpointOrigin(AuthgearConfig.Endpoint)]`, `scopes_supported` = `portalmcp.AllScopes`, and `bearer_methods_supported` = `["header"]`. It uses `oauthex.ProtectedResourceMetadata` from the SDK as the struct. It also sets `Access-Control-Allow-Origin: *`, because the metadata is public discovery data, as the SDK's own handler does.

### 4.6 Service (`pkg/portal/mcp/service.go`)

```go
type AppService interface {
	GetAppList(ctx context.Context, userID string) ([]*model.AppListItem, error)
	Get(ctx context.Context, id string) (*model.App, error)
	LoadRawAppConfigFile(ctx context.Context, app *model.App) ([]byte, string, error)
	UpdateResources(ctx context.Context, app *model.App, updates []appresource.Update) error
}
type AuthzService interface {
	CheckAccessOfViewer(ctx context.Context, appID string) (userID string, err error)
}
type AuditService interface {
	Log(ctx context.Context, app *model.App, payload event.NonBlockingPayload) error
}

type Service struct {
	AppService   AppService
	AuthzService AuthzService
	AuditService AuditService
}

type Project struct {
	ProjectID    string `json:"project_id"`
	PublicOrigin string `json:"public_origin"`
}
type ProjectConfig struct {
	Config   string `json:"config"`
	Checksum string `json:"checksum"`
}

func (s *Service) ListProjects(ctx context.Context, userID string) ([]Project, error)
func (s *Service) GetProjectConfig(ctx context.Context, projectID string) (*ProjectConfig, error)
func (s *Service) UpdateProjectConfig(ctx context.Context, projectID string, configYAML string, checksum string) (newChecksum string, err error)
```

**Supporting change, `pkg/portal/service/app.go`.** Add

```go
func (s *AppService) LoadRawAppConfigFile(ctx context.Context, app *model.App) ([]byte, string, error)
```

and make `LoadRawAppConfig` call it and unmarshal the bytes. Today the raw bytes are only reachable base64-encoded through GraphQL `resources`.

**Supporting change, `pkg/lib/config/configsource/loader.go`.** Add `var ErrInvalidSecretConfig = errors.New("invalid secret config")` and change the wrap to `fmt.Errorf("%w: %w", ErrInvalidSecretConfig, err)`. The message text is unchanged, so portal UI error display is unaffected.

`ListProjects(ctx, userID)`:
1. `AppService.GetAppList(ctx, userID)`. This is already sorted by app ID ascending.
2. Map each item to `Project{item.AppID, item.PublicOrigin}`, and return an empty slice rather than nil.

`GetProjectConfig(ctx, projectID)`:
1. `s.authorize(ctx, projectID)` → `ErrProjectNotFound` (see below).
2. `app, err := AppService.Get(ctx, projectID)`.
3. `data, sum, err := AppService.LoadRawAppConfigFile(ctx, app)`, then return `{string(data), sum}`.

`UpdateProjectConfig(ctx, projectID, configYAML, checksum)`:
1. `s.authorize(ctx, projectID)`.
2. `checksum == ""` → `ErrChecksumMismatch`. `applyUpdates` treats an empty checksum as "skip the check", which the spec forbids.
3. `jsonBytes, err := yaml.YAMLToJSON([]byte(configYAML))` (`sigs.k8s.io/yaml`). An error gives `&ConfigSyntaxError{Err: err}`.
4. Decode `struct{ ID string `json:"id"` }` from `jsonBytes`. `ID != projectID` gives `&IDChangedError{ProjectID: projectID}`.
5. `app, err := AppService.Get(ctx, projectID)`, then `oldConfig := app.Context.Config.AppConfig`.
6. `err = AppService.UpdateResources(ctx, app, []appresource.Update{{Path: configsource.AuthgearYAML, Data: []byte(configYAML), Checksum: checksum}})`. Errors are classified in this order:
   - `apierrors.IsAPIErrorWithCondition(err, func(e *apierrors.APIError) bool { return e.Reason == "ResourceUpdateConflict" })` (the reason of `appresource.ResourceUpdateConflict`) → `ErrChecksumMismatch`
   - the same check for reason `"ResourceTooLarge"` (`appresource.ResouceTooLarge`) → `&ConfigValidationError{}` with one violation `<root>: file exceeds <max_size> bytes`, taking `max_size` from the error details
   - `errors.Is(err, configsource.ErrInvalidSecretConfig)` with `errors.As(err, &aggErr)` → `&SecretRequiredError{Violations: aggErr.Errors}`
   - `errors.As(err, &aggErr)` → `&ConfigValidationError{Violations: aggErr.Errors}`
   - anything else → return `err` unchanged (unexpected)
7. `newApp, err := AppService.Get(ctx, projectID)`, then `diff, err := config.DiffAppConfig(oldConfig, newApp.Context.Config.AppConfig)`.
8. `AuditService.Log(ctx, newApp, &nonblocking.ProjectAppUpdatedEventPayload{AppConfigOld: oldConfig, AppConfigNew: newApp.Context.Config.AppConfig, AppConfigDiff: diff})`. An error is returned, as in `updateApp`.
9. `_, newChecksum, err := AppService.LoadRawAppConfigFile(ctx, newApp)`, then return `newChecksum`.

`authorize(ctx, projectID) error`: `_, err := AuthzService.CheckAccessOfViewer(ctx, projectID)`. `errors.Is(err, service.ErrForbidden)` gives `ErrProjectNotFound`. Any other error is returned. A non-existent project is also `ErrForbidden` (no collaborator row), so the spec's "indistinguishable" holds.

Role: `CheckAccessOfViewer` admits any collaborator, and the only roles are `owner` and `editor`, which matches the spec.

### 4.7 Errors (`pkg/portal/mcp/errors.go`)

| Type | Message (`Error()`) |
|---|---|
| `ErrProjectNotFound` | `project not found, or you are not a collaborator of it. Call list_projects to see the projects you can access.` |
| `ErrChecksumMismatch` | `authgear.yaml has changed since it was read. Call get_project_config again and reapply your edit to the new config.` |
| `*ConfigSyntaxError{Err}` | `config is not valid YAML: <Err>. Fix the syntax and call update_project_config again.` (the sigs.k8s.io/yaml error includes the line) |
| `*ConfigValidationError{Violations []validation.Error}` | `config is invalid. Fix each violation and call update_project_config again:` + one line per violation from `validation.Error.String()` (`<json pointer>: <kind>` + details) |
| `*SecretRequiredError{Violations}` | `config needs secrets that are not set:` + violations + `Set them in the portal first; secrets cannot be set through MCP.` |
| `*IDChangedError{ProjectID}` | `id must stay "<ProjectID>". Keep id as it was and call update_project_config again.` |

`func IsToolError(err error) bool` recognizes these types.

### 4.8 Tools (`server.go`, `tools.go`)

```go
var schemaCache = mcp.NewSchemaCache()

func NewServer(svc *Service) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "authgear-portal", Version: version.Version}, &mcp.ServerOptions{SchemaCache: schemaCache})
	mcp.AddTool(s, listProjectsTool, h.listProjects)
	mcp.AddTool(s, getProjectConfigTool, h.getProjectConfig)
	mcp.AddTool(s, updateProjectConfigTool, h.updateProjectConfig)
	return s
}
```

`NewServer` is called once per request, which the SDK's stateless mode requires. The package-level `SchemaCache` avoids re-reflecting the schemas on every request.

| Tool | Input struct | Output struct | Annotations |
|---|---|---|---|
| `list_projects` | `struct{}` | `ListProjectsOutput{Projects []Project \`json:"projects"\`}` | `ReadOnlyHint: true` |
| `get_project_config` | `GetProjectConfigInput{ProjectID string \`json:"project_id"\`}` | `ProjectConfig` | `ReadOnlyHint: true` |
| `update_project_config` | `UpdateProjectConfigInput{ProjectID, Config, Checksum string}` (json `project_id`, `config`, `checksum`; all required) | `UpdateProjectConfigOutput{Checksum string \`json:"checksum"\`}` | `ReadOnlyHint: false`, `DestructiveHint: ptr(true)`, `IdempotentHint: true` |

Each tool has a one-line `Description`. `update_project_config`'s description states that `config` is the complete file and `checksum` comes from `get_project_config`.

Each handler (`func(ctx, *mcp.CallToolRequest, In) (*mcp.CallToolResult, Out, error)`):

1. `requireScope(ctx, scope)`: `getAccessToken(ctx)`. A missing token or scope returns `&jsonrpc.Error{Code: jsonrpc.CodeInvalidRequest, Message: "insufficient scope"}`. This is defense in depth only, since §4.4 has already returned 403.
2. Call the `Service` method. `list_projects` takes the user ID from `session.GetValidSessionInfo(ctx).UserID`.
3. Error mapping:
   - `IsToolError(err)` → `return nil, zero, err`. The SDK turns a plain error into `CallToolResult{IsError: true, Content: [text err.Error()]}`.
   - Otherwise `logger.WithError(err).Error(ctx, "portal mcp tool failed")`, then return `&jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "internal error"}`.
4. On success, return `nil, out, nil`. The SDK fills in `structuredContent` and a text copy.

## 5. Setup command

### 5.1 `resourcescope` support (`pkg/lib/resourcescope/resource.go`)

```go
// NewResourceURIWithoutValidation is for Resources registered by Authgear itself
// (docs/specs/portal-mcp.md), which skip the Resource URI Requirements.
func NewResourceURIWithoutValidation(str string) newResourceURI
```

The authorization and token endpoints never apply `FormatResourceURI` to a request's `resource` (`handler_authz.go validateResource`, `resource_access_policy.go newGrantScopes`). An `http://` Resource therefore works at runtime once it is stored.

### 5.2 Command wiring (`cmd/portal/cmd/cmdinternal/mcp.go`, new)

```go
var cmdInternalMCP = &cobra.Command{Use: "mcp", Short: "Portal MCP server"}
var cmdInternalMCPSetup = &cobra.Command{Use: "setup", Short: "Register the portal MCP resource and enable CIMD", RunE: ...}
```

- Flags:
  - `binder.BindString(..., portalcmd.ArgDatabaseURL)` and `ArgDatabaseSchema`: the global DB holding the config source.
  - New `portalcmd.ArgAppCustomResourceDirectory` (`app-custom-resource-directory`, env `APP_CUSTOM_RESOURCE_DIRECTORY`), optional. Deployments that keep the `db` secret as a base resource, not in the config source, need it so the command resolves the same effective secrets as the portal server.
  - `--app-id` and `--portal-origin`: both cobra flags, both required.
- `cmdInternal.AddCommand(cmdInternalMCP)` and `cmdInternalMCP.AddCommand(cmdInternalMCPSetup)` go in `internal.go`'s `init`.
- `RunE` calls `internal.SetupMCP(ctx, internal.SetupMCPOptions{...})` and prints each `SetupMCPResult` line: `resource: created|updated|noop`, `scope projects:read: ...`, `scope projects:write: ...`, `cimd: enabled|noop`.

### 5.3 `cmd/portal/internal/mcp_setup.go` (new)

```go
type SetupMCPOptions struct {
	DatabaseURL                string
	DatabaseSchema             string
	AppCustomResourceDirectory string
	AppID                      string
	PortalOrigin               string
}

type SetupMCPResult struct {
	Resource      UpsertResult
	Scopes        map[string]UpsertResult
	CIMDEnabled   bool // false = was already enabled
}

type UpsertResult string // "created" | "updated" | "noop"

func SetupMCP(ctx context.Context, opts SetupMCPOptions) (*SetupMCPResult, error)
func mcpResourceURI(portalOrigin string) (string, error)
func newDatabaseConfigSource(opts SetupMCPOptions, pool *db.Pool) *configsource.Database
func upsertMCPResource(ctx context.Context, cmds *resourcescope.Commands, resourceURI string) (UpsertResult, map[string]UpsertResult, error)
func enableCIMD(ctx context.Context, src *configsource.Database, appCtx *config.AppContext) (bool, error)
```

`SetupMCP` flow:

1. `resourceURI, err := mcpResourceURI(opts.PortalOrigin)`. It parses the origin. The scheme must be `http` or `https`, the host non-empty, the path empty or `/`, with no query, fragment or userinfo. It returns `scheme://host` + `portalmcp.Path`.
2. `pool := db.NewPool()`, then `src := newDatabaseConfigSource(opts, pool)`. This is the same `configsource.Database` the portal server builds, by hand with these fields:
   - `BaseResources`: `resource.NewManagerWithDir` with `resource.DefaultRegistry`, `runtimeresource.EmbedFS_resources_authgear`, and `CustomResourceDir: opts.AppCustomResourceDirectory`
   - store and plan factories from `globaldb.NewSQLBuilder`
   - `DatabaseHandleFactory` from `configsource.NewDatabaseHandleFactory`
   - `ResolveAppIDType: ResolveAppIDTypePath`
   
   Then `src.Open(ctx)` and `defer src.Close()`.
3. `src.ResolveContext(ctx, opts.AppID, func(ctx, appCtx) error { ... })`:
   1. `creds, ok := appCtx.Config.SecretConfig.LookupData(config.DatabaseCredentialsKey).(*config.DatabaseCredentials)`. A missing secret → `fmt.Errorf("project %s has no database credentials", appID)`.
   2. Build the app-DB handle and commands the way `cmd/authgear/importer` does:
      - `handle := appdb.NewHandle(pool, config.NewDefaultDatabaseEnvironmentConfig(), creds)`
      - `cmds := &resourcescope.Commands{Store: &resourcescope.Store{SQLBuilder: appdb.NewSQLBuilderApp(creds, config.AppID(opts.AppID)), SQLExecutor: appdb.NewSQLExecutor(handle), Clock: clock.NewSystemClock()}}`
   3. `handle.WithTx(ctx, func(ctx) error { result.Resource, result.Scopes, err = upsertMCPResource(ctx, cmds, resourceURI) })`
   4. `result.CIMDEnabled, err = enableCIMD(ctx, src, appCtx)`

`upsertMCPResource`:

```
allowAll := &model.AccessPolicyPatch{all four fields: ptr true}
r, err := cmds.GetResourceByURI(ctx, uri)
  ErrResourceNotFound → cmds.CreateResource(ctx, &NewResourceOptions{URI: NewResourceURIWithoutValidation(uri), AccessPolicy: allowAll}) → "created"
  other err → return
  found, r.AccessPolicy already all true → "noop"
  found otherwise → cmds.UpdateResource(ctx, &UpdateResourceOptions{ResourceURI: uri, AccessPolicy: allowAll}) → "updated"
for each s in portalmcp.AllScopes (once per scope):
  sc, err := cmds.Store.GetResourceScope(ctx, r.ID, s)
    ErrScopeNotFound → cmds.CreateScope(ctx, uri, &NewScopeOptions{Scope: NewScope(ctx, s), AccessPolicy: allowAll}) → "created"
    all true → "noop"
    otherwise → cmds.UpdateScope(ctx, &UpdateScopeOptions{ResourceURI: uri, Scope: s, AccessPolicy: allowAll}) → "updated"
```

Name and description are never written (§2).

`enableCIMD`:
1. Read the stored app-level file: `appCtx.Resources.Read(ctx, configsource.AppConfig, resource.AppFile{Path: configsource.AuthgearYAML})`, which gives `[]byte`.
2. `yaml.Unmarshal` into `map[string]any` (`sigs.k8s.io/yaml`, as the migrate commands do). `oauth.client_id_metadata_document.enabled == true` → return `false` (noop).
3. Set it with the `mapSet` helper pattern. That helper lives in `cmd/portal/cmd/cmdinternal/utils.go` and is unexported there, so the three-level set is written inline. Then `yaml.Marshal`.
4. `config.Parse(ctx, out)` must succeed. This guards against writing an invalid file.
5. `src.UpdateDatabaseSource(ctx, appID, []*resource.ResourceFile{{Location: resource.Location{Path: configsource.AuthgearYAML}, Data: out}})`. Running servers reload through the `config_source_change` trigger.

The two writes (app DB, then config source) are not atomic. Re-running the command converges, and the spec requires it to be safe to re-run.

### 5.4 Setup scripts and proxies

| File | Change |
|---|---|
| `scripts/sh/setup-dev.sh` | New step after 5a: `"${GO_RUN[@]}" ./cmd/portal internal mcp setup --app-id accounts --portal-origin http://localhost:8000` (not `\|\| true`, since it is idempotent and a failure should be visible) |
| `nginx.conf` (dev) | Servers `8000` and `8001` send only `^/api` to the portal backend. Add `location /.well-known/oauth-protected-resource { proxy_pass http://host.docker.internal:3003; ... }` with the same proxy headers as the `^/api` block, and **no** `auth_request`. Servers `8010`/`8011` already send everything to `:3003`. |
| `CONTRIBUTING.md`, `.claude/skills/bootstrap-local-dev/SKILL.md` | List the new setup step next to the existing `collaborator add` / `domain create-custom` steps |

## 6. Test plan

All Go tests use GoConvey, which is what `pkg/portal/session`, `pkg/portal/service`, `pkg/portal/transport`, `pkg/lib/resourcescope` and `cmd/portal/cmd/cmdinternal` already use.

**Unit tests**

| File | Cases |
|---|---|
| `pkg/portal/session/middleware_session_info_test.go` | Extend `signToken` with `aud` and `iss`. `aud` = endpoint origin → valid. `aud` = `https://other/api/mcp` → invalid. `aud` missing → invalid. Endpoint with a trailing slash still matches. An opaque token (random base64url string, the shape `oauth` issues) → invalid. |
| `pkg/portal/session/jwks_test.go` | `EndpointOrigin`: path stripped, trailing slash, missing scheme → error. Two providers with different endpoints do not share a cache entry (httptest servers returning different key sets). |
| `pkg/portal/mcp/token_test.go` | Valid token, with scopes parsed. Wrong `typ`. Wrong `iss`. `aud` = endpoint origin, i.e. a first-party portal token → `ErrInvalidToken`. `aud` = other resource. Expired. Missing `exp`. Missing `sub`. Bad signature. Opaque token → `ErrInvalidToken`. |
| `pkg/portal/mcp/service_test.go` (gomock on the three interfaces) | `ListProjects` mapping and empty list. Not a collaborator → `ErrProjectNotFound`. Empty checksum. YAML syntax error. `id` changed. Conflict reason → `ErrChecksumMismatch`. Secret error → `SecretRequiredError`. Aggregated validation error → `ConfigValidationError`. Unexpected error passes through. Success logs audit with the old/new/diff and returns the new checksum. |
| `pkg/portal/transport/mcp_handler_test.go` | No bearer → 401 + exact `WWW-Authenticate`. Invalid token → 401. `tools/call get_project_config` without `projects:read` → 403 + `insufficient_scope` header. `update_project_config` with only `projects:read` → 403 with `scope="projects:write"`. Batch body → 400. `tools/list` with no scopes → 200 and three tools. The origin comes from `X-Forwarded-*` when `TrustProxy`. |
| `pkg/portal/transport/mcp_protected_resource_metadata_handler_test.go` | Exact JSON body for a proxied origin |
| `pkg/lib/config/configsource/loader_test.go` (add if absent; otherwise wherever `LoadConfig` is tested) | A missing secret error `errors.Is` `ErrInvalidSecretConfig`, and the message is unchanged |
| `cmd/portal/internal/mcp_setup_test.go` | `mcpResourceURI`: http/https accepted; path, query, userinfo and a non-http scheme rejected; trailing slash normalized |

**E2E** (`e2e/tests/portal_mcp/`, YAML; portal at `:4004`, siteadmin at `:4003`, auth server at `:4000`). The Resource `http://localhost:4004/api/mcp` and its Scopes are inserted by a `custom_sql` fixture, since the Admin API enforces https. A collaborator row for the test user is also seeded. Tokens come from `oauth_setup` with `oauth_setup_resource` for a CIMD or DCR third-party client, following `e2e/tests/resource_indicator/dynamic_clients.test.yaml`.

| Test | Asserts |
|---|---|
| `metadata.test.yaml` | PRM JSON and 401 `WWW-Authenticate` on `/api/mcp` |
| `list_and_get.test.yaml` | `list_projects` returns the seeded project. `get_project_config` returns YAML + checksum. A non-collaborator project → `isError` with the list_projects hint. |
| `update.test.yaml` | Success with a new checksum and a `project.app.updated` audit row (`audit_query`). Stale checksum → `isError`. `id` change → `isError`. Invalid config → `isError` with a JSON pointer. |
| `scope.test.yaml` | Token with only `projects:read` calling `update_project_config` → HTTP 403 |
| `isolation.test.yaml` | A CIMD/DCR third-party client authorizing **without** `resource` receives an opaque access token. That token → siteadmin 401, and → `/api/mcp` 401. An MCP token (third-party, `aud` = MCP URI) → siteadmin `GET` apps → 401. A first-party token bound to another Resource → siteadmin 401. A normal first-party token → siteadmin 200. A normal first-party token → `/api/mcp` → 401. |

The siteadmin cases cover the shared middleware fix. Portal `:4004` runs in cookie mode in e2e without nginx, so its refresh_token path is covered by the unit tests.

**Commands to run**: `go test ./pkg/portal/... ./pkg/siteadmin/... ./pkg/lib/resourcescope/... ./pkg/lib/config/configsource/... ./cmd/portal/...`, `make lint`, `make -C e2e run` (portal_mcp + siteadmin), and `review-pr` before completion.

## 7. Implementation order and atomic commits

The spec fix is commit 1, then the plan, then implementation.

1. **`doc: Clarify portal MCP resource URI and token isolation surfaces`**
   - Files: `docs/specs/portal-mcp.md`, `docs/specs/api-resource.md`.
   - The Resource URI is registered as given (http allowed), with a pointer from the Resource URI Requirements. The `aud` isolation rule covers the Admin API proxy and the Site Admin API.

2. **`doc: Add Portal MCP implementation plan`**
   - Files: this file.

3. **`Fix portal and site admin accepting access tokens for other audiences`**
   - Files: `pkg/portal/session/jwks.go` (new), `middleware_session_info.go`, `deps.go`, `middleware_session_info_test.go`, `jwks_test.go`, `pkg/siteadmin/deps.go`, `pkg/portal/wire_gen.go`, `pkg/siteadmin/wire_gen.go`.
   - Includes the JWKS cache key fix. Wire regeneration is in this commit.

4. **`Expose raw authgear.yaml bytes and a secret-config sentinel error`**
   - Files: `pkg/portal/service/app.go` (`LoadRawAppConfigFile`, with `LoadRawAppConfig` refactored to use it), `pkg/lib/config/configsource/loader.go` (`ErrInvalidSecretConfig`), and the loader test.
   - No behavior change.

5. **`[Portal] MCP server tools and token verification`**
   - Files: `go.mod`, `go.sum` (the go-sdk, in the same commit as its first import so `go mod tidy` stays clean), `pkg/portal/mcp/*` and their tests.
   - Not routed yet. No wire change.

6. **`[Portal] Serve MCP endpoint and protected resource metadata`**
   - Files: `pkg/portal/transport/mcp_handler.go`, `mcp_protected_resource_metadata_handler.go`, their tests, `transport/deps.go`, `pkg/portal/routes.go`, `pkg/portal/wire.go`, `pkg/portal/deps.go`, `pkg/portal/wire_gen.go`.

7. **`Allow registering a resource URI without validation`**
   - Files: `pkg/lib/resourcescope/resource.go`, plus a test in `formats_test.go`/`commands_test.go`.

8. **`[Portal] Add internal mcp setup command`**
   - Files: `cmd/portal/cmd/cobraviper.go` (`ArgAppCustomResourceDirectory`), `cmd/portal/cmd/cmdinternal/mcp.go`, `internal.go`, `cmd/portal/internal/mcp_setup.go`, `mcp_setup_test.go`.

9. **`Run portal mcp setup in local dev`**
    - Files: `scripts/sh/setup-dev.sh`, `nginx.conf`, `CONTRIBUTING.md`, `.claude/skills/bootstrap-local-dev/SKILL.md`.

10. **`Add portal MCP e2e tests`**
    - Files: `e2e/tests/portal_mcp/*`.

11. **`chore: Update .vettedpositions`**, if goanalysis positions moved, via `make update-vettedpositions`.

No commit needs a `docs/BREAKING-CHANGES.md` entry (§3.3).
