# UI

The UI creates new users and authenticates existing ones. The user can manage their account in the settings page.

  * [Theming](#theming)
  * [The phone input widget](#the-phone-input-widget)
  * [frame-ancestors](#frame-ancestors)
  * [The login page](#the-login-page)
  * [The enter password page](#the-enter-password-page)
  * [The signup page](#the-signup-page)
  * [The create password page](#the-create-password-page)
  * [The forgot password page](#the-forgot-password-page)
  * [The reset password page](#the-reset-password-page)
  * [The OOB OTP page](#the-oob-otp-page)
  * [The identity page](#the-identity-page)
  * [The biometric page](#the-biometric-page)

## Theming

The developer can provide a CSS stylesheet to customize the theme of the UI. Or they override the templates with their own ones.

## The phone input widget

The developer can customize the list of country calling codes and default country calling code of the phone input widget via configuration. By default, the list includes all country calling codes globally. The default value is the first one in the list.

## frame-ancestors

The `frame-ancestors` directive of the HTTP header `Content-Security-Policy:` is derived from the `redirect_uris` of all clients. If the `redirect_uri` is of scheme `https`, the host is added to frame-ancestors. If the `redirect_uri` is `http` and the host is loopback address, or the domain ends with `.localhost`, the host is also added to frame-ancestors.

## The login page

The login page authenticates the user. It lists out the configured IdPs. It shows a text field for login ID. The login ID field is either a plain text input or phone number input, depending on the type of the first login ID key. Link to the forgot password page is shown if Password Authenticator is enabled.

```
|---------------------------|
| Login with Google         |
|---------------------------|
| Login with Facebook       |
|---------------------------|

              Or

|--------------------------------------|  |----------|
| Enter in your email or username here |  | Continue |
|--------------------------------------|  |----------|

Login with a phone number instead.
Forgot password?
```

The IdP buttons start a `signup_login` flow, so an unknown IdP user signs up. When public signup is disabled, every option on the login page uses the `login` flow instead, including the IdP buttons and LDAP. An unknown IdP user is then linked to an existing user, as described in [Account Linking in Login Flow](./account-linking.md#account-linking-in-login-flow), or told that the account cannot be found. When public signup is disabled, a message that an account cannot be found does not offer to sign up.

After the user is identified, the UI takes the first option of the `authenticate` step by default. If the user has a passkey, the UI takes the `primary_passkey` option instead and prompts for the passkey. The same applies to the `authenticate` step of reauthentication. The other options are still shown as alternatives. This is a UI choice only: the Authentication Flow API returns the options in the same order as before.

## The enter password page

The enter password page displays a visibility toggleable password field.

```
|-----------------------|  |----------|
| Enter a password here |  | Continue |
|-----------------------|  |----------|
```

## The signup page

The signup page creates new user. It looks like the login page. It displays the first login ID key by default. Other login ID keys are available to choose from.

```
Sign up with email
|--------------------------|  |----------|
| Enter in your email here |  | Continue |
|--------------------------|  |----------|

Sign up with phone instead.
Sign up with username instead.
```

## The create password page

The create password page displays a visibility toggleable password field with password requirements.

```
|------------------------|  |----------|
| Create a password here |  | Continue |
|------------------------|  |----------|

- [ ] At least one digit
- [ ] At least one uppercase English character
- [ ] At least one lowercase English character
- [ ] At least one symbols ~`!@#$%^&*()-_=+[{]}\|;:'",<.>/?
- [ ] At least 8 characters long
```

## The forgot password page

The forgot password page displays an email text field. When the user entered a valid Email Login ID, a reset password link to sent to that email address.

## The reset password page

The reset password page looks like the create password page.

## The OOB OTP page

The OOB OTP page lets the user to input OOB OTP. A resend button with cool-down is shown as well.

## The identity page

The identity page lists out the candidates of identity and the status.

```
|---------------------------------------|
| Google                        Connect |
|---------------------------------------|
| Email                                 |
| user@example.com               Change |
|---------------------------------------|
| Phone                             Add |
|---------------------------------------|
```

## The biometric page

The biometric page lists out the biometric identities.
This page is accessible from the settings page.
By default, this page is hidden, and it can toggled to become visible via a configuration.

```
|---------------------------------------|
| iPhone 12 Mini                 Remove |
| Created at 2021-03-01                 |
|---------------------------------------|
| iPhone 12 Pro                  Remove |
| Created at 2021-04-01                 |
|---------------------------------------|
```
