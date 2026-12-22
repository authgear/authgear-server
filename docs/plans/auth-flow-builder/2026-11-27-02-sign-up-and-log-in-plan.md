# Sign Up and Log In Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace Login Methods (behind the `auth_flow_builder_enabled` flag) with a Sign Up and Log In page whose Save writes the standard `default` flows, built by the server, into `authgear.yaml`. In custom mode the same page shows the flows and the settings every flow uses; the separate Auth Flows page goes away (Part 2, added 2026-12-11).

**Architecture:** The Go flow generator gains two options (all-of login IDs, sign-up form) and a `GenerateStandardFlows` entry point that marks its output `standard: true`. A portal API field returns those flows for a draft config. In the portal, `useAppConfigForm` and `useAppSecretConfigForm` gain an async `transformConfig` hook run just before the write; the new page and the 2FA, Bot Protection and Social / Enterprise pages use it to rewrite the standard flows. Pure modules hold every config rule and are unit-tested.

**Tech Stack:** Go (graphql-go, Convey tests), React 18 + Radix Themes + portal v2 components, Apollo, immer, Jest.

**Spec:** `docs/plans/auth-flow-builder/2026-11-27-01-sign-up-and-log-in-design.md`. Prototype for copy and layout: https://claude.ai/artifact/NJAP61RaKmbLayLTnDpmrP (version 28; Tasks 1–12 followed version 24, Part 2 follows version 28).

## Global Constraints

