# Account linking in the login flow

Spec: [Account Linking in Login Flow](../../specs/account-linking.md#account-linking-in-login-flow), [The login page](../../specs/ui.md#the-login-page). Linear: DEV-3800.

## Problem

With `authentication.public_signup_disabled: true`, the AuthUI login page starts a `signup_login` flow for an IdP button. An unknown IdP identity switches it to the `signup` flow, which rejects the flow with `AuthenticationFlowNoPublicSignup` before account linking runs. A user whose email matches an existing user cannot sign in with the IdP, and AuthUI shows "An unknown error occurred".

## Decisions

| Topic | Decision |
|---|---|
| Where linking runs | Any login flow, not only when public signup is disabled |
| Identity types | OAuth only. Login ID and LDAP are not linked in a login flow |
| Config | Top-level `account_linking.oauth`, overridable by `account_linking` on a login flow `identify` branch with `identification: oauth` (`oauth` only; `action` and `login_flow`) |
| Signup flows | Unchanged. With public signup disabled they are still rejected immediately |
| AuthUI, public signup disabled | IdP buttons and LDAP use the `login` flow |
| AuthUI copy, public signup disabled | "cannot be found", without "Do you want to create an account?" |

## Config plan

File: `pkg/lib/config/authentication_flow.go`

New schema, referenced only by the login flow:

```
var _ = Schema.Add("AuthenticationFlowLoginFlowAccountLinking", `
{
	"type": "object",
	"additionalProperties": false,
	"properties": {
		"oauth": {
			"type": "array",
			"items": { "$ref": "#/$defs/AuthenticationFlowAccountLinkingOAuthItem" }
		}
	}
}
`)
```

`AuthenticationFlowLoginFlowIdentify`:

- Add `"account_linking": { "$ref": "#/$defs/AuthenticationFlowLoginFlowAccountLinking" }` to `properties`.
- Add an `allOf` entry: if `identification` is not `oauth`, then `account_linking` is not allowed (`"not": { "required": ["account_linking"] }`).

`AuthenticationFlowLoginFlowOneOf`:

- New field ``AccountLinking *AuthenticationFlowAccountLinking `json:"account_linking,omitempty" nullable:"true"` ``. The runtime type is shared with signup; its `LoginID` is always empty for a login flow because the schema rejects it. It must be `nullable`: otherwise `SetFieldDefaults` allocates it on every branch, and a config exported with its defaults fails the oauth-only rule when parsed again.
- New method `GetAccountLinkingConfig() *AuthenticationFlowAccountLinking`, and `_ AuthenticationFlowObjectAccountLinkingConfigProvider = &AuthenticationFlowLoginFlowOneOf{}` in the `var` block.

No change to `AuthenticationFlowAccountLinking` (signup) or to top-level `account_linking`. No migration: the field is new and optional.

The runtime needs nothing else to read the override. `linkByIncomingOAuthSpec` already resolves the flow object at the identification JSON pointer and reads `GetAccountLinkingConfig()` from any `AuthenticationFlowObjectAccountLinkingConfigProvider`, and `newAccountLinkingConflictWithIncomingOAuth` already applies `action` and `login_flow` by `name`.

## Runtime plan

### 1. Detect a linkable conflict when the login flow cannot find an OAuth identity

File: `pkg/lib/authenticationflow/declarative/node_oauth.go`

`(*NodeOAuth).reactTo`, the login branch (`n.NewUserID == ""`), becomes:

```
exactMatch, err := findExactOneIdentityInfo(ctx, deps, spec)
loginFlow, isLoginFlow := flows.Root.Intent.(*IntentLoginFlow)
if apierrors.IsKind(err, api.UserNotFound) && isLoginFlow && loginFlow.AccountLinkingIdentitySpec == nil {
    conflicts, linkErr := linkByIncomingOAuthSpec(ctx, deps, flows, "", NewCreateOAuthIdentityRequest(spec).OAuth, n.JSONPointer, n)
    if linkErr != nil { return nil, linkErr }
    if isLoginAndLinkConflicts(conflicts) {
        return authflow.NewSubFlow(&IntentAccountLinking{JSONPointer: n.JSONPointer, Conflicts: conflicts, IncomingIdentitySpec: spec}), nil
    }
}
if err != nil { return nil, err }
return NewNodeDoUseIdentityWithUpdate(ctx, deps, flows, exactMatch, spec)
```

- The check is on the root intent, which keeps out the reauth flow and the login flow nested in signup account linking. A root with `AccountLinkingIdentitySpec` is already linking, so it does not link again; otherwise a login flow that cannot log in with the selected identity would offer account linking forever. `authflow.FindCurrentFlowReference` cannot be used: it returns the innermost public flow, which is that nested login flow.
- When there is no linkable conflict, the original `UserNotFound` error is returned unchanged, so its existing-identity details stay.

New helper in `pkg/lib/authenticationflow/declarative/utils_account_linking.go`:

```
func isLoginAndLinkConflicts(conflicts []*AccountLinkingConflict) bool
```

It returns true when `conflicts` is not empty and every conflict has `Action == config.AccountLinkingActionLoginAndLink`.

### 2. Rewrite the login flow into a login of the selected user

File: `pkg/lib/authenticationflow/declarative/intent_account_linking.go`

`(*IntentAccountLinking).ReactTo`, after `NodeUseAccountLinkingIdentification` is added (`len(flows.Nearest.Nodes) >= 1`), checks the root before calling `getUserID`:

```
if loginFlow, ok := flows.Root.Intent.(*IntentLoginFlow); ok {
    return i.rewriteLoginFlowIntoConflictedUser(flows, loginFlow, milestone)
}
```

New method:

```
func (i *IntentAccountLinking) rewriteLoginFlowIntoConflictedUser(
    flows authflow.Flows,
    loginFlow *IntentLoginFlow,
    milestone MilestoneUseAccountLinkingIdentification,
) (authflow.ReactToResult, error)
```

It returns `&authflow.ErrorRewriteFlow{Intent: newRoot, Nodes: flows.Root.Nodes[:1], SyntheticInput: i.createSyntheticInputOAuthConflict(milestone, i.IncomingIdentitySpec, conflictedIdentity)}` where:

- `newRoot` is `&IntentLoginFlow{FlowReference: flowReference, TargetUserID: conflictedIdentity.UserID, AccountLinkingIdentitySpec: i.IncomingIdentitySpec}`.
- `flowReference` is `authflow.FlowReference{Type: authflow.FlowTypeLogin, Name: conflict.LoginFlow}` when the selected conflict's `LoginFlow` (from `milestone.MilestoneUseAccountLinkingIdentification()`) is set, else `loginFlow.FlowReference`. `JSONPointer` is left empty, because the login starts at the root of that flow.
- `flows.Root.Nodes[:1]` keeps `NodePreInitialize`, so `authentication.pre_initialize` is not dispatched twice.
- The synthetic input selects the conflicted identity in the login flow's `identify` step, as signup account linking does for its nested login flow.

### 3. Add the incoming identity before the session

File: `pkg/lib/authenticationflow/declarative/intent_login_flow.go`

New field:

```
AccountLinkingIdentitySpec *identity.Spec `json:"account_linking_identity_spec,omitempty"`
```

`(*IntentLoginFlow).ReactTo` adds, after `IntentLoginFlowSteps`:

1. When `AccountLinkingIdentitySpec` is set and no `MilestoneDoCreateIdentity` is in the flow yet, `NodeDoCreateIdentity` for the logged-in user. `NodeDoCreateIdentity` then adds `NodePostIdentified` itself, so the step is found by the milestone rather than by counting nodes.
2. Otherwise, `NodeDoCreateSession`, as before.

For step 1, new methods:

```
func (i *IntentLoginFlow) isAccountLinkingIdentityCreated(flows authflow.Flows) bool
func (i *IntentLoginFlow) newNodeDoCreateLinkedIdentity(ctx context.Context, deps *authflow.Dependencies, flows authflow.Flows) (authflow.ReactToResult, error)
```

`newNodeDoCreateLinkedIdentity` calls `i.userID(flows)` (fails with `ErrDifferentUserID` when the user did not log in as `TargetUserID`), then `newIdentityInfo(ctx, deps, userID, i.AccountLinkingIdentitySpec)` and `NewNodeDoCreateIdentityReactToResult(ctx, deps, flows, NodeDoCreateIdentityOptions{Identity: info, IdentitySpec: i.AccountLinkingIdentitySpec})`.

`CanReactTo` keeps detecting the end with `MilestoneDoCreateSession`. `GetEffects` runs once for the rewritten flow.

### 4. AuthUI uses the login flow when public signup is disabled

- `pkg/auth/handler/webapp/authflowv2/login.go`, `makeOauthPostAction`: pass `authflow.FlowTypeLogin` to `ReplaceScreen` when `h.AuthenticationConfig.PublicSignupDisabled`, `authflow.FlowTypeSignupLogin` otherwise.
- `pkg/auth/handler/webapp/authflowv2/ldap_login.go`: the same choice for its `ReplaceScreen`. `AuthflowV2LDAPLoginHandler` gets `AuthenticationConfig *config.AuthenticationConfig`; regenerate wire with `make generate`.

### 5. "Cannot be found" without a signup offer

- `pkg/auth/handler/webapp/authflowv2/viewmodels/oauth_error.go`, `NewOAuthErrorViewModel`: also return the error for `UserNotFound` whose `IdentityTypeIncoming` is `oauth`, so the login page shows it as the alert instead of under the login ID field. It is reachable only through the login flow, because AuthUI uses the login flow for IdP buttons only when public signup is disabled.
- `resources/authgear/templates/en/web/authflowv2/__error.html`, `__error_account`: when there is no conflict and `$.PublicSignupDisabled`, include the new key `v2.error.account-not-found-public-signup-disabled` instead of `v2.error.account-not-found`.
- `resources/authgear/templates/en/translation.json`: add `v2.error.account-not-found-public-signup-disabled`, the `v2.error.account-not-found` text without the last sentence. Generate the other locales with `cd scripts/python && make generate-translations`, then `make sort-translations`.

## Compatibility

- A login flow that previously failed with `UserNotFound` for an unknown OAuth identity now returns an `identify` action with `account_linking_identification_data` when every matched identity has `login_and_link`. A custom UI that treats that `UserNotFound` as "start the signup flow" sees a new action instead. Record this in `docs/BREAKING-CHANGES.md` under `## [Unreleased]`, in the same commit as section 1.
- Projects without `login_and_link` in `account_linking.oauth` see no change in the login flow.
- No stored data changes. `AccountLinkingIdentitySpec` is omitted when empty, so flow states created before the upgrade load unchanged.

## Tests

e2e, new file `e2e/tests/account_linking/login_flow_incoming_oauth.test.yaml`, each case with `public_signup_disabled: true` and a login flow with `oauth` and `email` + `primary_password`:

| Case | Expected |
|---|---|
| `login_and_link`, email matches a user | `account_linking_identification_data`, select index 0, password, `finished`; one user, owning the Google identity; one `user.authenticated` audit entry; a second Google login finishes directly |
| `action: error`, email matches | `UserNotFound` with `IdentityTypeExisting` |
| No match | `UserNotFound`; no user created |
| `login_and_link`, but the conflicted identity is not in the login flow's `identify` step | the rewritten login stays at its `identify` step; picking the OAuth identity again gives `UserNotFound` instead of account linking again; no identity added |

| Login flow override `action: login_and_link` on the `oauth` branch, top-level `action: error` | links, as in the first case |
| Override `login_flow: f2`, where `f2` authenticates with a different method than the current flow | the user logs in with `f2`, then the identity is linked |
| Signup account linking whose login flow cannot log in with the selected identity; the user then picks the unknown OAuth identity in that nested login | `UserNotFound`; the nested login does not link |

The existing signup account linking tests and `receipe_1` must keep passing unchanged.

Config, `pkg/lib/config/authentication_flow_test.go`: a config with an `oauth` branch with `account_linking` and a `username` branch stays valid after it is exported with its defaults and parsed again.

Config, `pkg/lib/config/testdata/login_flow_tests.yaml` and `config_tests.yaml` (per the `update-configs` skill):

| Case | Expected |
|---|---|
| `account_linking.oauth` with `name`, `action`, `login_flow` on an `identification: oauth` branch | valid |
| `account_linking.login_id` on a login flow branch | error at `account_linking` (additional property `login_id`) |
| `account_linking` on an `identification: email` branch | error at that branch |

Go, `pkg/auth/handler/webapp/authflowv2`:

- `NewOAuthErrorViewModel` returns the error for `UserNotFound` with `IdentityTypeIncoming: oauth`.
- `login.html` with that error and `PublicSignupDisabled: true` contains the new message and not "Do you want to create an account?".

Manual, AuthUI with public signup disabled: Google with a matching email links after the password; Google with no match shows the alert; the LDAP page still logs in a known LDAP user.

## Commit plan

1. `doc: Specify account linking in the login flow` — `docs/specs/account-linking.md`, `docs/specs/ui.md`.
2. `doc: Plan account linking in the login flow` — this file.
3. `Allow account_linking in the login flow identify step` — the config plan and its `login_flow_tests.yaml` cases.
4. `Link an unknown OAuth identity in the login flow` — sections 1–3, the e2e test, `docs/BREAKING-CHANGES.md`.
5. `Use the login flow for IdPs in AuthUI when public signup is disabled` — section 4.
6. `Do not offer signup when an account cannot be found and public signup is disabled` — section 5 with its Go tests.
