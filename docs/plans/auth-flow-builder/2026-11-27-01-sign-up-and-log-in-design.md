# Sign Up and Log In

Replaces the Login Methods page (DEV-3914). Supersedes the inventory-and-rules-pages design of 2026-11-16, which was built, reviewed and reverted on 2026-11-27.

Prototype: https://claude.ai/artifact/NJAP61RaKmbLayLTnDpmrP (version 28). Custom mode was redesigned on 2026-12-11: the Auth Flows page merges into this one (see Custom mode).

## Intent

Most projects run the standard flows. Setting them up should be one page that reads like the sign-up and log-in experience the end user gets, not a list of config switches. Projects that need something the page can't set up switch the same page to custom mode, where it shows the flows themselves and edits them with the flow builder (PR #6075). There is no separate Auth Flows page.

The page edits the standard flows directly: Save writes the `default` flows into `authentication_flow` in `authgear.yaml`. The server no longer derives a project's flows from its enabled login IDs once the page has saved.

This also lets the standard flows do two things the portal could not offer before:

- collect several login IDs at sign-up (email **and** phone), each verified or not;
- ask profile fields at sign-up (form filling).

## Goals

- One page, **Sign Up and Log In**, for everything that shapes sign-up, log in and account recovery in the standard flows.
- Every control maps to existing config or to the written flows. The only new config is the standard marker on written flows.
- What the admin sets is what Save writes, and the page can show it ("View the written flows").
- Pages outside this one that shape the flows (2FA, Bot Protection, Social / Enterprise Login) keep the written flows in step.
- One page in both modes. In custom mode it shows only what still has an effect: the flows, and the settings every flow uses.

## Non-goals

- Changing the 2FA page. It stays its own page.
- Per-provider control of social log-in (the flow schema has none; see Social log in).
- Per-channel code expiry. One shared field, as today.
- Changing runtime behaviour for projects that never save the page.

## Anti-goals

- A page that looks like Logto's. Sign-up and log-in settings are organised around Authgear's own model (one set of login IDs; password and passkey shared by all).
- Settings that silently stop reaching the flows (the drift DEV-3914 set out to fix).
- Two copies of the flow-building logic.

## Decisions made with fung

- Page name **Sign Up and Log In**, replacing Login Methods in the nav. Tabs: **Methods**, **Account recovery**, **Collect user profile**.
- Sign up and Log in are separate sections. Login IDs are added and removed (Logto-style), not toggled; at least one stays.
- Each login ID has its own **Verify** switch on its row (email, phone; username has none).
- "New users give **one of / all of** these login IDs" is an inline choice in the Sign up heading.
- No "ask for a password" option: if Password is a log-in method, sign-up asks for one.
- Log in lists **Passkey**, **Password**, **One-time code** as rows with switches. Passkey needs no login ID. Password rules sit in the Password row.
- Forgot password moves to the **Account recovery** tab.
- **Verification codes** section, under Log in: how codes are sent (email code or login link; phone channel), resend wait and daily limit per channel, one shared expiry and wrong-tries limit.
- **New accounts** at the top of Methods: Sign-up page / Sign up on first log in / Admins only (mutually exclusive).
- Custom flows: an item in a **⋯** menu next to Save.
- The standard flows are built by the server and written by the portal (Approaches, B).

Added 2026-12-11:

- Auth Flows and this page are combined. No separate Auth Flows page or nav item.
- The page adapts to the mode (option A of three). Custom mode drops the simple options instead of greying them out. Tabs: **Flows** and **Login IDs and codes**.
- **Use custom auth flows** switches the page to custom mode in place. **Switch back to standard flows** stays in the ⋯ menu.
- **New accounts** stays on the page in custom mode, at the top of the Flows tab: it is not part of any flow.
- A project is in standard mode or custom mode, never a mix. Standard mode shows a Flows tab only for backward compatibility, when the project already has other flows or flow groups (see Apps routed to other flows).

## Approaches

| | How | Trade-off |
|---|---|---|
| A | A TypeScript copy of the flow generator in the portal | No server change, but two generators to keep in step; server fixes don't reach the copy |
| **B (picked)** | The portal sends the page's settings to a portal API query; the server runs its Go generator, extended with two options, and returns the flows; the portal writes them | One generator; a small server change |
| C | The server keeps generating at runtime from new config fields | Set aside by fung: the flows should be written, not derived |

## The page

### Header

Title **Sign Up and Log In**; description "How people sign up and log in to your apps."; **Save**; **⋯** menu:

- **Use custom auth flows** (standard mode): switches the page to custom mode in place, on the Flows tab.
- **Switch back to standard flows** (custom mode).
- **View the written flows** (standard mode): the flows Save writes, read-only YAML.