- Branch `auth-flow-builder` (PR #6075, worktree `~/.herdr/worktrees/authgear-server/auth-flow-rebase`). Everything goes in that PR, as Tung asked. New commits only; never force-push an open PR.
- **No commits until fung has checked the UI in the browser.** Tasks edit and verify; Task 13 commits the whole set. No agent browser verification; typecheck, lint and tests are the gate.
- Config marker: field `standard` (boolean, `omitempty`) on every flow object in `authentication_flow`. Runtime ignores it.
- Generator options: `SignupLoginIDs` is `one_of` (default, today's output) or `all_of`; `SignupFormFields` is a list of `{pointer, required}`. Sign-up form name: `signup_profile`.
- Page copy (verbatim from the prototype): title "Sign Up and Log In"; description "How people sign up and log in to your apps."; tabs "Methods", "Account recovery", "Collect user profile"; sections "New accounts", "Sign up", "Log in", "Verification codes"; New accounts choices "Sign-up page", "Sign up on first log in", "Admins only"; heading "New users give [one of / all of] these login IDs"; ⋯ menu items "Use custom auth flows", "Switch back to standard flows", "View the written flows".
- Message ids under `SignUpAndLogInScreen.*`. Reused rule bodies keep their existing ids.
- Follow the `update-configs`, `update-portal-ui` and `generate-schemas-and-gentype` skills where they apply. Never hand-edit generated files.
- Checks: `go test ./pkg/lib/config/ ./pkg/lib/authenticationflow/declarative/ ./pkg/portal/graphql/`; in `portal/`: `npx jest <paths>`, `npm run typecheck`, `npx eslint`, `npx stylelint`, `npx prettier --check` on touched files.

## Review Focus

- A project with no written flows opens in standard mode with `one_of` and no form, and its first Save writes six flows whose sign-up and log in equal today's generated ones. Pinned in Task 2 (`one_of` output equals today's) and Task 5.
- `all_of` sign-up flows must pass `config.Parse` (target steps, form rules). Pinned in Task 2 (round-trip case).
- A `default` flow saved in the builder loses its marker, so the page turns custom; nothing else drops it. Pinned in Task 5 and Task 12.
- Other pages rewrite only written `default` flows that carry the marker; with none marked they return the config unchanged and skip the build. Pinned in Task 5 (`rewriteStandardFlows` tests).
- Removing the last login ID is allowed only with social or LDAP on. Pinned in Task 7.
- Use custom auth flows, saved, leaves no written `default` flow marked, so the project reopens in custom mode; leaving before Save changes nothing. Pinned in Task 14.
- Custom mode writes no flows except through the builder, Reset to standard and Switch back. The Login IDs and codes tab writes settings only. Pinned in Task 14 and Task 17.
- The old Auth Flows URLs still reach the same list and editor. Pinned in Task 16.
- Standard mode shows the Flows tab only when the project has a non-`default` flow or a flow group, and offers no way to add one there. Pinned in Task 15 (`hasLegacyFlows` tests).

---

### Task 1: Standard marker in config

**Files:**
- Modify: `pkg/lib/config/authentication_flow.go` (schema line ~50 shared defs; flow schemas at ~65, ~312, ~477, ~586, ~704; structs at 923, 1093, 1252, 1332, 1429)
- Modify: `pkg/lib/config/testdata/config_tests.yaml` (next to `authentication-flow-display-name`, ~1302)
- Modify: `docs/specs/authentication-flow.md` (one bullet beside `display_name`)
- Modify: `portal/src/types.ts` (`AuthenticationFlowConfig`: add `standard?: boolean`)

**Interfaces:**
- Produces: `Standard bool `json:"standard,omitempty"`` on `AuthenticationFlowSignupFlow`, `...LoginFlow`, `...SignupLoginFlow`, `...ReauthFlow`, `...AccountRecoveryFlow`; schema def `AuthenticationFlowStandard` (`{"type":"boolean"}`) referenced as `"standard"` in each flow schema.

- [ ] **Step 1: Add config test cases** `authentication-flow-standard` (a login flow with `standard: true`, `error: null`) and `authentication-flow-standard-not-boolean` (`standard: "yes"`; capture the real error string with a throwaway test, per `update-configs`).
- [ ] **Step 2: Run** `go test ./pkg/lib/config/ -run TestAppConfig`. Expected: FAIL on the new valid case (unknown property is fine today, so expect the not-boolean case to fail).
- [ ] **Step 3: Implement** the def, the five `$ref`s, the five struct fields, the spec bullet ("`standard`: written by the portal's Sign Up and Log In page; the portal's only use for it is telling standard flows from custom ones") and the TS type.
- [ ] **Step 4: Run** the same test. Expected: PASS.

### Task 2: Generator options and `GenerateStandardFlows`

**Files:**
- Create: `pkg/lib/authenticationflow/declarative/generate_config_standard.go`
- Modify: `generate_config_signup_flow.go` (thread options through; existing `GenerateSignupFlowConfig(cfg)` becomes `GenerateSignupFlowConfigWithOptions(cfg, GenerateOptions{})`)
- Modify: `generate_config_promote_flow.go` (same)
- Test: `generate_config_signup_flow_test.go`, `generate_config_test.go`, new `generate_config_standard_test.go`

**Interfaces:**
- Produces:
  ```go
  type SignupLoginIDsMode string
  const (SignupLoginIDsOneOf SignupLoginIDsMode = "one_of"; SignupLoginIDsAllOf SignupLoginIDsMode = "all_of")
  type GenerateOptions struct {
      SignupLoginIDs   SignupLoginIDsMode                     // "" means one_of
      SignupFormFields []*config.AuthenticationFlowFormField  // empty: no fill_form
  }
  func GenerateSignupFlowConfigWithOptions(cfg *config.AppConfig, opts GenerateOptions) *config.AuthenticationFlowSignupFlow
  func GeneratePromoteFlowConfigWithOptions(cfg *config.AppConfig, opts GenerateOptions) *config.AuthenticationFlowSignupFlow
  func GenerateStandardFlows(cfg *config.AppConfig, opts GenerateOptions) *config.AuthenticationFlowConfig
  ```
  `GenerateStandardFlows` returns one `default` flow per type (account recovery only when recoverable, via `GenerateAccountRecoveryFlowConfigIfRecoverable`), each with `Standard: true`.

`all_of` shape (sign-up and promote only), for listed login IDs `L = [l1, l2, …]` in `identity.login_id.keys` order:

- `signup_identify` offers `l1` (with today's nested steps), and `oauth` / `ldap` as today.
- On the `l1` option, after its `verify`, each `lk` (k ≥ 2) adds: an identify step named `signup_identify_<lk>` offering only `lk`; its `verify` (target that step) when the claim is required; and, when `lk` is email or phone and its OOB authenticator is a primary authenticator, a `create_authenticator` step named `authenticate_primary_<lk>` with the single OOB option targeting `signup_identify_<lk>`. Then today's primary step for `l1` (password once) and secondary step.
- On the `oauth` option: an identify step for phone and for username when listed (never email), with phone's verify and OOB step as above.
- `ldap`: unchanged.
- `SignupFormFields` non-empty: a top-level `fill_form` step `{form: {name: "signup_profile", fields}}` after `signup_identify`, before `prompt_create_passkey`.

- [ ] **Step 1: Write failing tests**
  - `TestGenerateSignupFlowConfig`: a case calling `GenerateSignupFlowConfigWithOptions(cfg, GenerateOptions{})` for each existing case gives identical output (loop the existing table through both functions).
  - New `TestGenerateStandardFlows` cases, YAML in / YAML out like the existing tests: (a) email+phone, `all_of`, verification required, primary `[password, oob_otp_email, oob_otp_sms]` → exact flow per the shape above; (b) same plus Google provider → the `oauth` option carries `signup_identify_phone` and no email step; (c) `SignupFormFields: [{pointer:/name, required:true}]` → `fill_form` step with form `signup_profile`; (d) every returned flow has `standard: true`.
  - `TestGenerateConfigAsCustomFlows`: add sub-cases that write `GenerateStandardFlows` output for (a), (b), (c) into `authentication_flow` and assert `config.Parse` succeeds.
- [ ] **Step 2: Run** `go test ./pkg/lib/authenticationflow/declarative/`. Expected: FAIL (undefined functions).
- [ ] **Step 3: Implement** the types and functions above; keep the existing exported functions as wrappers with zero options so runtime callers (`utils_common.go:74-174`, `app.go:378-403`) are unchanged.
- [ ] **Step 4: Run** the same command. Expected: PASS.

### Task 3: Portal API field `standardAuthenticationFlows`

**Files:**
- Modify: `pkg/portal/graphql/app.go` (beside `generatedAuthenticationFlows`, ~583)
- Regenerate: `portal/src/graphql/portal/schema.graphql`, `globalTypes.generated.ts` (via `make export-schemas`, `npm run gentype`)

**Interfaces:**
- Consumes: Task 2 `GenerateStandardFlows`, `GenerateOptions`.
- Produces (GraphQL):
  ```graphql
  enum StandardFlowSignupLoginIDs { ONE_OF ALL_OF }
  input StandardFlowFormFieldInput { pointer: String!  required: Boolean! }
  # on App:
  standardAuthenticationFlows(appConfig: AppConfig!, signupLoginIDs: StandardFlowSignupLoginIDs!, signupFormFields: [StandardFlowFormFieldInput!]!): StandardAuthenticationFlows!
  type StandardAuthenticationFlows { signupFlow: AuthenticationFlowSignupFlow!  promoteFlow: AuthenticationFlowSignupFlow!  loginFlow: AuthenticationFlowLoginFlow!  signupLoginFlow: AuthenticationFlowSignupLoginFlow!  reauthFlow: AuthenticationFlowReauthFlow!  accountRecoveryFlow: AuthenticationFlowAccountRecoveryFlow }
  ```
  The resolver JSON-marshals `appConfig`, runs `config.Parse(ctx, bytes)` (a parse error is returned as the field's error) and calls `GenerateStandardFlows`. Same authorization as other `App` fields (resolved on an `App` node the viewer can read).

- [ ] **Step 1: Write a failing test** `TestStandardAuthenticationFlowsResolver` in `pkg/portal/graphql/` calling the resolver function `resolveStandardAuthenticationFlows(ctx, args)` with a minimal valid config JSON and `ALL_OF` → `signupFlow.steps` has `signup_identify_phone`; with invalid config JSON → error.
- [ ] **Step 2: Run** `go test ./pkg/portal/graphql/ -run TestStandardAuthenticationFlowsResolver`. Expected: FAIL.
- [ ] **Step 3: Implement** the types, field and `resolveStandardAuthenticationFlows`; run `make export-schemas` and `cd portal && npm run gentype`.
- [ ] **Step 4: Run** the test, `go build ./pkg/... ./cmd/...`, and `cd portal && npm run typecheck`. Expected: PASS, clean.

### Task 4: `transformConfig` on the config form hooks

**Files:**
- Modify: `portal/src/hook/useAppConfigForm.ts` (options 64-71; `performSave` 161-176)
- Modify: `portal/src/hook/useAppSecretConfigForm.ts` (options 47-55; `_save` 163-213)

**Interfaces:**
- Produces: option `transformConfig?: (config: PortalAPIAppConfig, currentState: State) => Promise<PortalAPIAppConfig>` on both hooks. Called once per save, after `constructConfig`, before the update mutation; a rejection aborts the save and surfaces as `updateError`. `getIsDirty` is unchanged (it never calls the transform).

- [ ] **Step 1: Implement** the option in both hooks (no test harness exists for these hooks; covered by Task 5's pure tests and typecheck).
- [ ] **Step 2: Run** `npm run typecheck` and `npx eslint src/hook/useAppConfigForm.ts src/hook/useAppSecretConfigForm.ts`. Expected: clean.

### Task 5: Standard flows module

**Files:**
- Create: `portal/src/graphql/portal/standardFlows/standardFlows.ts`, `standardFlows.test.ts`
- Create: `portal/src/graphql/portal/query/standardAuthenticationFlowsQuery.graphql` (+ generated), `standardAuthenticationFlowsQuery.ts`

**Interfaces:**
- Consumes: Task 3 field; Task 1 `standard` type.
- Produces:
  ```ts
  type SignupLoginIDsMode = "one_of" | "all_of";
  interface StandardOptions { signupLoginIDs: SignupLoginIDsMode; formFields: { pointer: string; required: boolean }[] }
  interface StandardFlows { signup; promote; login; signupLogin; reauth; accountRecovery: AuthenticationFlowConfig | null }
  const DEFAULT_OPTIONS: StandardOptions; // one_of, []
  function readStandardOptions(config: PortalAPIAppConfig): StandardOptions;           // from the written default signup flow
  function isStandardMode(config: PortalAPIAppConfig): boolean;                         // no written defaults, or all carry standard: true
  function writeStandardFlows(config: PortalAPIAppConfig, flows: StandardFlows): PortalAPIAppConfig; // replaces the six defaults (removes account recovery when null), keeps other flows
  function hasStandardUpdate(config: PortalAPIAppConfig, flows: StandardFlows): boolean; // written defaults differ from flows (JSON-normalised, key order ignored)
  function useStandardFlows(appID: string): { build(config: PortalAPIAppConfig, options: StandardOptions): Promise<StandardFlows> };
  function useRewriteStandardFlows(appID: string): (config: PortalAPIAppConfig) => Promise<PortalAPIAppConfig>; // replaces each written default marked standard with a build from readStandardOptions(config); none marked: unchanged, no build
  ```
  `build` calls the query with `fetchPolicy: "no-cache"` through `usePortalClient().query`.

- [ ] **Step 1: Write failing tests** for the four pure functions: no `authentication_flow` → standard, `DEFAULT_OPTIONS`; signup default with two single-option identify steps → `all_of`; with `fill_form` `signup_profile` → its fields; a default login flow without `standard` → not standard mode; `writeStandardFlows` keeps a non-default `login_flows` entry and drops `account_recovery_flows` default when null; `hasStandardUpdate` false for the same flows with keys reordered, true when a step differs.
- [ ] **Step 2: Run** `npx jest src/graphql/portal/standardFlows`. Expected: FAIL.
- [ ] **Step 3: Implement** the module and the query file (variables `$id`, `$appConfig`, `$signupLoginIDs`, `$signupFormFields`), then `npm run gentype`.
- [ ] **Step 4: Run** jest and typecheck. Expected: PASS, clean.

### Task 6: Extract the rule bodies from Login Methods

**Files:**
- Create: `portal/src/graphql/portal/loginIDRules/EmailRules.tsx`, `PhoneRules.tsx`, `UsernameRules.tsx`, `shared.ts` (specifiers 173-195, `useLinesValue`, `useUpdateLinesValue`, `useOnChangeModifyDisabled`)
- Modify: `portal/src/graphql/portal/LoginMethodConfigurationScreen.tsx` (import them; delete the moved code: `EmailSettings` 2059-2347, `PhoneSettings` 2357-2603, `UsernameSettings` 2629-2766 and helpers)

**Interfaces:**
- Produces: `EmailRules`, `PhoneRules`, `UsernameRules` with the same props as the old components (`EmailSettingsProps` etc.), exported; `loginIDRuleSpecifiers: ResourceSpecifier[]`. The Verification-code fields stay in Login Methods (the new page moves them to Verification codes).

- [ ] **Step 1: Move** the code without behaviour change.
- [ ] **Step 2: Run** typecheck, eslint, and `npx jest src/graphql/portal`. Expected: clean, PASS.

### Task 7: Page model

**Files:**
- Create: `portal/src/screens/sign-up-and-log-in/model.ts`, `model.test.ts`

**Interfaces:**
- Consumes: Task 5 `StandardOptions`, `readStandardOptions`.
- Produces:
  ```ts
  type LoginIDType = "email" | "phone" | "username";
  type NewAccounts = "page" | "auto" | "admins";
  interface PageState {
    newAccounts: NewAccounts;
    loginIDs: { type: LoginIDType; verify: boolean }[];   // listed order
    signupLoginIDs: "one_of" | "all_of";
    passkey: boolean; password: boolean; code: { email: boolean; phone: boolean };
    socialLogIn: boolean;
    delivery: { emailMode: "code" | "login_link"; phoneMode: AuthenticatorPhoneOTPMode;
                emailResendSeconds?: number; phoneResendSeconds?: number;
                emailDailyLimit?: number; phoneDailyLimit?: number;
                codeExpirySeconds?: number; revokeAfterFailedAttempts?: number };
    recovery: { emailLink: boolean; emailCode: boolean; smsCode: boolean; linkValidSeconds?: number; codeValidSeconds?: number };
    formFields: { pointer: string; required: boolean }[];
    rules: /* the existing email/phone/username/password state shapes from LoginMethodConfigurationScreen ConfigFormState 462-500 */;
    switchBack: boolean; // set by "Switch back"; the next Save writes flows in custom mode too
  }
  function constructPageState(config: PortalAPIAppConfig): PageState;
  function constructPageConfig(config, initial: PageState, current: PageState, effective): PortalAPIAppConfig; // settings only, never flows
  function pageOptions(state: PageState): StandardOptions;
  function canRemoveLastLoginID(state: PageState, config: PortalAPIAppConfig): boolean; // social on with a provider, or an LDAP server
  function noWayToLogIn(state: PageState): LoginIDType[];
  ```
  Writes, per the design's tables: New accounts → `public_signup_disabled`, `ui.signup_login_flow_enabled`; login IDs → `identity.login_id.keys` (keep entries' permission flags) and `login_id` in identities; verify → `verification.claims.*.required` (`enabled` true); Log in rows → `primary_authenticators`/identities; social → `oauth` in identities; delivery and recovery → the keys listed in the design (expiry to the three keys; wrong tries to the four).

- [ ] **Step 1: Write failing tests**: round trip of a typical config is unchanged; each New accounts choice writes the two keys as in the design table; removing phone removes its key entry and `oob_otp_sms`; verify off writes `required: false`; expiry 300 writes `"300s"` to `verification.code_valid_period` and both `valid_periods.code` (email only in code mode); `canRemoveLastLoginID` false with social off, true with social on and a Google provider; `noWayToLogIn` lists username when password is off; values the page doesn't model (`biometric`, `anonymous` in identities) survive.
- [ ] **Step 2: Run** `npx jest src/screens/sign-up-and-log-in/model.test.ts`. Expected: FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** it. Expected: PASS.

### Task 8: Methods tab

**Files:**
- Create: `portal/src/screens/sign-up-and-log-in/MethodsTab.tsx`, `MethodsTab.module.css`, `RulesDrawer.tsx`
- Modify: `portal/src/locale-data/en.json`

**Interfaces:**
- Consumes: Task 6 rule components, Task 7 `PageState`, `canRemoveLastLoginID`, `noWayToLogIn`.
- Produces: `MethodsTab` props `{ appID: string; state: PageState; setState: (fn: (s: PageState) => PageState) => void; config: PortalAPIAppConfig; locked: boolean }`.

The password drawer renders `PasswordSettings` (`graphql/portal/PasswordSettings.tsx:244`) with a new prop `hideReset?: boolean` that skips its Reset password card (548), since reset lives on Account recovery; Login Methods and 2FA keep passing nothing.

Layout and copy follow prototype version 24: New accounts (three option cards); Sign up (inline one of / all of select, login ID rows with Verify switch, Rules, remove, Add login ID menu); Log in (Passkey, Password with Password rules, One-time code with Send to); Verification codes; Social log in (provider list read from `identity.oauth.providers`, Offer social log in switch, link to Social / Enterprise Login); 2-step verification note. `locked` greys out the sections that only shape flows (everything except New accounts and the rules drawers).

- [ ] **Step 1: Build** the tab and drawer; strings in `en.json`.
- [ ] **Step 2: Run** typecheck, eslint, stylelint, prettier on touched files. Expected: clean.

### Task 9: Account recovery tab, Collect user profile tab, preview

**Files:**
- Create: `portal/src/screens/sign-up-and-log-in/AccountRecoveryTab.tsx`, `CollectProfileTab.tsx`, `Preview.tsx` (+ CSS)
- Modify: `en.json`

**Interfaces:**
- Consumes: Task 7 `PageState`; `fillablePointers`, `knownPointers` (`authflows/edit/checks.ts:43,59`), `formFieldLabel` (`authflows/sketches.tsx:144`).
- Produces: `AccountRecoveryTab`, `CollectProfileTab` (same props shape as `MethodsTab`); `Preview` props `{ state: PageState; writtenFlows: StandardFlows | null }` with Log in / Sign up / What Save writes views.

- [ ] **Step 1: Build** the three; Account recovery rows appear only for listed login IDs; the Add field menu offers `fillablePointers(config)` minus fields already added.
- [ ] **Step 2: Run** typecheck and lints. Expected: clean.

### Task 10: The screen, modes and route

**Files:**
- Create: `portal/src/screens/sign-up-and-log-in/SignUpAndLogInScreen.tsx` (+ CSS)
- Modify: `portal/src/AppRoot.tsx:620-628`, `portal/src/ScreenNav.tsx` (Login Methods link label by flag), `en.json`

**Interfaces:**
- Consumes: Tasks 4, 5, 7, 8, 9.
- Produces: default export `SignUpAndLogInScreen`.

Behaviour:
- `useAppConfigForm` + `useResourceForm(appID, loginIDRuleSpecifiers)` combined as today's Login Methods screen does (3844-3943); `transformConfig: (cfg, s) => isStandardMode(rawConfig) || s.switchBack ? build(cfg, pageOptions(s)).then((f) => writeStandardFlows(cfg, f)) : Promise.resolve(cfg)`.
- On load, in standard mode with written flows, `build(rawConfig, readStandardOptions(rawConfig))` and show the update notice when `hasStandardUpdate`.
- Custom mode: notice with Open Auth Flows and Switch back; `locked` tabs. Switch back asks, then sets `switchBack`.
- Notice naming apps routed to other flows: any `oauth.clients[].x_authentication_flow_allowlist` or `ui.authentication_flow.groups` naming a non-`default` flow.
- Header ⋯ menu per the constraints. "Use custom auth flows" navigates to `flowListPath(appID)`.
- Route: `login-methods` renders `<AppFeatureGate feature="authFlowBuilder" fallback={<LoginMethodConfigurationScreen />}><SignUpAndLogInScreen /></AppFeatureGate>`. Nav label "Sign Up and Log In" when the flag is on.

- [ ] **Step 1: Build.**
- [ ] **Step 2: Run** typecheck, lints, `npx jest src/screens src/graphql/portal/standardFlows`. Expected: clean, PASS.

### Task 11: Other pages keep the flows in step

**Files:**
- Modify: `portal/src/graphql/portal/MFAConfigurationScreen.tsx` (719), `BotProtectionConfigurationScreen.tsx` (1125), `portal/src/hook/useOAuthProviderForm.ts` (123-134)

**Interfaces:**
- Consumes: Task 4 `transformConfig`, Task 5 `useRewriteStandardFlows`.

- [ ] **Step 1: Pass** `transformConfig: rewrite` (from `useRewriteStandardFlows(appID)`) to each form, whatever the flag. With the flag on and in custom mode add the line "Your custom auth flows may need this change too." under the save bar's area (message id `StandardFlows.custom-notice`).
- [ ] **Step 2: Run** typecheck and lints. Expected: clean.

### Task 12: Builder integration

**Files:**
- Modify: `portal/src/graphql/portal/authflows/list/rows.ts` (40-73), `AuthFlowsListScreen.tsx` (403, Reset path 189-209), `authflows/edit/save.ts` (`replaceFlow` 53-70), `AuthFlowsScreen.tsx` (`onReset` 853-866)
- Test: `authflows/list/rows.test.ts` (create if absent), `authflows/edit/save.test.ts`

**Interfaces:**
- Consumes: Task 5 `useStandardFlows`, `readStandardOptions`, `writeStandardFlows`.

- [ ] **Step 1: Write failing tests**: `rowsOf` marks a written default with `standard: true` as `generated: true` (no Edited badge); `replaceFlow` drops `standard` from the flow it writes.
- [ ] **Step 2: Run** `npx jest src/graphql/portal/authflows`. Expected: FAIL.
- [ ] **Step 3: Implement**; Reset (list and editor) builds with `readStandardOptions(rawConfig)` and writes that type's flow with `standard: true` in place of deleting it.
- [ ] **Step 4: Run** jest and typecheck. Expected: PASS, clean.

## Part 2: Custom mode on this page (added 2026-12-11)

Design: the Custom mode section of the spec. Tasks 1–12 stay as built; Part 2 replaces their custom-mode notice, greyed-out tabs and links to Auth Flows (Task 10's custom-mode bullets, Task 12's list screen). Copy is verbatim from prototype version 28: tabs "Flows", "Login IDs and codes"; sections "New accounts", "Default flows", "Other flows", "Flow groups", "Login IDs", "Verification codes", "Account settings"; statuses "Standard", "Edited"; "Reset to standard"; "← All flows".

### Task 13: Custom-mode model

**Files:**
- Modify: `portal/src/screens/sign-up-and-log-in/model.ts`, `model.test.ts`

**Interfaces:**
- Produces: `CustomPageState` (`allowedLoginIDs: LoginIDType[]`, `accountSettings: { password: boolean; passkey: boolean; oauth: boolean }`, plus the existing New accounts, verification-code and recovery-validity fields); `constructCustomPageState(config)`, `constructCustomPageConfig(config, initial, current)`; `loginIDsUsedByFlows(config): Record<LoginIDType, FlowRef[]>`.

- [ ] **Step 1: Write failing tests**: round trip leaves an untouched config byte-equal; Allowed off removes the key entry and keeps its other settings out of the write; Account settings toggles `password`, `passkey`, `oauth` in the lists the spec names and nothing else; `constructCustomPageConfig` never touches `authentication_flow`; `loginIDsUsedByFlows` walks nested `one_of` steps in every flow type and name.
- [ ] **Step 2: Run** `npx jest src/screens/sign-up-and-log-in`. Expected: FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** jest and typecheck. Expected: PASS, clean.

### Task 14: Switching modes in place

**Files:**
- Modify: `portal/src/graphql/portal/standardFlows/standardFlows.ts` (+ test), `portal/src/screens/sign-up-and-log-in/SignUpAndLogInScreen.tsx`

**Interfaces:**
- Produces: `writeCustomFlows(config, flows)` (writes the six `default` flows without `standard`); `flowStatus(written, built): "standard" | "edited"` (same comparison as `hasStandardUpdate`, ignoring `standard`).

- [ ] **Step 1: Write failing tests** for both functions, including: `writeCustomFlows` keeps non-`default` flows and groups; `flowStatus` ignores key order and the marker.
- [ ] **Step 2: Implement.** Page state gains `switchToCustom`. Use custom auth flows sets it (no navigation); the custom-mode tabs show at once; Save builds with `pageOptions` and calls `writeCustomFlows`. Reset of the form drops it. Remove the custom-mode notice, `locked` and `recoveryLocked` props, and the Open Auth Flows link.
- [ ] **Step 3: Run** jest, typecheck, lints. Expected: PASS, clean.

### Task 15: Flows tab

**Files:**
- Create: `portal/src/screens/sign-up-and-log-in/FlowsTab.tsx` (+ CSS)
- Modify: `portal/src/graphql/portal/AuthFlowsListScreen.tsx` (export `ListContent` as `FlowList`, taking the form from its caller), `MethodsTab.tsx` (export the New accounts card), `en.json`

**Interfaces:**
- Consumes: Task 14 `flowStatus`, `useStandardFlows`; the list's `rowsOf`, `RowMenu`.
- Produces: `hasLegacyFlows(config): boolean` in `model.ts` (any non-`default` flow of any type, or any `ui.authentication_flow.groups` entry), with tests.

- [ ] **Step 0: Write failing tests** for `hasLegacyFlows`, then implement it.
- [ ] **Step 1: Build** the tab. Standard mode, shown only when `hasLegacyFlows`: the note, Other flows and Flow groups, no New flow or New group, not-allowed warnings against the login IDs on Methods. Custom mode: New accounts card, then Default flows (status from `flowStatus`; "Blocked: admins only" and "Not started by the log-in page now" per New accounts), Other flows, Flow groups. One form and one Save for the whole page: the list's delete, duplicate and group edits go into the page's config form.
- [ ] **Step 2: Run** typecheck, lints, `npx jest src/graphql/portal/authflows src/screens`. Expected: clean, PASS.

### Task 16: Editor under this page, Auth Flows removed

**Files:**
- Modify: `portal/src/AppRoot.tsx` (routes ~620-705), `portal/src/graphql/portal/authflows/model.ts` (`flowPath`, `flowListPath`), `AuthFlowsScreen.tsx` (back link "← All flows"), `portal/src/ScreenNav.tsx` (remove `ScreenNav.auth-flows`), `en.json`
- Test: `authflows/model.test.ts`

- [ ] **Step 1: Write failing tests**: `flowListPath` points at the Flows tab of `login-methods`; `flowPath` at `login-methods/flows/:type/:name`.
- [ ] **Step 2: Implement.** Route `login-methods/flows/:type/:name` renders `AuthFlowsScreen` (flag-gated like today). `flows` and `flows/:type/:name` redirect to the new paths. The tab is in the URL (`?tab=flows`) so back links land on it. Delete `AuthFlowsListScreen`'s screen wrapper once nothing routes to it.
- [ ] **Step 3: Run** jest, typecheck, lints. Expected: PASS, clean.

### Task 17: Login IDs and codes tab

**Files:**
- Create: `portal/src/screens/sign-up-and-log-in/LoginIDsAndCodesTab.tsx` (+ CSS)
- Modify: `MethodsTab.tsx` (export the Verification codes card), `en.json`

**Interfaces:**
- Consumes: Task 13; `RulesDrawer`; the Verification codes card.

- [ ] **Step 1: Build** Login IDs (Allowed switch, "Used in …" from `loginIDsUsedByFlows`, Rules, a warning when a used login ID is not allowed), Verification codes plus the two recovery-validity fields, Account settings (Password with Password rules, Passkeys, Social accounts). The flow list and the builder show the same not-allowed warning (`FlowList` rows; the builder's identify step).
- [ ] **Step 2: Run** typecheck, lints, jest. Expected: clean, PASS.

### Task 18: Spec and docs touch-ups

- [ ] **Step 1:** Any docs page or portal link that names the Auth Flows page points at Sign Up and Log In (`grep -rn "auth-flows\|/flows" portal/src docs`).
- [ ] **Step 2:** Run the full Checks list. Expected: clean, PASS.

### Task 19: Hand-off, review, commit

- [ ] **Step 1:** Start the portal from this worktree and hand to fung for a browser check; iterate by editing only.
- [ ] **Step 2:** Run the `review-pr` skill on the diff; resolve every Bugs/Security/Performance/Code quality finding.
- [ ] **Step 3:** When fung says commit, commit as an atomic set, each body ending `ref DEV-3914`:
  1. `[Config] Add a standard marker to authentication flows`
  2. `Generate the standard flows with all-of login IDs and a sign-up form`
  3. `[Portal API] Return the standard flows for a draft config`
  4. `[Portal] Let config forms transform the config before saving`
  5. `[Portal] Add the standard flows module`
  6. `[Portal] Move the login ID rules out of Login Methods`
  7. `[Portal] Add the Sign Up and Log In page`
  8. `[Portal] Keep the standard flows in step from 2FA, bot protection and SSO`
  9. `[Portal] Treat marked default flows as standard in Auth Flows`
  10. `[Portal] Switch Sign Up and Log In to custom mode in place`
  11. `[Portal] Show the flows on Sign Up and Log In in custom mode`
  12. `[Portal] Move the flow editor under Sign Up and Log In`
  13. `[Portal] Add the Login IDs and codes tab`
- [ ] **Step 4:** Push to `fungc-io/auth-flow-builder` (plain push, no force) and update #6075's description; show fung the text first.
