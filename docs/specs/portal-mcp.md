# Portal MCP Server

The portal exposes an [MCP](https://modelcontextprotocol.io/specification/2025-11-25) server so that an AI agent can manage, on behalf of a portal user, the projects that user collaborates on.

## Table of Contents

- [Scope](#scope)
- [Endpoint](#endpoint)
- [Server instructions](#server-instructions)
- [Authorization](#authorization)
  - [Protected Resource Metadata](#protected-resource-metadata)
  - [MCP access tokens](#mcp-access-tokens)
  - [Scopes](#scopes)
  - [Registering the MCP resource](#registering-the-mcp-resource)
- [Tools](#tools)
  - [list_projects](#list_projects)
  - [get_project_config](#get_project_config)
  - [update_project_config](#update_project_config)
- [Errors](#errors)
- [Future work](#future-work)

## Scope

The MCP server supports exactly these operations:

| Operation | Tool |
|---|---|
| List the projects the user collaborates on | [`list_projects`](#list_projects) |
| Read a project's `authgear.yaml` | [`get_project_config`](#get_project_config) |
| Replace a project's `authgear.yaml` | [`update_project_config`](#update_project_config) |

Everything else is out of scope, including `authgear.secrets.yaml`, `authgear.features.yaml`, other project resources (templates, translations, images, hooks), the Admin API, collaborators, domains and billing.

## Endpoint

| | |
|---|---|
| URL | `<portal origin>/api/mcp` |
| Transport | [Streamable HTTP](https://modelcontextprotocol.io/specification/2025-11-25/basic/transports#streamable-http), stateless: no `Mcp-Session-Id` is issued, and no server-initiated messages are sent |
| Capabilities | `tools` only |

The URL is the MCP server's **resource URI** (RFC 8707 / RFC 9728). The endpoint is always served; clients can obtain a token for it only once it is [registered](#registering-the-mcp-resource).

## Server instructions

The `initialize` result carries [`instructions`](https://modelcontextprotocol.io/specification/2025-11-25/basic/lifecycle#initialization) telling the agent:

- How to change a project: read it with `get_project_config`, then call `update_project_config` with the checksum it read.
- To look up every setting it explains, recommends or changes in the sources below, and name the page it relied on, rather than rely on its own knowledge of Authgear, which may be out of date. When it cannot read them, to say its explanation is unverified. The server does not serve these sources itself:

  | Source | Entry point | Notes |
  |---|---|---|
  | Authgear documentation | The [Authgear Docs MCP server](https://docs.authgear.com/~gitbook/mcp) if the agent has it; otherwise [`llms.txt`](https://docs.authgear.com/llms.txt), and the Markdown of a page at its URL plus `.md` | Mostly describes the portal's screens rather than `authgear.yaml` keys. `llms-full.txt` is too large to read. |
  | Authgear specifications | [`docs/specs`](https://github.com/authgear/authgear-server/tree/main/docs/specs) on the `main` branch: the file list from the GitHub contents API, and each file from `raw.githubusercontent.com` | Describes `authgear.yaml` keys precisely, but for the latest development version: a key may not exist on this server yet. |

- That a rejected update says what to fix, and that secrets must be set in the portal first.

Not every client passes `instructions` to the model, so the look-up rule is repeated where the agent works: in the descriptions of `get_project_config` and `update_project_config`, and in the `documentation` field of the `get_project_config` result.

## Authorization

The MCP server is an OAuth 2.0 resource server, following the [MCP Authorization specification](https://modelcontextprotocol.io/specification/2025-11-25/basic/authorization). The authorization server is the Authgear project the portal already signs users in with.

### Protected Resource Metadata

Served at `<portal origin>/.well-known/oauth-protected-resource/api/mcp` ([RFC 9728](https://www.rfc-editor.org/rfc/rfc9728)):

```json
{
  "resource": "https://portal.example.com/api/mcp",
  "authorization_servers": ["https://accounts.example.com"],
  "scopes_supported": ["projects:read", "projects:write"],
  "bearer_methods_supported": ["header"]
}
```

A request without a valid access token gets `401` with:

```
WWW-Authenticate: Bearer resource_metadata="https://portal.example.com/.well-known/oauth-protected-resource/api/mcp"
```

### MCP access tokens

An MCP access token is the JWT access token (`typ: at+jwt`) the authorization server issues when the client requests the MCP resource URI as `resource` (see [Access Token Audience Binding](./access-token-audience-binding.md#with-resource-indicator)):

```json
{
  "iss": "https://accounts.example.com",
  "sub": "<user ID>",
  "aud": ["https://portal.example.com/api/mcp"],
  "client_id": "https://mcp-client.example.com/client-metadata.json",
  "scope": "projects:read projects:write",
  "exp": 1700003600
}
```

The MCP server accepts a request only when all of these hold, otherwise it gets `401` as above:

1. The token is a JWT access token signed by the authorization server's keys.
2. `iss` is the authorization server.
3. `aud` contains the MCP resource URI, `<portal origin>/api/mcp` for the origin the request was served on.
4. The token has not expired.

The user is `sub`. Per-project access is then checked per tool: the user must be a collaborator (owner or editor) of the project, the same rule the portal applies.

Other portal endpoints reject an MCP access token:

| Endpoint | Accepts a bearer access token when |
|---|---|
| Portal GraphQL API and the portal's Admin API proxy (`/api/apps/<app ID>/...`), portal authenticating with access tokens | It is a JWT access token whose `aud` contains the authorization server's endpoint, the default audience of a first-party client's JWT access token. The portal's client must therefore issue JWT access tokens. |
| The same, portal authenticating through the [session resolver](./api-resolver.md) | The session resolver accepts it: any first-party client's token, opaque or JWT, and never a third-party client's. See [Access Token Behavior by Client Kind](./client.md#access-token-behavior-by-client-kind). |
| Site Admin API | As in the first row, against its own authorization server |

Either way, a third-party client's token is rejected, whether it is bound to the MCP resource or any other Resource, or is the opaque token a third-party client receives without `resource`.

### Scopes

| Scope | Grants | Description |
|---|---|---|
| `projects:read` | `list_projects`, `get_project_config` | View your Authgear projects and their configuration |
| `projects:write` | `update_project_config` | Change the configuration of your Authgear projects |

The description is what the consent screen shows for the scope.

`projects:write` does not imply `projects:read`; an agent that edits config needs both, since it must read the checksum first. Calling a tool without its scope fails with `403` and:

```
WWW-Authenticate: Bearer error="insufficient_scope", scope="<required scope>", resource_metadata="..."
```

### Registering the MCP resource

The MCP resource URI is an ordinary [API Resource](./api-resource.md) of the portal's Authgear project; the Authgear server has no knowledge of the MCP server. Until it is registered, the authorization server rejects a request for it with `invalid_target`.

It is registered by a portal command, which is safe to re-run:

```sh
authgear-portal internal mcp setup --app-id <portal's project ID> --portal-origin <portal origin>
```

The command makes the project match this state, creating or updating as needed:

| | |
|---|---|
| Resource URI | `<portal origin>/api/mcp`, as given; `http://` is allowed, since the [Resource URI Requirements](./api-resource.md#resource-uri-requirements) do not apply to this Resource |
| Scopes | `projects:read`, `projects:write`, each with its [description](#scopes) |
| Access policy | Every client category is allowed, on the Resource and on both Scopes |
| `authgear.yaml` | [CIMD](./cimd.md) enabled |

[DCR](./dcr.md) open registration is not enabled by the command; an operator may enable it as a fallback for clients without CIMD support. The local development setup script runs the command.

The user sees a consent screen naming the client and describing the scopes before any token is issued.

## Tools

A project is identified by its project ID, the same ID shown in the portal URL (`/project/<project_id>`).

### list_projects

Lists the projects the user collaborates on, sorted by project ID ascending.

| | |
|---|---|
| Scope | `projects:read` |
| Annotations | `readOnlyHint: true` |
| Input | none |

Output (`structuredContent`):

```json
{
  "projects": [
    { "project_id": "myapp", "public_origin": "https://myapp.authgear.cloud" }
  ]
}
```

### get_project_config

Returns the project's `authgear.yaml` as stored, not the effective config with defaults filled in.

| | |
|---|---|
| Scope | `projects:read` |
| Annotations | `readOnlyHint: true` |

Input:

| Field | Type | Required |
|---|---|---|
| `project_id` | string | yes |

Output:

```json
{
  "config": "id: myapp\nhttp:\n  public_origin: https://myapp.authgear.cloud\n...",
  "checksum": "8d3c...",
  "documentation": "Before you explain, recommend or change a setting, look it up in ..."
}
```

- `config` — the file as YAML text.
- `checksum` — an opaque string identifying this version of the file; pass it to `update_project_config`.
- `documentation` — the look-up rule of the [server instructions](#server-instructions), with the sources' URLs.

### update_project_config

Replaces the project's `authgear.yaml` with the given content.

| | |
|---|---|
| Scope | `projects:write` |
| Annotations | `readOnlyHint: false`, `destructiveHint: true`, `idempotentHint: true` |

Input:

| Field | Type | Required | Description |
|---|---|---|---|
| `project_id` | string | yes | |
| `config` | string | yes | The complete new `authgear.yaml`, as YAML text |
| `checksum` | string | yes | The `checksum` from the `get_project_config` result this edit is based on |

The update succeeds only when:

- `checksum` matches the current file, so an edit based on a stale read never overwrites a concurrent change.
- The new config is valid, and permitted by the project's plan (`authgear.features.yaml`) — the same validation the portal applies.
- The new config is satisfiable with the project's current `authgear.secrets.yaml`. A change that needs a new secret (for example, adding an OAuth provider that needs a client secret) is rejected, since secrets cannot be set through MCP.
- `id` is unchanged.

On success it has the same effects as saving `authgear.yaml` in the portal, including the `project.app.updated` audit log entry, and returns the new state:

```json
{ "checksum": "a91f..." }
```

The audit log entry names the user in `audit_context.actor_user_id`, and the client that acted for them. Every audit log entry the portal writes names its client the same way: an entry from the portal's own API names the portal's client.

| Key in `audit_context` | Value |
|---|---|
| `actor_client_id` | Through MCP: the access token's `client_id`. Through the portal: the portal's client ID in its Authgear project. |
| `actor_client_name` | The client's name when the entry was written. Omitted when the client has none or no longer exists. The name is chosen by whoever registered the client, so `actor_client_id` is what identifies it. |

## Errors

Tool failures are returned as a tool result with `isError: true` (not a JSON-RPC error), so the agent can read and act on them. The text content states what went wrong and what to do next.

| Situation | Message tells the agent to |
|---|---|
| Project not found, or user is not a collaborator | Call `list_projects`; the two cases are indistinguishable |
| `checksum` does not match | Call `get_project_config` again and reapply the edit |
| Config is not valid YAML | Fix the syntax; includes the parser's location |
| Config fails validation | Fix each listed violation; each one names the JSON pointer and the reason |
| Config needs a secret that is not set | Set the secret in the portal first |
| `id` changed | Keep `id` as it was |

Authentication and scope failures are HTTP errors, as described under [Authorization](#authorization).

## Future work

- Partial updates (JSON Patch or merge patch) instead of whole-file replacement.
- Reading and updating other project resources, and `authgear.secrets.yaml`.