The tabs depend on the mode: **Methods**, **Account recovery**, **Collect user profile** in standard mode, plus **Flows** when the project already has other flows or flow groups; **Flows**, **Login IDs and codes** in custom mode.

### Methods tab

Top to bottom:

**New accounts** (shown on the Flows tab in custom mode; it is not part of any flow):

| Choice | `public_signup_disabled` | `ui.signup_login_flow_enabled` |
|---|---|---|
| Sign-up page | false | false |
| Sign up on first log in | false | true |
| Admins only | true | false |

**Sign up**

- Heading "New users give [one of ▾] these login IDs" when two or more are listed, else "New users give this login ID". The line under it names them and, when Password is on, adds "They also set a password".
- One row per login ID in use: name, one-line description, **Verify** switch (email, phone), **Rules**, remove. **Add login ID** lists the others.
- The last login ID can be removed only while Offer social log in is on with a provider configured, or an LDAP server is configured. With no login ID, the section reads "New users sign up with social log in" and Log in hides Password and One-time code. Existing social-only projects open as they are. *(My call.)*

| Control | Writes |
|---|---|
| Login IDs listed | `identity.login_id.keys` (entries for the listed IDs, in order); `login_id` in `authentication.identities` |
| Verify | `verification.claims.email.required` / `.phone_number.required` (`enabled` stays true) |
| one of / all of | generator option, see Standard flows |

**Log in**

| Row | Switch writes | Inside the row |
|---|---|---|
| Passkey | `passkey` in `authentication.identities` and `primary_authenticators` | — |
| Password | `password` in `primary_authenticators` | Password rules (drawer) |
| One-time code | `oob_otp_email` / `oob_otp_sms` in `primary_authenticators` | Send to: Email / Phone, when both are listed |

The One-time code row is hidden when no listed login ID can receive a code. A warning names login IDs left with no way to log in (no password and no code for them).

**Verification codes** (hidden when neither email nor phone is listed). Used for sign-up verification and one-time-code log in.

| Control | Writes |
|---|---|
| Email: 6-digit code / Login link | `authenticator.oob_otp.email.email_otp_mode` |
| Phone: WhatsApp then SMS / SMS / WhatsApp | `authenticator.oob_otp.sms.phone_otp_mode` |
| Email resend after | `authentication.rate_limits.oob_otp.email.trigger_cooldown`, `verification.rate_limits.email.trigger_cooldown` |
| Emails per user per day | `verification.rate_limits.email.trigger_per_user` |
| Phone resend after | the `sms` counterparts of the two cooldown keys |
| Messages per number per day | `messaging.rate_limits.sms_per_target` |
| Codes expire after | `verification.code_valid_period`, `authenticator.oob_otp.email.valid_periods.code`, `authenticator.oob_otp.sms.valid_periods.code` (one value; email code only when email sends codes, as today) |
| Lock a code after N wrong tries | `max_failed_attempts_revoke_otp` under `authentication.rate_limits.oob_otp.{email,sms}` and `verification.rate_limits.{email,sms}` |

The hint says both apply to every code, at sign-up and log in, by email and phone. In login-link mode it adds that email login links keep their own expiry (`valid_periods.link`, not on this page).

**Social log in.** Lists the providers configured on Social / Enterprise Login, with a link there. One switch, **Offer social log in**, writes `oauth` in `authentication.identities`, as today's page does. The generator already offers the `oauth` option only when that identity is on and a provider exists, so no generator option is needed for it. The prototype's per-provider switches are dropped: a flow cannot offer only some providers. *(My call.)*

**2-step verification.** A note with the current 2FA mode and a link to the 2FA page.

**Rules drawers** (one per login ID, one for passwords). Same settings and keys as the current page:

- Email: format (`identity.login_id.types.email`), domain block and allow lists (resource files), In Settings, users can (`create_disabled`, `update_disabled`, `delete_disabled` on the key entry).
- Phone: countries and preselect (`ui.phone_input`), validation, In Settings.
- Username: format (`identity.login_id.types.username`), blocked words (resource file), In Settings.
- Password: `authenticator.password` policy and expiry.

These apply in every flow, custom or standard.

### Account recovery tab

"Users who forget their password reset it with" any of: Email link, Email code, SMS code. Each row appears only when its login ID is listed. A switched-on row shows how long its link or code stays valid.

| Control | Writes |
|---|---|
| Reset methods | `ui.forgot_password.email`, `ui.forgot_password.phone` |
| Link / code valid for | `forgot_password.valid_periods.link` / `.code` |

