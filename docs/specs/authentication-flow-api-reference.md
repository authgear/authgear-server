- [Authentication Flow API](#authentication-flow-api)
- [State and Branching](#state-and-branching)
- [HTTP API](#http-api)
  * [HTTP response](#http-response)
    + [Successful response](#successful-response)
    + [Finish response](#finish-response)
    + [Error response](#error-response)
  * [Create an authentication flow](#create-an-authentication-flow)
    + [Create with an authorization request](#create-with-an-authorization-request)
  * [Pass an input to a state of an authentication flow](#pass-an-input-to-a-state-of-an-authentication-flow)
  * [Retrieve a state again](#retrieve-a-state-again)
  * [Listen for change with Websocket](#listen-for-change-with-websocket)
- [Login link](#login-link)
- [Reference on input and output](#reference-on-input-and-output)
  * [type: signup; action.type: identify](#type-signup-actiontype-identify)
    + [Bot protection](#bot-protection)
      - [Bot protection input](#bot-protection-input)
      - [Bot protection input; type: cloudflare](#bot-protection-input-type-cloudflare)
      - [Bot protection input; type: recaptchav2](#bot-protection-input-type-recaptchav2)
      - [Bot protection error](#bot-protection-error)
    + [Form in identification options](#form-in-identification-options)
    + [identification: email](#identification-email)
    + [identification: phone](#identification-phone)
    + [identification: username](#identification-username)
    + [identification: oauth](#identification-oauth)
    + [identification: ldap](#identification-ldap)
    + [type: signup; action.type: identify; data.type: account_linking_identification_data](#type-signup-actiontype-identify-datatype-account_linking_identification_data)
  * [type: signup; action.type: verify](#type-signup-actiontype-verify)
  * [type: signup; action.type: create_authenticator](#type-signup-actiontype-create_authenticator)
    + [Bot protection](#bot-protection-1)
    + [authentication: primary_password](#authentication-primary_password)
    + [authentication: primary_oob_otp_email](#authentication-primary_oob_otp_email)
    + [authentication: primary_oob_otp_sms](#authentication-primary_oob_otp_sms)
    + [authentication: secondary_password](#authentication-secondary_password)
    + [authentication: secondary_oob_otp_email](#authentication-secondary_oob_otp_email)
    + [authentication: secondary_oob_otp_sms](#authentication-secondary_oob_otp_sms)
    + [authentication: secondary_totp](#authentication-secondary_totp)
  * [type: signup; action.type: view_recovery_code](#type-signup-actiontype-view_recovery_code)
  * [type: signup; action.type: prompt_create_passkey](#type-signup-actiontype-prompt_create_passkey)
  * [type: signup; action.type: fill_form](#type-signup-actiontype-fill_form)
  * [type: login; action.type: identify](#type-login-actiontype-identify)
    + [identification: id_token](#identification-id_token)
    + [identification: select_account](#identification-select_account)
    + [identification: passkey](#identification-passkey)
  * [type: login; action.type: authenticate](#type-login-actiontype-authenticate)
    + [Bot protection](#bot-protection-2)
    + [authentication: primary_password](#authentication-primary_password-1)
    + [authentication: primary_oob_otp_email](#authentication-primary_oob_otp_email-1)
    + [authentication: primary_oob_otp_sms](#authentication-primary_oob_otp_sms-1)
    + [authentication: primary_passkey](#authentication-primary_passkey)
    + [authentication: secondary_password](#authentication-secondary_password-1)
    + [authentication: secondary_oob_otp_email](#authentication-secondary_oob_otp_email-1)
    + [authentication: secondary_oob_otp_sms](#authentication-secondary_oob_otp_sms-1)
    + [authentication: secondary_totp](#authentication-secondary_totp-1)
  * [type: login; action.type: change_password](#type-login-actiontype-change_password)
  * [type: login; action.type: prompt_create_passkey](#type-login-actiontype-prompt_create_passkey)
  * [type: login; action.type: fill_form](#type-login-actiontype-fill_form)
  * [type: signup_login; action.type: identify](#type-signup_login-actiontype-identify)
  * [type: account_recovery; action.type: identify](#type-account_recovery-actiontype-identify)
    + [Bot protection](#bot-protection-3)
    + [identification: email](#identification-email-1)
    + [identification: phone](#identification-phone-1)
  * [type: account_recovery; action.type: select_destination](#type-account_recovery-actiontype-select_destination)
  * [type: account_recovery; action.type: verify_account_recovery_code](#type-account_recovery-actiontype-verify_account_recovery_code)
  * [type: account_recovery; action.type: reset_password](#type-account_recovery-actiontype-reset_password)
- [Reference on action data](#reference-on-action-data)
  * [identification_data](#identification_data)
  * [authentication_data](#authentication_data)
  * [oauth_data](#oauth_data)
  * [account_linking_identification_data](#account_linking_identification_data)
  * [create_authenticator_data](#create_authenticator_data)
  * [view_recovery_code_data](#view_recovery_code_data)
  * [fill_form_data](#fill_form_data)
  * [select_oob_otp_channels_data](#select_oob_otp_channels_data)
  * [verify_oob_otp_data](#verify_oob_otp_data)
  * [create_passkey_data](#create_passkey_data)
  * [create_totp_data](#create_totp_data)
  * [new_password_data](#new_password_data)
  * [account_recovery_identification_data](#account_recovery_identification_data)
  * [account_recovery_select_destination_data](#account_recovery_select_destination_data)
  * [account_recovery_verify_code_data](#account_recovery_verify_code_data)

# Authentication Flow API

Authentication Flow API is a HTTP API to create and run an authentication flow. It is the same API that powers that Auth UI of Authgear. With Authentication Flow API, you can build your own UI while preserving the capability of running complicated authentication flow as Auth UI does.

# State and Branching

An authentication flow has a constant ID that never changes. When an authentication flow is created, it has one state. A state of an authentication flow is identified by its unique state token. A particular state of authentication flow reacts to an input, and produce a new state. You keep track of the latest state token and feed an input to it to obtain another state token. In doing this you move forward in the authentication flow.

In some steps in an authentication flow, you can take any one branch to continue. For example, your project may be configured to let the end-user to sign in with email address or phone number. In this case, there are two branches. Assume the current state is **StateA**. You pass an input to **StateA** to select the email address branch, you get a new state **StateB** with the email address branch selected. If the end-user changes their mind and taps the back button, we have to allow them to select phone number. This can be done by passing an input to **StateA** to select the phone number branch, resulting in a new state **StateC**. What if the end-user changes their mind again? All you need to do is to pass an input to **StateA** to select the email address branch, and get a new state **StateB’**. **StateB** and **StateB’** are equal in their contents, only the state tokens are different.

As long as you associate the state token with the navigation, you can easily build multi-step UI.

- On the web where the [History API](https://developer.mozilla.org/en-US/docs/Web/API/History_API) is usually used to implement navigation, you can store the state ID in the `state` of a history entry.
- On iOS where [UIViewController](https://developer.apple.com/documentation/uikit/uiviewcontroller) usually represents a screen, you can store the state ID as a property of the view controller.
- On Android where Activity or Fragment usually represents a screen, you can store the state token as a property of the Activity or the Fragment, and implement onSaveInstanceState and onRestoreInstanceState to ensure the state token is persisted.

# HTTP API

## HTTP response

Authentication Flow API always returns a JSON response of the same shape.

### Successful response

```json
{
  "result": {
    "state_token": "authflowstate_blahblahblah",
    "type": "login",
    "name": "default",
    "action": {
      "type": "authenticate",
      "authentication": "primary_oob_otp_email",
      "data": {}
    }
  }
}
```

- `state_token`: The token that refers to this particular state of an authentication flow.
- `id`: The ID of the authentication flow. It is a constant for a particular authentication flow.
- `type`: The type of the authentication flow. Possible values are
  - `signup`: The flow to sign up as a new user.
  - `login`: The flow to sign in as a new user.
  - `signup_login`: This flow will either become `signup` or `login` depending on the input. If the end-user enters an existing login ID, then the flow will becomes `login`, otherwise, it is `signup`.
  - `reauth`: The flow to authenticate the signed-in user again.
  - `promote`: The flow to promote an anonymous user to a normal user.
  - `account_recovery`: The flow to recover an account. Currently it can request a reset password link / reset password code to reset primary password.
- `name`: The name of the authentication flow. See [Create an authentication flow](#create-an-authentication-flow)
- `action`: An object containing information about the current action.
  - `action.type`: The type of step. See [Reference on input and output](#reference-on-input-and-output)
  - `action.authentication`: The taken authentication branch.
  - `action.identification`: The taken identification branch.
  - `action.data`: An object containing action-specific data. See [Reference on input and output](#reference-on-input-and-output)

### Finish response

```json
{
  "result": {
    "state_token": "authflowstate_blahblahblah",
    "type": "login",
    "name": "default",
    "action": {
      "type": "finished",
      "data": {
        "finish_redirect_uri": "https://myapp.authgear.cloud/..."
      }
    }
  }
}
```

- `action.type`: When the flow has finished, the value is `finished`.
- `action.type.data.finish_redirect_uri`: When the flow has finished, you must redirect to this URI to return the control back to Authgear.

A flow [created with an authorization request](#create-with-an-authorization-request) finishes with a `code` instead:

```json
{
  "result": {
    "state_token": "authflowstate_blahblahblah",
    "type": "login",
    "name": "default",
    "action": {
      "type": "finished",
      "data": {
        "code": "..."
      }
    }
  }
}
```

- `action.data.code`: An authorization code. Exchange it at the token endpoint as specified in [Code from an Authentication Flow](./oidc.md#code-from-an-authentication-flow).

### Error response

```json
{
  "error": {
    "name": "Unauthorized",
    "reason": "InvalidCredentials",
    "message": "invalid credentials",
    "code": 401,
    "info": {}
  }
}
```

- `reason`: You use this string to distinguish between different errors. Do NOT use `message` as it could change anytime.
- `info`: An object containing extra information about the error. It can be absent (i.e. not `null`, but absent)

## Create an authentication flow

```
POST /api/v1/authentication_flows
Content-Type: application/json

{
  "type": "login",
  "name": "default"
}
```

Create an authentication flow by specifying the `type` and the `name`. Use the name `default` to use Builtin flows. Auth UI runs Builtin flows by default.

A `promote` flow promotes the anonymous user named by `login_hint`, from `url_query` or the [authorization request](#create-with-an-authorization-request). It must be an anonymous [`login_hint`](./oidc.md#login_hint) with a valid `jwt` or `promotion_code`, or the request is rejected.

```
POST /api/v1/authentication_flows
Content-Type: application/json

{
  "type": "account_recovery",
  "name": "default",
  "url_query": "client_id=my_app&ui_locales=zh-HK"
}
```

- `url_query`: Optional. The query of the URL that the UI was opened with, such as the URL a Custom UI receives from the authorization endpoint. These parameters are read from it:

| Parameter | Meaning |
|---|---|
| `x_ref` | Binds the flow to the authorization request that redirected to the UI. The flow takes the request's parameters, including those below |
| `client_id` | As in the [authentication request](./oidc.md#authentication-request). It decides the [allowed flows](./authentication-flow-selection.md#custom-ui--authflow-api) |
| `ui_locales` | As in the authentication request. Without it, the language comes from the `Accept-Language` header |
| `state`, `x_state`, `login_hint` | As in the authentication request |

`client_id` names the client when no authorization request is bound: `x_ref` is absent, or its request has expired. The UI is then opened without one, such as for account recovery started on its own.

When an authorization request is bound, its client receives the tokens, so it is the only client of the flow. The other parameters in `url_query` replace those of the bound request.

The request is rejected when:

- `client_id` names no client.
- `client_id` differs from the client of the bound authorization request.

### Create with an authorization request

A first-party app that renders its own UI can run the flow for an OAuth authorization request, without a browser. The app first sends the authorization request to the [Pushed Authorization Request endpoint](./oidc.md#pushed-authorization-request), then creates the flow with the `request_uri` it receives. The flow [finishes with a `code`](#finish-response) that the app exchanges for tokens. The SDK does this in its [Authflow API](./sdk-authflow.md).

```
POST /api/v1/authentication_flows
Content-Type: application/json

{
  "type": "login",
  "name": "default",
  "oauth": {
    "request_uri": "urn:ietf:params:oauth:request_uri:abc123",
    "client_id": "my_app"
  }
}
```

- `oauth`: Binds the flow to an OAuth authorization request made to Authgear. It is unrelated to [`identification: oauth`](#identification-oauth), which signs in with an OAuth provider.
- `oauth.request_uri`: The `request_uri` from the Pushed Authorization Request endpoint.
- `oauth.client_id`: The `client_id` of the pushed authorization request.

The request is rejected when:

- `request_uri` is unknown, expired, or already used to create a flow.
- `client_id` is not the client that pushed the authorization request. The `request_uri` can still be used.
- `type` is `account_recovery`. Account recovery issues no tokens.
- `url_query` is also given.

The flow creates no IdP session. The only session is the one the token endpoint issues for the `code`.

## Pass an input to a state of an authentication flow

```
POST /api/v1/authentication_flows/states/input
Content-Type: application/json

{
  "state_token": "{{ STATE_TOKEN }}"
  "input": {}
}
```

```
POST /api/v1/authentication_flows/states/input
Content-Type: application/json

{
  "state_token": "{{ STATE_TOKEN }}"
  "batch_input": [{}, {}]
}
```

Pass an input to a state of an authentication flow by specifying `state_token` and `input`. See [Reference on input and output](#reference-on-input-and-output) for details on `input`.

Or if you want to pass multiple input at once, replace `input` with `batch_input`. `batch_input` must be an array with at least one element.

## Retrieve a state again

```
POST /api/v1/authentication_flows/states
Content-Type: application/json

{
  "state_token": "{{ state_token }}"
}
```

Retrieve a state by by specifying `state_token`. Typically you do not need this because the state is returned after creation or after input was passed.

## Listen for change with Websocket

```
GET {{ websocket_url }}
Connection: Upgrade
```

Connect to the `websocket_url` in the data of a step. Only a [login link](#login-link) step has it. The only message you will receive is `{"kind":"refresh"}`, sent when the link is approved. Upon receiving the message, [retrieve the state again](#retrieve-a-state-again).

A message sent while you are not connected is lost. After connecting, and after reconnecting, retrieve the state again to see a change made meanwhile.

# Login link

When a project uses [login link](./login-link.md), an email OOB-OTP is sent as a link instead of a code. A step sends a link when its data is `verify_oob_otp_data` with `otp_form: link`:

| `action.type` | When |
|---|---|
| `authenticate` | Authenticating with `primary_oob_otp_email` or `secondary_oob_otp_email`. |
| `create_authenticator` | Setting up `primary_oob_otp_email` or `secondary_oob_otp_email` when the email address is not verified yet. |

The `verify` step of a `signup` flow always sends a code.

Such a step returns a response like the following.

```json
{
  "result": {
    "state_token": "authflowstate_blahblahblah",
    "type": "login",
    "name": "default",
    "action": {
      "type": "authenticate",
      "data": {
        "type": "verify_oob_otp_data",
        "channel": "email",
        "otp_form": "link",
        "websocket_url": "wss://...",
        "masked_claim_value": "john******@example.com",
        "code_length": 32,
        "can_resend_at": "2023-09-21T00:00:00+08:00",
        "can_check": false,
        "failed_attempt_rate_limit_exceeded": false
      }
    }
  }
}
```

To complete the step:

1. Connect to `websocket_url`, and tell the end-user to open the link sent to `masked_claim_value`.
2. The end-user opens the link and approves it on an approval page, provided by Auth UI or by your Custom UI. See [Login Link](./login-link.md#approval-page) for building your own, and [its API](./login-link.md#api).
3. Once the link is approved, the websocket receives `{"kind": "refresh"}`. [Retrieve the state again](#retrieve-a-state-again); `can_check` is now `true`.
4. Pass this input to complete the step:

```json
{
  "check": true
}
```

Pass it only when `can_check` is `true`. Before the link is approved, the input fails with `InvalidCredentials` and counts as a failed attempt; too many failed attempts invalidate the link. Without a websocket, [retrieve the state again](#retrieve-a-state-again), for example when the end-user taps a button in your UI, and check `can_check`.

To request a resend, pass this input

```json
{
  "resend": true
}
```

`can_resend_at` tells you the earliest time you can trigger resend without encountering rate limit error. `code_length` can be ignored, because the end-user never types the code.

# Reference on input and output

## type: signup; action.type: identify

When you are in this step of this flow, you will see a response like the following.

```json
{
  "result": {
    "state_token": "authflowstate_5R6NM7HGGKV64538R0QEGY9RQBDM4PZD",
    "type": "signup",
    "name": "default",
    "action": {
      "type": "identify",
      "data": {
        "type": "identification_data",
        "options": [
          {
            "identification": "email"
          },
          {
            "identification": "phone",
            "bot_protection": {
              "enabled": true,
              "provider": {
                "type": "cloudflare"
              }
            }
          },
          {
            "identification": "oauth",
            "provider_type": "google",
            "alias": "google",
            "provider_status": "active"
          },
          {
            "identification": "oauth",
            "provider_type": "wechat",
            "alias": "wechat_mobile",
            "wechat_app_type": "mobile",
            "provider_status": "active"
          }
        ]
      }
    }
  }
}
```

### Bot protection

Each option may contain the key `bot_protection`.

The shape of `bot_protection`:

```json
{
  "enabled": true,
  "provider": {
    "type": "recaptchav3"
  }
}
```

- `enabled`: If it is true, then selecting this option requires performing Captcha challenge first.
- `provider.type`: You use this to determine which client side library and which client side credentials to use.

#### Bot protection input

To pass a bot protection input, pass an input of the following shape:

```json
{
  "bot_protection": {
    "type": "cloudflare",
    "response": { ... }
  }
}
```

- `bot_protection.type`: The type of the bot protection provider.

Other fields are provider-specific.

#### Bot protection input; type: cloudflare

- `bot_protection.response`: The response provided by the Turnstile client-side library.

#### Bot protection input; type: recaptchav2

- `bot_protection.response`: The response provided by the reCAPTCHA v2 client-side library.

#### Bot protection error

When you submit an input without performing Captcha challenge, you will receive the following error.

```json
{
  "error": {
    "name": "Forbidden",
    "reason": "BotProtectionRequired",
    "message': "bot protection required",
    "code": 403,
    "info": {}
  }
}
```

### Form in identification options

In signup and promote flows, an `email`, `phone`, or `username` option may contain the key `form`, which is the same as `form` in [fill_form_data](#fill_form_data):

```json
{
  "identification": "username",
  "form": {
    "name": "names",
    "fields": [
      {
        "key": "/given_name",
        "type": "string",
        "required": true
      }
    ]
  }
}
```

Render the fields together with the login ID input. The input of that option takes `fields`, with the same meaning and rules as the input of [fill_form](#type-signup-actiontype-fill_form):

```json
{
  "identification": "username",
  "login_id": "johndoe",
  "fields": [
    {
      "key": "/given_name",
      "value": "John"
    }
  ]
}
```

The errors are those of the login ID and those of [fill_form](#type-signup-actiontype-fill_form). On any error, the flow stays in this step. See [Forms in the identify step](./user-profile/profile-filling.md#forms-in-the-identify-step).

### identification: email

The presence of this means you can sign up with an email address.

```json
{
  "identification": "email"
}
```

The corresponding input is

```json
{
  "identification": "email",
  "login_id": "johndoe@example.com"
}
```

### identification: phone

The presence of this means you can sign up with a phone number.

```json
{
  "identification": "phone"
}
```

The corresponding input is

```json
{
  "identification": "phone",
  "login_id": "+85298765432"
}
```

Note that the phone number **MUST BE** in **E.164** format without any separators nor spaces.

### identification: username

The presence of this means you can sign up with a username.

```json
{
  "identification": "username"
}
```

The corresponding input is

```json
{
  "identification": "username",
  "login_id": "johndoe"
}
```

### identification: oauth

The presence of this means you can sign up with an OAuth provider.

```json
{
  "identification": "oauth",
  "provider_type": "google",
  "alias": "google",
  "provider_status": "active"
}
```

- `provider_type`: The type of the OAuth provider. Possible values are
  - `google`
  - `facebook`
  - `github`
  - `linkedin`
  - `azureadv2`
  - `azureadb2c`
  - `adfs`
  - `apple`
  - `wechat`
- `alias`: The identifier of the OAuth provider. You pass this in the input.
- `provider_status`: The status about this option. It has the following valid values.
  - `active`: The OAuth provider has credentials configured and it is usable.
  - `missing_credentials`: The OAuth provider is missing credentials and it is NOT usable.
  - `using_demo_credentials`: The OAuth provider is using a shared credentials for demo purpose. It is NOT for production use.

The corresponding input is

```json
{
  "identification": "oauth",
  "alias": "google",
  "redirect_uri": "<https://example.com/oauth/redirect/google>"
}
```

- `alias`: The `alias` you see in the response. You pass this to tell Authgear which OAuth provider you choose.
- `redirect_uri`: The redirect URI after the provider has finished authenticating the end-user. This should be an URL to your website, where you must continue the authentication flow.

After passing this input, you will see a response like this

```json
{
  "result": {
    "state_token": "authflowstate_PZMX4FG4N82WGSSY0Y398YH0F9BX4FPX",
    "type": "signup",
    "name": "default",
    "action": {
      "type": "identify",
      "identification": "oauth",
      "data": {
        "type": "oauth_data",
        "alias": "google",
        "oauth_provider_type": "google",
        "oauth_authorization_url": "<https://google.com/oauth2>"
      }
    }
  }
}
```

You must redirect the end user to `oauth_authorization_url`. This is typically done by `window.location.href = {{ oauth_authorization_url }}`. Before you perform redirection, you typically need to add the query parameter `state` to `oauth_authorization_url`, so that you can resume the authentication flow.

The OAuth provider will authenticate the end-user, and then redirect back to the `redirect_uri` you provided.
You parse the callback URI and extract the `state` parameter in the query to resume your authentication flow.
You pass the URL encoded query as the next input.

Here are some examples:

```json
{
  "query": "state=mystate&code=some_authorization_code"
}
```

```json
{
  "query": "state=mystate&error=some_error&error_description=this+is+url+encoded+spaces+become+plus+sign"
}
```

### identification: ldap

The presence of this means you can sign up with a username.

```json
{
  "identification": "ldap",
  "server_name": "ldap-server-1",
}
```

The corresponding input is

```json
{
  "identification": "ldap",
  "server_name": "ldap-server-1",
  "username": "johndoe",
  "password": "password"
}
```

### type: signup; action.type: identify; data.type: account_linking_identification_data

During identification steps in signup flow, an account linking could be triggered. In this case, you will see a response like the following:

```json
{
  "result": {
    "state_token": "authflowstate_9A2FKQJ9YWBM85255632SFQT6RQ41P5V",
    "type": "signup",
    "name": "default",
    "action": {
      "type": "identify",
      "identification": "oauth",
      "data": {
        "type": "account_linking_identification_data",
        "options": [
          {
            "identification": "email",
            "action": "login_and_link",
            "masked_display_name": "exam****@gmail.com"
          },
          {
            "identification": "oauth",
            "action": "login_and_link",
            "masked_display_name": "exam****@gmail.com",
            "provider_type": "github",
            "alias": "github",
            "provider_status": "active"
          }
        ]
      }
    }
  }
}
```

This means account linking was triggered by the previously identified identity. You can find the followings in `action.data`:

- `options`: Contains options that you can use to continue the account linking flow. The items contains the following fields:
  - `identification`: See [type: signup; action.type: identify](#type-signup-actiontype-identify). They are having the same meaning.
  - `action`: This field specify what is going to happen when this option is selected. The only possible value in current version is `login_and_link`.
      - `login_and_link`: You need to login to one of the account in `options`. After that, the identity you have just created in previous steps will be linked to the logged in account.
  - `masked_display_name`: The display name of the identity to use. Different from signup flow, during account linking, you must use an existing identity to start account linking. The display name here is the display name of the referred identity of this option. If it is an `email`, a masked email will be displayed. If it is a `phone`, a masked phone number will be displayed. If it is a `username`, the username will be displayed without masking. If it is a `oauth` identity, the display name will be a name which you should be able to recongize the account in that provider.

  - `provider_type`: Only exist if `identification` is `oauth`. It is the type of the oauth provider. Read [identification: oauth](#identification-oauth) for details.
  - `alias`: Only exist if `identification` is `oauth`. It is the alias of the oauth provider. Read [identification: oauth](#identification-oauth) for details.
  - `provider_status`: Only exist if `identification` is `oauth`. The status of the oauth provider. Read [identification: oauth](#identification-oauth) for details.


You should pass an input to choose an option to continue for the account linking, here is an example of the corresponding input:

```json
{
  "index": 0
}
```

- `index`: The index of the option you choose.

In case the option you are choosing is `"identification": "oauth"`, `redirect_uri` must be included in the input as well:

```json
{
  "index": 0,
  "redirect_uri": "http://localhost:3000/sso/oauth2/callback/github"
}
```

- `redirect_uri`: The redirect URI after the provider has finished authenticating the end-user. Read [identification: oauth](#identification-oauth) for details.

## type: signup; action.type: verify

When you are in this step, you **MAY** see a response like the following

```json
{
  "result": {
    "state_token": "authflowstate_PZMX4FG4N82WGSSY0Y398YH0F9BX4FPX",
    "type": "signup",
    "name": "default",
    "action": {
      "type": "verify",
      "data": {
        "type": "select_oob_otp_channels_data",
        "channels": [
          "sms",
          "whatsapp"
        ]
      }
    }
  }
}
```

It is asking how to deliver the OTP. You pass the following input

```json
{
  "channel": "sms"
}
```

When you are in this step, you WILL see a response like the following. The OTP in this step is always a code. For `verify_oob_otp_data` with `otp_form: link` in other steps, see [Login link](#login-link).

```json
{
  "result": {
    "state_token": "authflowstate_blahblahblah",
    "type": "signup",
    "name": "default",
    "action": {
      "type": "verify",
      "data": {
        "type": "verify_oob_otp_data",
        "channel": "email",
        "otp_form": "code",
        "masked_claim_value": "john******@example.com",
        "code_length": 6,
        "can_resend_at": "2023-09-21T00:00:00+08:00",
        "can_check": false,
        "failed_attempt_rate_limit_exceeded": false
      }
    }
  }
}
```

A OTP will be sent to the end-user at `masked_claim_value`.

To request a resend, pass this input

```json
{
  "resend": true
}
```

After the end-user has entered the code in your UI, pass this input

```json
{
  "code": "000000"
}
```

`can_resend_at` tells you the earliest time you can trigger resend without encountering rate limit error. Use this information to implement a cooldown counter in your UI.

`code_length` tells you the length of the OTP, as a hint to the end-user.

## type: signup; action.type: create_authenticator

When you are in this step, you will see the following response if you are setting up a primary authenticator.

```json
{
  "result": {
    "state_token": "authflowstate_DVW3H3Q9YDB3BRAA15D74V1PYGX6XYJB",
    "type": "signup",
    "name": "default",
    "action": {
      "type": "create_authenticator",
      "data": {
        "type": "create_authenticator_data",
        "options": [
          {
            "authentication": "primary_oob_otp_email",
            "otp_form": "code",
            "channels": [
              "email"
            ],
            "target": {
              "masked_display_name": "+852*****123",
              "verification_required": false
            }
          },
          {
            "authentication": "primary_password",
            "password_policy": {
              "minimum_length": 8,
              "alphabet_required": true,
              "digit_required": true,
              "history": {
                "enabled": false
              }
            }
          }
        ]
      }
    }
  }
}
```

Or this response if you are setting up 2FA.

```json
{
  "result": {
    "state_token": "authflowstate_blahblahblah",
    "type": "signup",
    "name": "default",
    "action": {
      "type": "create_authenticator",
      "data": {
        "type": "create_authenticator_data",
        "options": [
          {
            "authentication": "secondary_totp"
          },
          {
            "authentication": "secondary_password",
            "password_policy": {
              "minimum_length": 8,
              "alphabet_required": true,
              "digit_required": true
            }
          },
          {
            "authentication": "secondary_oob_otp_email",
            "otp_form": "code",
            "channels": [
              "email"
            ]
          },
          {
            "authentication": "secondary_oob_otp_sms",
            "otp_form": "code",
            "channels": [
              "sms"
            ]
          }
        ]
      }
    }
  }
}
```

### Bot protection

Each option may contain the key `bot_protection`.

If this key is present, then bot protection is enabled.

See [Bot protection](#bot-protection) for details.

### authentication: primary_password

The presence of this means you can create a primary password.

```json
{
  "authentication": "primary_password",
  "password_policy": {
    "minimum_length": 8
  }
}
```

`password_policy` tells you the requirements on the password. Here is the full version of it

```json
{
  "minimum_length": 8,
  "uppercase_required": true,
  "lowercase_required": true,
  "alphabet_required": true,
  "digit_required": true,
  "symbol_required": true,
  "minimum_zxcvbn_score": 4
}
```

Any of the properties can be absent. If a property is absent, then the requirement indicated by the property DOES NOT apply.

- `minimum_length`: The minimum length of the password.
- `uppercase_required`: The password must contain at least one uppercase character.
- `lowercase_required`: The password must contain at least one lowercase character.
- `alphabet_required`: The password must contain at least one uppercase or lowercase character.
- `digit_required`: The password must contain at least one digit.
- `symbol_required`: The password must contain at least one non-alphanumeric character.
- `minimum_zxcvbn_score`: The minimum [zxcvbn](https://github.com/dropbox/zxcvbn#usage) score. Possible values are 0,1,2,3,4.

The corresponding input is

```json
{
  "authentication": "primary_password",
  "new_password": "some.very.secure.password"
}
```

### authentication: primary_oob_otp_email

The presence of this means you can create a primary Out-of-band (OOB) One-time-password (OTP) authenticator using an email address.

```json
{
  "authentication": "primary_oob_otp_email",
  "otp_form": "code",
  "channels": [
    "email"
  ]
}
```

The corresponding input is

```json
{
  "authentication": "primary_oob_otp_email",
  "channel": "email"
}
```

In case `target` is present and `target.verification_required` is false, you do not need to verify the email address. Otherwise, you **MAY** enter a state where you need to verify the email address. If `otp_form` is `link`, see [Login link](#login-link).

### authentication: primary_oob_otp_sms

The presence of this means you can create a primary OOB OTP authenticator using phone number.

```json
{
  "authentication": "primary_oob_otp_sms",
  "otp_form": "code",
  "channels": [
    "sms"
  ]
}
```

The corresponding input is

```json
{
  "authentication": "primary_oob_otp_sms",
  "channel": "sms"
}
```

In case `target` is present and `target.verification_required` is false, you do not need to verify the phone number. Otherwise, you **MAY** enter a state where you need to verify the phone number.

### authentication: secondary_password

The presence of this means you can create a secondary password.

```json
{
  "authentication": "secondary_password",
  "password_policy": {
    "minimum_length": 8
  }
}
```

Use `password_policy` to implement your password strength validator in the UI. The corresponding input is

```json
{
  "authentication": "secondary_password",
  "new_password": "some.very.secure.password"
}
```

### authentication: secondary_oob_otp_email

The presence of this means you can create a secondary Out-of-band (OOB) One-time-password (OTP) authenticator using an email address.

```json
{
  "authentication": "secondary_oob_otp_email",
  "otp_form": "code",
  "channels": [
    "email"
  ]
}
```

The corresponding input is

```json
{
  "authentication": "secondary_oob_otp_email",
  "channel": "email",
  "target": "johndoe@example.com"
}
```

`target` can be different (and is usually different) from the email address the end-user uses to sign in.

After passing the input, you **WILL** enter a state where you need to verify the email address. If `otp_form` is `link`, see [Login link](#login-link).

### authentication: secondary_oob_otp_sms

The presence of this means you can create a secondary OOB OTP authenticator using phone number.

```json
{
  "authentication": "secondary_oob_otp_sms",
  "otp_form": "code",
  "channels": [
    "sms"
  ]
}
```

The corresponding input is

```json
{
  "authentication": "secondary_oob_otp_sms",
  "channel": "sms",
  "target": "+85298765432"
}
```

`target` **MUST BE** in **E.164** format without any separators nor spaces. It can be different (and is usually different) from the phone number the end-user uses to sign in.

After passing the input, you **WILL** enter a state where you need to verify the phone number.

### authentication: secondary_totp

The presence of this means you can create a secondary Time-based One-time-password (TOTP) authenticator.

```json
{
  "authentication": "secondary_totp"
}
```

The corresponding input is

```json
{
  "authentication": "secondary_totp"
}
```

After passing the above input, you will see a response like this

```json
{
  "result": {
    "state_token": "authflowstate_blahblahblah",
    "type": "signup",
    "name": "default",
    "action": {
      "type": "authenticate",
      "authentication": "secondary_totp",
      "data": {
        "type": "create_totp_data",
        "secret": "SEURUM6364TM7TRL5SSGDVURZRHZY34O",
        "otpauth_uri": "otpauth://totp/johndoe@example.com?algorithm=SHA1&digits=6&issuer=http%3A%2F%2Flocalhost%3A3100&period=30&secret=SEURUM6364TM7TRL5SSGDVURZRHZY34O"
      }
    }
  }
}
```

- `secret`: It is the value the end-user need to enter if they want to set up TOTP manually.
- `otpauth_uri`: The intended usage of this URI is construct a QR code image of it. Present the QR code image to the end-user and ask them to scan the code with their TOTP authenticator application, such as Google Authenticator.

After the end-user has set up the TOTP, they have to verify once to prove that the setup is fine. Collect the TOTP from the end-user and pass this input.

```json
{
  "code": "000000"
}
```

## type: signup; action.type: view_recovery_code

When you are in this step of this flow, you will see a response like the following.

```json
{
  "result": {
    "state_token": "authflowstate_VN0JDCRTFJBPW230WXVX17RD0FKHC23B",
    "type": "signup",
    "name": "default",
    "action": {
      "type": "view_recovery_code",
      "data": {
        "type": "view_recovery_code_data",
        "recovery_codes": [
          "94X5NST2VM",
          "ZTC1BQJSMX",
          "R6NA5BS8Z0",
          "WFKDRJPHXB",
          "K6V6EWJ6NZ",
          "0XHS2ARPDM",
          "4Q0GPJTC9H",
          "7MWXG4SJFN",
          "PN5DX4B9JV",
          "NRW9NP8MXK",
          "WPJQARRRKN",
          "QDS53NPH8D",
          "SC1AVJYT9Z",
          "KY1D2EXZM2",
          "ZVG3HMEFTC",
          "0Z6YXC5W95"
        ]
      }
    }
  }
}
```

You need to present `recovery_codes` to the end-user, preferably allow them to download the recovery codes. Ask confirmation from the end-user that they have saved the recovery codes. After that pass this input

```json
{
  "confirm_recovery_code": true
}
```

## type: signup; action.type: prompt_create_passkey

When you are in this step of this flow, you will see a response like the following

```json
{
  "result": {
    "state_token": "authflowstate_blahblahblah",
    "type": "signup",
    "name": "default",
    "action": {
      "type": "prompt_create_passkey",
      "data": {
        "type": "create_passkey_data",
        "creation_options": {
          "publicKey": {
            "challenge": "muG_Yk_VyupxTyF6A9v1RO3fwBLfYxZ4N1JtVZ6OtlU",
            "rp": {
              "id": "localhost",
              "name": "redacted"
            },
            "user": {
              "id": "ZDAzZjg2YTktMDA2MS00NDFiLTk1NjQtYTk3ZmVmMzFhM2E0",
              "name": "johndoe@oursky.com",
              "displayName": "johndoe@oursky.com"
            },
            "pubKeyCredParams": [
            {
              "type": "public-key",
              "alg": -7
            },
            {
              "type": "public-key",
              "alg": -257
            }
            ],
            "timeout": 300000,
            "authenticatorSelection": {
              "residentKey": "preferred",
              "userVerification": "preferred"
            },
            "attestation": "direct",
            "extensions": {
              "credProps": true,
              "uvm": true
            }
          }
        }
      }
    }
  }
}
```

To skip creation, pass this input

```json
{
  "skip": true
}
```

To create the passkey, you need to run some javascript

```jsx
function b64ToUint6(nChr) {
  return nChr > 64 && nChr < 91
    ? nChr - 65
    : nChr > 96 && nChr < 123
    ? nChr - 71
    : nChr > 47 && nChr < 58
    ? nChr + 4
    : nChr === 43
    ? 62
    : nChr === 47
    ? 63
    : 0;
}

function base64DecToArr(sBase64, nBlocksSize) {
  var sB64Enc = sBase64.replace(/[^A-Za-z0-9\\+\\/]/g, ""),
    nInLen = sB64Enc.length,
    nOutLen = nBlocksSize
      ? Math.ceil(((nInLen * 3 + 1) >> 2) / nBlocksSize) * nBlocksSize
      : (nInLen * 3 + 1) >> 2,
    taBytes = new Uint8Array(nOutLen);

  for (
    var nMod3, nMod4, nUint24 = 0, nOutIdx = 0, nInIdx = 0;
    nInIdx < nInLen;
    nInIdx++
  ) {
    nMod4 = nInIdx & 3;
    nUint24 |= b64ToUint6(sB64Enc.charCodeAt(nInIdx)) << (6 * (3 - nMod4));
    if (nMod4 === 3 || nInLen - nInIdx === 1) {
      for (nMod3 = 0; nMod3 < 3 && nOutIdx < nOutLen; nMod3++, nOutIdx++) {
        taBytes[nOutIdx] = (nUint24 >>> ((16 >>> nMod3) & 24)) & 255;
      }
      nUint24 = 0;
    }
  }

  return taBytes;
}

function uint6ToB64(nUint6) {
  return nUint6 < 26
    ? nUint6 + 65
    : nUint6 < 52
    ? nUint6 + 71
    : nUint6 < 62
    ? nUint6 - 4
    : nUint6 === 62
    ? 43
    : nUint6 === 63
    ? 47
    : 65;
}

function base64EncArr(aBytes) {
  var nMod3 = 2,
    sB64Enc = "";

  for (var nLen = aBytes.length, nUint24 = 0, nIdx = 0; nIdx < nLen; nIdx++) {
    nMod3 = nIdx % 3;
    if (nIdx > 0 && ((nIdx * 4) / 3) % 76 === 0) {
      sB64Enc += "\\r\\n";
    }
    nUint24 |= aBytes[nIdx] << ((16 >>> nMod3) & 24);
    if (nMod3 === 2 || aBytes.length - nIdx === 1) {
      sB64Enc += String.fromCodePoint(
        uint6ToB64((nUint24 >>> 18) & 63),
        uint6ToB64((nUint24 >>> 12) & 63),
        uint6ToB64((nUint24 >>> 6) & 63),
        uint6ToB64(nUint24 & 63),
      );
      nUint24 = 0;
    }
  }

  return (
    sB64Enc.substr(0, sB64Enc.length - 2 + nMod3) +
    (nMod3 === 2 ? "" : nMod3 === 1 ? "=" : "==")
  );
}

function base64URLToBase64(base64url) {
  let base64 = base64url.replace(/-/g, "+").replace(/_/g, "/");
  if (base64.length % 4 !== 0) {
    const count = 4 - (base64.length % 4);
    base64 += "=".repeat(count);
  }
  return base64;
}

function base64ToBase64URL(base64) {
  return base64.replace(/\\+/g, "-").replace(/\\//g, "_").replace(/=/g, "");
}

function trimNewline(str) {
  return str.replace(/\\r/g, "").replace(/\\n/g, "");
}

function deserializeCreationOptions(creationOptions) {
  const base64URLChallenge = creationOptions.publicKey.challenge;
  const challenge = base64DecToArr(base64URLToBase64(base64URLChallenge));
  creationOptions.publicKey.challenge = challenge;

  const base64URLUserID = creationOptions.publicKey.user.id;
  const userID = base64DecToArr(base64URLToBase64(base64URLUserID));
  creationOptions.publicKey.user.id = userID;

  if (creationOptions.publicKey.excludeCredentials != null) {
    for (const c of creationOptions.publicKey.excludeCredentials) {
      c.id = base64DecToArr(base64URLToBase64(c.id));
    }
  }
  return creationOptions;
}

function serializeAttestationResponse(credential) {
  const response = credential.response;

  const attestationObject = trimNewline(
    base64ToBase64URL(base64EncArr(new Uint8Array(response.attestationObject))),
  );
  const clientDataJSON = trimNewline(
    base64ToBase64URL(base64EncArr(new Uint8Array(response.clientDataJSON))),
  );

  let transports = [];
  if (typeof response.getTransports === "function") {
    transports = response.getTransports();
  }

  const clientExtensionResults = credential.getClientExtensionResults();

  return {
    id: credential.id,
    rawId: credential.id,
    type: credential.type,
    response: {
      attestationObject,
      clientDataJSON,
      transports,
    },
    clientExtensionResults,
  };
}

// Basically you need to deserialize the creation_options, and
// pass it to window.navigator.credentials.create(), and then
// serialize the return value and pass it back to the API.
async function main(creationOptions) {
  creationOptions = deserializeCreationOptions(options);
  const rawResponse = await window.navigator.credentials.create(creationOptions);
  if (rawResponse instanceof PublicKeyCredential) {
    const response = serializeAttestationResponse(rawResponse);
    return response;
  }
}
```

Pass `creation_options` to `main` and then pass this input

```json
{
  "creation_response": {{ resolved return value of main }}
}
```

## type: signup; action.type: fill_form

When you are in this step of this flow, you will see a response like the following.

```json
{
  "result": {
    "state_token": "authflowstate_blahblahblah",
    "type": "signup",
    "name": "default",
    "action": {
      "type": "fill_form",
      "data": {
        "type": "fill_form_data",
        "form": {
          "fields": [
            {
              "key": "/given_name",
              "type": "string",
              "required": true,
              "value": "John",
              "constraints": { "max_length": 50 }
            },
            {
              "key": "/x_plan",
              "type": "enum",
              "required": false,
              "options": [
                { "value": "free" },
                { "value": "pro" }
              ]
            }
          ]
        }
      }
    }
  }
}
```

Render one input for each item of `data.form.fields`, in order. See [fill_form_data](#fill_form_data). When and why this step appears is specified in [Profile Filling](./user-profile/profile-filling.md#the-fill_form-step).

The corresponding input is

```json
{
  "fields": [
    {
      "key": "/given_name",
      "value": "John"
    }
  ]
}
```

- `fields`: One item per field the end-user filled.
  - `key`: The `key` of a field in `data.form.fields`.
  - `value`: A value of the field's `type`.

A field absent from the input is treated as empty, and its stored value is cleared. Every field with `required: true` must be present and filled. A `key` not in `data.form.fields` is rejected.

If a value fails validation, the error is `ValidationFailed`, and the flow stays in this step.

If a hook on [authentication.form.post_submitted](./event.md#authenticationformpost_submitted) rejects the input, the error is `HookDisallowed`, and the flow stays in this step. Each entry of `info.reasons` may carry `reasons`, a list of `{ "type": "invalid_form_field", "key", "message" }` to show under the matching fields. See [Validation hook](./user-profile/profile-filling.md#validation-hook).

## type: login; action.type: identify

See [type: signup; action.type: identify](#type-signup-actiontype-identify). They are the same except that `type` is `login`, and options have no [form](#form-in-identification-options).

### identification: id_token

The presence of this means you can sign in with an ID Token.

```json
{
  "identification": "id_token"
}
```

The corresponding input is

```json
{
  "identification": "id_token",
  "id_token": "<ID_TOKEN>"
}
```

### identification: select_account

Only available in `login` and `signup_login` flows, when a Custom UI hosted same-site with Authgear has an eligible existing session. See [Custom UI: Select Account](./custom-ui-select-account.md) for eligibility rules, CORS requirements, and security analysis.

```json
{
  "identification": "select_account",
  "display_name": "user@example.com"
}
```

- `display_name`: The identifier of the account bound to the caller's session (e.g. email, phone number, or username), returned unmasked — the browser already implicitly has it via the session cookie.

Absent entirely when there's no eligible session; no client-supplied input can force its presence.

The corresponding input is

```json
{
  "identification": "select_account",
  "index": 0
}
```

- `index`: The position of this option within the full `options` array (same pattern as `primary_oob_otp_email`'s `index`).

An `index` that is out of bounds or doesn't refer to a `select_account` option is rejected by standard input validation, same as any other option's `index`.

If the session cookie no longer resolves to the same user recorded when the option was computed (e.g. the user signed out or switched accounts between seeing the option and submitting it):

```json
{
  "error": {
    "name": "Unauthorized",
    "reason": "SelectAccountSessionChanged",
    "message": "session no longer matches the selected account",
    "code": 401
  }
}
```

### identification: passkey

The presence of this means you can sign in with a passkey, without entering a login ID first. The passkey both identifies and authenticates the user.

```json
{
  "identification": "passkey",
  "request_options": {
    "publicKey": {
      "challenge": "2tVbbyG9dJ0KuM1yHlXeah1fZ6grtP4YyOIORYxIzUM",
      "timeout": 300000,
      "rpId": "localhost",
      "userVerification": "preferred",
      "allowCredentials": [],
      "extensions": {
        "uvm": true
      }
    }
  }
}
```

Pass `request_options` to the passkey API, as in [authentication: primary_passkey](#authentication-primary_passkey), and then pass this input

```json
{
  "identification": "passkey",
  "assertion_response": {{ the assertion response }}
}
```

## type: login; action.type: authenticate

When you are in this step, you will see a response like the following if you are performing primary authentication.

```json
{
  "result": {
    "state_token": "authflowstate_X0BJ22Y0P4MB6A98X75AMQ8ADVQC94MK",
    "type": "login",
    "name": "default",
    "action": {
      "type": "authenticate",
      "data": {
        "type": "authentication_data",
        "options": [
          {
            "authentication": "primary_passkey",
            "request_options": {
              "publicKey": {
                "challenge": "3PzOb9VvB54BIdrOC5b88ewjYt1wEOmKbCd0IM8FQSA",
                "timeout": 300000,
                "rpId": "localhost",
                "userVerification": "preferred",
                "allowCredentials": [],
                "extensions": {
                  "uvm": true
                }
              }
            }
          },
          {
            "authentication": "primary_oob_otp_email",
            "otp_form": "code",
            "masked_display_name": "loui*****@oursky.com",
            "channels": [
              "email"
            ]
          },
          {
            "authentication": "primary_password"
          }
        ],
        "device_token_enabled": false
      }
    }
  }
}
```

Or this response if you are performing secondary authentication.

```json
{
  "result": {
    "state_token": "authflowstate_HYQ33WWMZM2AV91VPQWJE2M0HXWT02AK",
    "type": "login",
    "name": "default",
    "action": {
      "type": "authenticate",
      "data": {
        "type": "authentication_data",
        "options": [
          {
            "authentication": "secondary_totp"
          },
          {
            "authentication": "secondary_password"
          },
          {
            "authentication": "recovery_code"
          }
        ],
        "device_token_enabled": true
      }
    }
  }
}
```

### Bot protection

Each option may contain the key `bot_protection`.

If this key is present, then bot protection is enabled.

See [Bot protection](#bot-protection) for details.

### authentication: primary_password

The presence of this means you can sign in with primary password.

```json
{
  "authentication": "primary_password"
}
```

The corresponding input is

```json
{
  "authentication": "primary_password",
  "password": "12345678"
}
```

### authentication: primary_oob_otp_email

The presence of this means you can sign in by receiving a OOB OTP via email.

```json
{
  "authentication": "primary_oob_otp_email",
  "otp_form": "code",
  "masked_display_name": "john****@example.com",
  "channels": ["email"]
}
```

To reference this authentication, use its index in `options` array.
`otp_form` tells you what kind of OTP will be sent. `masked_display_name` tells you what email address the OTP will be sent to. `channels` tells you the available channels you must choose from.

The corresponding input is

```json
{
  "authentication": "primary_oob_otp_email",
  "index": 1,
  "channel": "email"
}
```

After passing the input, you **WILL** enter a state where you need to verify the OTP. [type: signup; action.type: verify](#type-signup-actiontype-verify). If `otp_form` is `link`, see [Login link](#login-link) instead.

### authentication: primary_oob_otp_sms

The presence of this means you can sign in by receiving a OOB OTP via phone number.

```json
{
  "authentication": "primary_oob_otp_sms",
  "otp_form": "code",
  "masked_display_name": "+8529876****",
  "channels": ["sms", "whatsapp"]
}
```

To reference this authentication, use its index in `options` array.
`otp_form` tells you what kind of OTP will be sent. `masked_display_name` tells you what phone number the OTP will be sent to. `channels` tells you the available channels you must choose from.

The corresponding input is

```json
{
  "authentication": "primary_oob_otp_sms",
  "index": 2,
  "channel": "sms"
}
```

After passing the input, you **WILL** enter a state where you need to verify the OTP. [type: signup; action.type: verify](#type-signup-actiontype-verify)

### authentication: primary_passkey

The presence of this means you can sign in with passkey.

```json
{
  "authentication": "primary_passkey",
  "request_options": {
    "publicKey": {
      "challenge": "2tVbbyG9dJ0KuM1yHlXeah1fZ6grtP4YyOIORYxIzUM",
      "timeout": 300000,
      "rpId": "localhost",
      "userVerification": "preferred",
      "allowCredentials": [
        {
          "type": "public-key",
          "id": "dFcL6B0cTujk-mONTRqsP4TXVrLWWvzWfa7oG_b36T8"
        }
      ],
      "extensions": {
        "uvm": true
      }
    }
  }
}
```

To use passkey, you need to run some javascript

```jsx
function b64ToUint6(nChr) {
  return nChr > 64 && nChr < 91
    ? nChr - 65
    : nChr > 96 && nChr < 123
    ? nChr - 71
    : nChr > 47 && nChr < 58
    ? nChr + 4
    : nChr === 43
    ? 62
    : nChr === 47
    ? 63
    : 0;
}

function base64DecToArr(sBase64, nBlocksSize) {
  var sB64Enc = sBase64.replace(/[^A-Za-z0-9\\+\\/]/g, ""),
    nInLen = sB64Enc.length,
    nOutLen = nBlocksSize
      ? Math.ceil(((nInLen * 3 + 1) >> 2) / nBlocksSize) * nBlocksSize
      : (nInLen * 3 + 1) >> 2,
    taBytes = new Uint8Array(nOutLen);

  for (
    var nMod3, nMod4, nUint24 = 0, nOutIdx = 0, nInIdx = 0;
    nInIdx < nInLen;
    nInIdx++
  ) {
    nMod4 = nInIdx & 3;
    nUint24 |= b64ToUint6(sB64Enc.charCodeAt(nInIdx)) << (6 * (3 - nMod4));
    if (nMod4 === 3 || nInLen - nInIdx === 1) {
      for (nMod3 = 0; nMod3 < 3 && nOutIdx < nOutLen; nMod3++, nOutIdx++) {
        taBytes[nOutIdx] = (nUint24 >>> ((16 >>> nMod3) & 24)) & 255;
      }
      nUint24 = 0;
    }
  }

  return taBytes;
}

function uint6ToB64(nUint6) {
  return nUint6 < 26
    ? nUint6 + 65
    : nUint6 < 52
    ? nUint6 + 71
    : nUint6 < 62
    ? nUint6 - 4
    : nUint6 === 62
    ? 43
    : nUint6 === 63
    ? 47
    : 65;
}

function base64EncArr(aBytes) {
  var nMod3 = 2,
    sB64Enc = "";

  for (var nLen = aBytes.length, nUint24 = 0, nIdx = 0; nIdx < nLen; nIdx++) {
    nMod3 = nIdx % 3;
    if (nIdx > 0 && ((nIdx * 4) / 3) % 76 === 0) {
      sB64Enc += "\\r\\n";
    }
    nUint24 |= aBytes[nIdx] << ((16 >>> nMod3) & 24);
    if (nMod3 === 2 || aBytes.length - nIdx === 1) {
      sB64Enc += String.fromCodePoint(
        uint6ToB64((nUint24 >>> 18) & 63),
        uint6ToB64((nUint24 >>> 12) & 63),
        uint6ToB64((nUint24 >>> 6) & 63),
        uint6ToB64(nUint24 & 63),
      );
      nUint24 = 0;
    }
  }

  return (
    sB64Enc.substr(0, sB64Enc.length - 2 + nMod3) +
    (nMod3 === 2 ? "" : nMod3 === 1 ? "=" : "==")
  );
}

function base64URLToBase64(base64url) {
  let base64 = base64url.replace(/-/g, "+").replace(/_/g, "/");
  if (base64.length % 4 !== 0) {
    const count = 4 - (base64.length % 4);
    base64 += "=".repeat(count);
  }
  return base64;
}

function base64ToBase64URL(base64) {
  return base64.replace(/\\+/g, "-").replace(/\\//g, "_").replace(/=/g, "");
}

function trimNewline(str) {
  return str.replace(/\\r/g, "").replace(/\\n/g, "");
}

function deserializeRequestOptions(requestOptions) {
  const base64URLChallenge = requestOptions.publicKey.challenge;
  const challenge = base64DecToArr(base64URLToBase64(base64URLChallenge));
  requestOptions.publicKey.challenge = challenge;
  if (requestOptions.publicKey.allowCredentials) {
    for (const c of requestOptions.publicKey.allowCredentials) {
      c.id = base64DecToArr(base64URLToBase64(c.id));
    }
  }
  return requestOptions;
}

function serializeAssertionResponse(credential) {
  const response = credential.response;
  const authenticatorData = trimNewline(
    base64ToBase64URL(base64EncArr(new Uint8Array(response.authenticatorData))),
  );
  const clientDataJSON = trimNewline(
    base64ToBase64URL(base64EncArr(new Uint8Array(response.clientDataJSON))),
  );
  const signature = trimNewline(
    base64ToBase64URL(base64EncArr(new Uint8Array(response.signature))),
  );
  const userHandle =
    response.userHandle == null
      ? undefined
      : trimNewline(
          base64ToBase64URL(base64EncArr(new Uint8Array(response.userHandle))),
        );
  const clientExtensionResults = credential.getClientExtensionResults();
  return {
    id: credential.id,
    rawId: credential.id,
    type: credential.type,
    response: {
      authenticatorData,
      clientDataJSON,
      signature,
      userHandle,
    },
    clientExtensionResults,
  };
}

async function main(options) {
  options = deserializeRequestOptions(options);
  const rawResponse = await window.navigator.credentials.get(options);
  if (rawResponse instanceof PublicKeyCredential) {
    const response = serializeAssertionResponse(rawResponse);
    return response
  }
}
```

Pass `request_options` to `main`, and then pass this input

```json
{
  "assertion_response": {{ resolved return value of main }}
}
```

### authentication: secondary_password

The presence of this means you can sign in with secondary password.

```json
{
  "authentication": "secondary_password"
}
```

The corresponding input is

```json
{
  "authentication": "secondary_password",
  "password": "12345678"
}
```

### authentication: secondary_oob_otp_email

The presence of this means you can sign in by receiving a OOB OTP via email.

```json
{
  "authentication": "secondary_oob_otp_email",
  "otp_form": "code",
  "masked_display_name": "john****@example.com",
  "channels": ["email"]
}
```

To reference this authentication, use its index in `options` array.

The corresponding input is

```json
{
  "authentication": "secondary_oob_otp_email",
  "index": 1,
  "channel": "email"
}
```

After passing the input, you **WILL** enter a state where you need to verify the OTP. [type: signup; action.type: verify](#type-signup-actiontype-verify). If `otp_form` is `link`, see [Login link](#login-link) instead.

### authentication: secondary_oob_otp_sms

The presence of this means you can sign in by receiving a OOB OTP via phone number.

```json
{
  "authentication": "secondary_oob_otp_sms",
  "otp_form": "code",
  "masked_display_name": "+8529876****",
  "channels": ["sms", "whatsapp"]
}
```

To reference this authentication, use its index in `options` array.

The corresponding input is

```json
{
  "authentication": "secondary_oob_otp_sms",
  "index": 2,
  "channel": "sms"
}
```

After passing the input, you **WILL** enter a state where you need to verify the OTP. [type: signup; action.type: verify](#type-signup-actiontype-verify)

### authentication: secondary_totp

The presence of this means you can sign in with TOTP.

```json
{
  "authentication": "secondary_totp"
}
```

The corresponding input is

```json
{
  "authentication": "secondary_totp",
  "code": "000000"
}
```

## type: login; action.type: change_password

When you are in this step, you will see a response like the following

```json
{
  "result": {
    "state_token": "authflowstate_blahblahblah",
    "type": "login",
    "name": "default",
    "action": {
      "type": "change_password",
      "data": {
        "type": "new_password_data",
        "password_policy": {
          "minimum_length": 8,
          "alphabet_required": true,
          "digit_required": true
        }
      }
    }
  }
}
```

The end-user is forced to change their password because their current password does not meet the password policy.

The corresponding input is

```json
{
  "new_password": "a.new.password.that.meet.the.password.policy"
}
```

## type: login; action.type: prompt_create_passkey

See [type: signup; action.type: prompt_create_passkey](#type-signup-actiontype-prompt_create_passkey). They are the same except that `type` is `login`.

## type: login; action.type: fill_form

See [type: signup; action.type: fill_form](#type-signup-actiontype-fill_form). They are the same except that `type` is `login`.

## type: signup_login; action.type: identify

See [type: signup; action.type: identify](#type-signup-actiontype-identify). They are the same except that `type` is `signup_login`, and options have no [form](#form-in-identification-options).

`select_account` is also available here — see [identification: select_account](#identification-select_account).

## type: account_recovery; action.type: identify

When you are in this step of this flow, you will see a response like the following.

```json
{
  "result": {
    "state_token": "authflowstate_5R6NM7HGGKV64538R0QEGY9RQBDM4PZD",
    "type": "signup",
    "name": "default",
    "action": {
      "type": "identify",
      "data": {
        "type": "account_recovery_identification_data",
        "options": [
          {
            "identification": "email"
          },
          {
            "identification": "phone"
          }
        ]
      }
    }
  }
}
```

### Bot protection

Each option may contain the key `bot_protection`.

If this key is present, then bot protection is enabled.

See [Bot protection](#bot-protection) for details.

### identification: email

The presence of this means you can receive an account recovery code with an email address.

```json
{
  "identification": "email"
}
```

The corresponding input is

```json
{
  "identification": "email",
  "login_id": "johndoe@example.com"
}
```

### identification: phone

The presence of this means you can receive an account recovery code with a phone number.

```json
{
  "identification": "phone"
}
```

The corresponding input is

```json
{
  "identification": "phone",
  "login_id": "+85298765432"
}
```

Note that the phone number **MUST BE** in **E.164** format without any separators nor spaces.

## type: account_recovery; action.type: select_destination

When you are in this step of this flow, you will see a response like the following.

```json
{
  "result": {
    "state_token": "authflowstate_5R6NM7HGGKV64538R0QEGY9RQBDM4PZD",
    "type": "signup",
    "name": "default",
    "action": {
      "type": "select_destination",
      "data": {
        "type": "account_recovery_select_destination_data",
        "options": [
          {
            "masked_display_name": "+8529876****",
            "channel": "sms",
            "otp_form": "code"
          },
          {
            "masked_display_name": "+8529876****",
            "channel": "whatsapp",
            "otp_form": "code"
          },
          {
            "masked_display_name": "john****@example.com",
            "channel": "email",
            "otp_form": "link"
          }
        ]
      }
    }
  }
}
```

It is asking where to deliver the account recovery code.

`otp_form` can be `code` or `link`. `code` is a 6-digit otp code, and `link` is a long code which is attached to a link.

`channel` is the channel to receiving the account recovery code. Current supported channels are `sms`, `whatsapp` and `email`.

You pass the following input to indicate your choice:

```json
{
  "index": 0
}
```

`index` is the index of the option in `options` array. For `0`, it sends an sms with a 6-digit account recovery code to `+8529876****`.

## type: account_recovery; action.type: verify_account_recovery_code

When you are in this step of this flow, you will see a response like the following.

```json
{
  "result": {
    "state_token": "authflowstate_5R6NM7HGGKV64538R0QEGY9RQBDM4PZD",
    "type": "signup",
    "name": "default",
    "action": {
      "type": "verify_account_recovery_code",
      "data": {
        "type": "account_recovery_verify_code_data",
        "masked_display_name": "+8529876****",
        "channel": "sms",
        "otp_form": "code",
        "code_length": 6,
        "can_resend_at": "1970-01-01T08:00:00+08:00",
        "failed_attempt_rate_limit_exceeded": false
      }
    }
  }
}
```

In previous steps, you should have selected the destination to receive the account recovery code. You should get the code in your selected destination, such as your mailbox, and pass it with the following input:

```jsonc
{
  "account_recovery_code": "123456" // Put your account recovery code here
}
```

```jsonc
{
  "account_recovery_code": "M6CGA4WV6M9XTXNWFYFHRQDWF6VFR7K4" // OR the code in the link.
}
```

The link opens the `account_recovery` page of your Custom UI when one is set, with the code in the `code` query parameter. See [Custom UI](./custom-ui.md#pages).

Note that `state_token` can be omitted in this step, if and only if your selected destination have `otp_form=link`. Using only the `account_recovery_code` is enough for proceeding to the next step in this case:

```jsonc
// POST /api/v1/authentication_flows/states/input
// Content-Type: application/json
{
  "input": {
    "account_recovery_code": "M6CGA4WV6M9XTXNWFYFHRQDWF6VFR7K4"
  }
}
```

## type: account_recovery; action.type: reset_password

When you are in this step of this flow, you will see a response like the following.

```json
{
  "result": {
    "state_token": "authflowstate_5R6NM7HGGKV64538R0QEGY9RQBDM4PZD",
    "type": "signup",
    "name": "default",
    "action": {
      "type": "reset_password",
      "data": {
        "type": "new_password_data",
        "password_policy": {
          "minimum_length": 8,
          "digit_required": true,
          "history": {
            "enabled": false
          }
        }
      }
    }
  }
}
```

You can reset the password of the user in this step.

The corresponding input is

```json
{
  "new_password": "a.new.password.that.meet.the.password.policy"
}
```

# Reference on action data

This section lists all possible types of data of `result.action.data`.

Developer could identify the data type by checking the type key in `result.action.data.type`. All possible values are listed below:

## identification_data

The data contains identification options.

- `options`: The list of usable identification options.

## authentication_data

The data contains authentication options.

- `options`: The list of usable authentication options.

## oauth_data

The data contains information for initiating an oauth authentication.

- `alias`: The configured alias of the selected oauth provider.
- `oauth_provider_type`: The type of the oauth provider, such as `google`.
- `oauth_authorization_url`: The authorization url of the oauth provider.
- `wechat_app_type`: The wechat app type. Only used when provider is `wechat`.

## account_linking_identification_data

The data contains the existing identities to sign in with, so that the identity just identified is linked to that account.

- `options`: The list of identities. See [type: signup; action.type: identify; data.type: account_linking_identification_data](#type-signup-actiontype-identify-datatype-account_linking_identification_data).

## create_authenticator_data

The data contains options for creating new authenticator.

- `options`: The list of creatable authenticators.

## view_recovery_code_data

The data contains recovery codes of the user.

- `recovery_codes`: The recovery codes of the user.

## fill_form_data

The data describes the fields of a form, so the frontend can render it without knowing where the values are stored.

- `form`: The form to render.
  - `name`: The form's `name`. Absent when the form has none. It is unrelated to `result.name`, the name of the flow. A Custom UI can use it to choose its own title, description, and field labels for the page.
  - `fields`: The fields to render, in order. Each field has:
    - `key`: Identifies the field in the input. A Custom UI can use it to choose its own label for the field. How it is composed for each kind of field is in [Field keys](./user-profile/profile-filling.md#field-keys).
    - `type`: The kind of value and input. See the table below.
    - `required`: Whether the field must be filled to submit the form.
    - `value`: The current value. Absent when there is none.
    - `options`: Present when `type` is `enum`. A list of `{ "value" }`. A Custom UI shows its own label for each value.
    - `suggestions`: Optional. Values to offer for a `string` field; other values are also accepted.
    - `constraints`: Optional. Any of `min_length`, `max_length`, `allowed_characters`, and `pattern` for `string`; `minimum` and `maximum` for `integer` and `number`. A Custom UI shows its own message when `pattern` fails.

| `type` | `value` | Suggested input |
|---|---|---|
| `string` | A string. | A text field. |
| `integer` | An integer. | A number field. |
| `number` | A number. | A number field. |
| `boolean` | `true` or `false`. A required `boolean` must be `true`. | A checkbox. |
| `enum` | One of `options[].value`. | A dropdown. |
| `date` | A `YYYY-MM-DD` string. | A date picker. |
| `email` | An email address. | An email field. |
| `phone_number` | An E.164 phone number. | A phone field. |
| `url` | A URL. | A URL field. |
| `country_code` | An ISO 3166-1 alpha-2 code. | A country dropdown. |
| `timezone` | A tz database name, such as `Asia/Hong_Kong`. | A timezone dropdown. |
| `address` | An object with any of `formatted`, `street_address`, `locality`, `region`, `postal_code`, and `country`, all strings. | A group of text fields. |

## select_oob_otp_channels_data

The data contains usable channels of the oob authenticator, with information of the selected oob authenticator.

- `channels`: The list of usable channels for receiving the OTP.
- `masked_claim_value`: The masked phone number or email address that is going to recieve the OTP.

## verify_oob_otp_data

The data contains information about the otp verification step.

- `channel`: The selected channel.
- `otp_form`: The otp form. `code` for a 6-digit otp code, or `link` for a long otp embedded in a link.
- `websocket_url`: The websocket url for listening to the change of the otp verification status.
- `masked_claim_value`: The masked phone number or email address that is going to recieve the OTP.
- `code_length`: The length of the sent code.
- `can_resend_at`: A timestamp. Resend can be triggered after this timestamp.
- `can_check`: Used when otp_form is `link` only. If `true`, the link has been approved and you can pass `{"check": true}`. See [Login link](#login-link).
- `failed_attempt_rate_limit_exceeded`: If `true`, the maximum number of fail attempt has been exceeded, therefore the OTP becomes invalid. You should request for a new OTP.

## create_passkey_data

The data contains information used for creating passkey.

- `creation_options`: The options used to create the passkey in the browser.

## create_totp_data

The data contains information of the totp.

- `secret`: The totp secret.
- `otpauth_uri`: The uri for constructing a QR code image, which can be read by authenticator apps.

## new_password_data

The data contains requirements of the new password.

- `password_policy`: The password policy requirements.

## account_recovery_identification_data

The data contains identification options for triggering account recovery flow.

- `options`: The list of usable identification options.

## account_recovery_select_destination_data

The data contains options of destinations for receiving the account recovery code.

- `options`: The list of destinations, such as phone number and emails, with the corresponding channel.

## account_recovery_verify_code_data

The data contains information about the account recovery code verification step.

- `channel`: The selected channel.
- `otp_form`: The otp form. `code` for a 6-digit otp code, or `link` for a long otp embedded in a link.
- `masked_display_name`: The masked phone number or email address that is going to recieve the code.
- `code_length`: The length of the sent code.
- `can_resend_at`: A timestamp. Resend can be triggered after this timestamp.
- `failed_attempt_rate_limit_exceeded`: If `true`, the maximum number of fail attempt has been exceeded, therefore the code becomes invalid. You should request for a new code.