With Password off the tab says there is nothing to recover. With every method off it warns that users who forget their password can't get back in.

### Collect user profile tab

A table of fields asked on one page after the login IDs: field, type, attribute pointer, Required, remove. **Add field** lists the project's standard and custom attributes that end users can edit, with the same unavailable reasons as the builder's field picker. Labels and translations are edited in Custom Text. The list is a generator option.

### Preview

Beside the Methods tab: the Auth UI log-in screen and the sign-up steps, following the page's settings live.

### Custom mode

The simple options are gone, not greyed out. What a custom flow decides (which login IDs a user gives, how they authenticate, what they are asked at sign-up, how they recover an account) is edited in the flow. The page keeps only the settings that apply whatever the flows say. There is no preview beside the tabs; the flow editor has its own.

**Flows tab**, top to bottom:

- **New accounts.** The same three choices and keys as in standard mode, worded around the flows: Sign-up page (the log-in page runs Log in; the sign-up page runs Sign up), Sign up on first log in (the log-in page runs Sign up or log in), Admins only (every sign-up flow is blocked, custom ones too). `public_signup_disabled` is checked before any sign-up flow runs, and `ui.signup_login_flow_enabled` picks which flow the log-in page starts, so neither belongs inside a flow.
- **Default flows.** The six `default` flows: Sign up, Log in, Sign up or log in, Account recovery, Reauthenticate, Upgrade anonymous user, each with what it is used for and a status: **Standard** (same as the server build for the page's options) or **Edited**. A flow that New accounts blocks or that the log-in page doesn't start says so.
- **Other flows.** Flows not named `default`, with their type and the flow groups that use them. **New flow**.
- **Flow groups.** `ui.authentication_flow.groups`: name, flows, apps. **New group**.

Clicking a flow opens the flow builder (#6075) as a sub-page of this page, with a link back to All flows. The builder works as in #6075: steps, step settings, YAML. **Reset to standard** on a default flow writes its server build.

**Login IDs and codes tab:**

| Section | Control | Writes |
|---|---|---|
| Login IDs | Allowed switch per login ID, with the flows that use it | `identity.login_id.keys`; `login_id` in `authentication.identities` |
| | Rules | the drawers above |
| Verification codes | the controls above | the keys above |
| | Recovery link / code valid for | `forgot_password.valid_periods.link` / `.code` *(my call: the Account recovery tab is gone)* |
| Account settings | Password: users can set and change one; Password rules inside | `password` in `primary_authenticators` |
| | Passkeys: users can add and remove them; also offers saved passkeys on the log-in page | `passkey` in `authentication.identities` and `primary_authenticators` |
| | Social accounts: users can connect and disconnect them | `oauth` in `authentication.identities` |

A flow can't use a login ID that isn't allowed: the server rejects it with "login ID key is not allowed". A login ID that a flow uses but isn't allowed is flagged on this tab, in the flow list and in the builder.

The Account settings switches don't change the flows. Account settings lists, and lets users add, only the identity and authenticator types enabled here; userinfo and the Admin API read the same lists. Email, phone and username changes in Settings stay in each login ID's Rules. 2FA stays on its page.

**Switching.** **Use custom auth flows** shows the custom-mode tabs at once; Save writes the server-built `default` flows without the marker, so the project stays custom. Before that Save, leaving the page drops the switch. **Switch back** asks first, then Save writes the server-built flows with the marker over the custom ones. Other flows and flow groups are kept.

## Standard flows

### What Save writes

Save writes, in one config update, the settings above **and** the `default` flow of every type: `signup_flows`, `promote_flows`, `login_flows`, `signup_login_flows`, `reauth_flows`, `account_recovery_flows` (account recovery only when the project has a way to recover an account). Each is the server-built flow for the saved settings.

### The server query

A portal API field that returns the standard flows for a given config and two options, without saving anything:

- **input:** the app config as Save would write it (draft), and
  - `signupLoginIDs`: `ONE_OF` (today's behaviour) or `ALL_OF`;
  - `signupFormFields`: list of `{ pointer, required }`, empty for none.
- **output:** the six flows, shaped like the existing `generatedAuthenticationFlows`.

The Go generator gains these options. With `ONE_OF` and an empty form, its output is exactly today's generated flows. `ALL_OF` changes the sign-up and promote flows only:

- The first identify step offers the first login ID and, as alternatives, `oauth` and `ldap` when on. Each later login ID gets its own identify step, in list order, on the login-ID branch.
- The `oauth` branch asks only for what a social provider can't give: an identify step for phone and for username when they are listed, with phone's verify step when required. It doesn't ask for email. *(fung's decision.)* A provider that returns no email (for example WeChat) leaves those users without one; accepted.
- The `ldap` branch asks for no login IDs. *(My call: the directory is the source of the user's identity.)*
- Each login-ID identify step carries its verify step when its claim is required.
- Password, when on, is created once, after the last login-ID step.
- When one-time codes are on for a channel, an OTP authenticator is created for each listed email or phone, `target_step` pointing at its identify step, so every login ID can log in by code.
- 2FA setup runs once, after the primary authenticators, as today.

*(My calls, except the social branch.)*

Form fields add one `fill_form` step after identification and authenticator setup, on every branch, social and LDAP included, in sign-up and promote. *(My call: the fields describe the person, whichever way they signed up.)* Bot protection, 2FA, LDAP, passkey prompts and account linking come from the draft config as today.

The existing `generatedAuthenticationFlows` field stays as is.

### Standard or custom

Each flow Save writes carries a **standard marker**: a new optional field on a flow in `authentication_flow`, meaning "written by Sign Up and Log In". The runtime ignores it. *(fung's decision: a marker, not a comparison.)*

- The page is in **standard mode** when the project has no written `default` flows, or when every written `default` flow carries the marker. Otherwise it is in **custom mode**.
- Saving a flow in Auth Flows removes its marker. Nothing else removes it.
- When the page opens in standard mode and a written flow differs from what the server builds now for the same settings (a later Authgear release changed the generator), the page says the standard flows have an update. Save writes the new build. Until then the project keeps its written flows.
- The page's options are read back from the written `default` signup flow: one identify step offering several login IDs means `ONE_OF`, one identify step per login ID means `ALL_OF`; a `fill_form` step gives the form fields. A project with no written flows starts from `ONE_OF` and no form fields.
- In custom mode the page shows the custom-mode tabs (see Custom mode). Use custom auth flows and Switch back are described there.

### Other pages that shape the flows

The 2FA page, Bot Protection page and Social / Enterprise Login page (first or last provider; LDAP servers) change settings the standard flows depend on. Their Save also replaces each written `default` flow that carries the marker with its server-built flow, using the page's options read back from the written flows. Types not written, and written flows without the marker, are left as they are. In custom mode they say the custom flows may need the change too.

### Apps routed to other flows

Flow groups (`ui.authentication_flow.groups`) and an app's `x_authentication_flow_allowlist` can send apps to flows other than `default`. A project is either standard or custom (fung, 2026-12-11). Other flows and flow groups belong to custom mode. For backward compatibility, a standard-mode project that already has non-`default` flows or flow groups gets a **Flows** tab after Collect user profile:

- A note: apps in these flow groups don't follow Methods, they run the flows listed; the flows can be edited or removed here; to add flows, switch to custom auth flows.
- **Other flows** and **Flow groups** as in custom mode, without **New flow** and **New group**. No New accounts card and no Default flows: Methods covers those.
- Clicking a flow opens the builder sub-page as in custom mode.
- A flow that uses a login ID not listed on Methods is flagged, in the list and in the builder.

The tab disappears once the last such flow and group are removed.

### The builder (#6075)

The builder's flow list becomes the Flows tab and its editor a sub-page of this page; the Auth Flows route redirects here. A written `default` flow that matches the server build shows as **Standard**, otherwise **Edited**. Saving a flow in the builder removes its marker. Its **Reset to standard** writes the server-built flow, without the marker in custom mode.

## Existing projects

Nothing changes at runtime until someone saves the page: projects without written flows keep the runtime-generated ones. The first Save writes all six flows, which then follow this page. Projects whose `default` flows were already customised in the builder open in custom mode.

## Rollout

Behind `auth_flow_builder_enabled`, like Auth Flows. With the flag off, the current Login Methods page stays. A project that saved the new page and then has the flag turned off would drift, because the old page doesn't write flows. That is accepted while the flag only covers test projects; the flag is removed (DEV-3932) once the new page ships for everyone. *(My call.)*

## Server changes

- Generator options `signupLoginIDs`, `signupFormFields` (default: today's output).
- The portal API field above.
- The optional standard marker on a flow in the `authentication_flow` schema. Additive; existing configs stay valid. No migration.

## Left to the builder

- Component choices, following the portal's v2 conventions.
- The query's exact names and the GraphQL input shape for the draft config.
- The marker's field name, and how the update check compares flows (ignoring ordering and default-valued keys).
- The preview's rendering.
- How the rules drawers and the Collect user profile table are built from today's Login Methods code.
- How the builder's list and editor are moved under this page (routes, breadcrumbs, redirects from the old Auth Flows URLs).
