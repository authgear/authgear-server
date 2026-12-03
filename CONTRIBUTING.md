* [Contributing guide](#contributing-guide)
  * [Install dependencies](#install-dependencies)
    * [Install dependencies with asdf and homebrew](#install-dependencies-with-asdf-and-homebrew)
    * [Install dependencies with Nix Flakes](#install-dependencies-with-nix-flakes)
  * [Quick setup](#quick-setup)
  * [Set up environment](#set-up-environment)
  * [Set up the database](#set-up-the-database)
  * [Set up MinIO](#set-up-minio)
  * [Run](#run)
  * [Create an account for yourselves and grant you access to the portal](#create-an-account-for-yourselves-and-grant-you-access-to-the-portal)
  * [Known issues](#known-issues)
    * [Known issues on portal](#known-issues-on-portal)
  * [Comment tags](#comment-tags)
  * [Common tasks](#common-tasks)
    * [How to create a new database migration?](#how-to-create-a-new-database-migration)
    * [Set up HTTPS to develop some specific features](#set-up-https-to-develop-some-specific-features)
    * [Create release tag for a deployment](#create-release-tag-for-a-deployment)
    * [Keep dependencies up\-to\-date](#keep-dependencies-up-to-date)
  * [Generate translation](#generate-translation)
  * [Set up LDAP for local development](#set-up-ldap-for-local-development)
    * [Create a LDAP user](#create-a-ldap-user)
    * [Configure Authgear](#configure-authgear)
    * [Start with the profile ldap](#start-with-the-profile-ldap)
  * [Switching between sessionType=refresh\_token and sessionType=cookie](#switching-between-sessiontyperefresh_token-and-sessiontypecookie)
  * [Switch to Database config source](#switch-to-database-config-source)
* [Storybooks](#storybooks)
* [Agentic coding](#agentic-coding)
  * [Always prompts](#always-prompts)
  * [Manual prompts](#manual-prompts)
* [Logging](#logging)

# Contributing guide

This guide teaches you to run Authgear locally for development purpose.
It also covers some common development tasks.

## Install dependencies

### Install dependencies with asdf and homebrew

This project supports asdf, and there is a .tool-versions file at the project root.

1. Install asdf

   Follow the official getting started guide for installation:
   https://asdf-vm.com/guide/getting-started.html

2. Run the following to install all dependencies in .tool-versions

   ```sh
   asdf plugin add golang https://github.com/asdf-community/asdf-golang.git
   asdf plugin add nodejs https://github.com/asdf-vm/asdf-nodejs.git
   asdf plugin add python
   asdf install
   ```

   You can verify the active Go binary with:

   ```sh
   which go
   go version
   ```

   The output of `which go` should point to the asdf shims directory (e.g. `~/.asdf/shims/go`), and `go version` should report `go1.26.11` (matching `.tool-versions`).
   If the output is different, check the asdf installation guide to ensure the shims are on your `PATH`.

3. On macOS, install required command-line tools

   a. Install GNU Make.
   The `make` version bundled with macOS is too old. GNU Make 4+ is required.

   ```sh
   brew install make
   ```

   Homebrew usually installs GNU Make as `gmake`.
   If you want `make` to resolve to the Homebrew version as well, add the following to your shell startup script:

   ```sh
   export PATH="$(brew --prefix make)/libexec/gnubin:$PATH"
   ```

   b. Install `coreutils`.
   `basenc` is required later in this guide, and it is provided by `coreutils`.

   ```sh
   brew install coreutils
   ```

   c. Install `pkg-config`.

   ```sh
   brew install pkg-config
   ```

4. Install icu4c

   ```sh
   brew install icu4c
   ```

   icu4c installed by brew is not globally visible by default, so you have to ensure your shell has the following in effect

   ```sh
   export PKG_CONFIG_PATH="$(brew --prefix)/opt/icu4c/lib/pkgconfig"
   ```

   To avoid doing the above every time you open a new shell, you may want to add it to your shell initialization script such as `~/.profile`, `~/.bash_profile`, etc.

5. Install libvips

   ```sh
   brew install vips
   ```

   libvips on macOS requires `-Xpreprocessor` to build.
   Run the following to tell Cgo.

   ```sh
   export CGO_CFLAGS_ALLOW="-Xpreprocessor"
   ```

6. Install libmagic

   ```sh
   brew install libmagic
   ```

   Run the following to tell Cgo where to find libmagic.
   Preferably you add it to your shell startup script.

   ```sh
   export CGO_CFLAGS="-I$(brew --prefix)/include"
   export CGO_LDFLAGS="-L$(brew --prefix)/lib"
   ```

7. Run `make vendor`.

### Install dependencies with Nix Flakes

This project supports Nix Flakes.
If you are not a Nix user, please see the above section instead.

1. Make a shell with dependencies installed.

You can either run

```sh
nix develop
```

Or if you are also a direnv and nix-direnv user, you can place a `.envrc` at the project
with the following content

```
# shellcheck shell=bash
if ! has nix_direnv_version || ! nix_direnv_version 3.0.6; then
  source_url "https://raw.githubusercontent.com/nix-community/nix-direnv/3.0.6/direnvrc" "sha256-RYcUJaRMf8oF5LznDrlCXbkOQrywm0HDv1VjYGaJGdM="
fi
use flake
```

2. Run `make build-frontend`.

## Quick setup

Once dependencies are installed, the fastest way to get a working local environment is:

```sh
make setup
```

`make setup` runs `make vendor` followed by `./scripts/sh/setup-dev.sh`, an idempotent one-shot script (safe to re-run) that:

1. Copies `.env.example` → `.env` (if `.env` does not exist).
2. Starts the container services it needs (`postgres16`, `pgbouncer`, `redis`, `minio`).
3. Generates `./var/authgear.yaml` and `./var/authgear.secrets.yaml` via `cmd/authgear init`.
4. Runs all database migrations (authgear, audit, images, search, portal).
5. Creates the portal config-source row.
6. Registers `localhost` as a custom domain for the `accounts` app.
7. Creates the MinIO buckets (`images`, `userexport`).
8. Creates a bootstrap admin account and grants it `owner` on the `accounts` app.

**Prerequisites:** `docker` (or `podman`) and `jq` on your `PATH`. If `docker` is not found the script auto-detects `podman`; override with `COMPOSE_CMD="podman compose" make setup`.

The bootstrap account defaults to `user@example.com` / `password`. Override with:

```sh
ADMIN_EMAIL=dev@example.com ADMIN_PASSWORD=s3cr3t make setup
```

When it finishes, jump straight to [Run](#run). The sections below ([Set up environment](#set-up-environment), [Set up the database](#set-up-the-database), [Set up MinIO](#set-up-minio), [Create an account…](#create-an-account-for-yourselves-and-grant-you-access-to-the-portal)) are the manual equivalent of what `make setup` does — follow them only if you need to understand or customize a step.

## Set up environment

> If you ran `make setup`, this is already done — skip to [Run](#run).

1. Set up environment variables

   ```sh
   cp .env.example .env
   ```

2. Generate config files

   ```sh
   go run ./cmd/authgear init \
     --interactive false \
     --output-folder ./var \
     --purpose portal \
     --app-id accounts \
     --public-origin 'http://localhost:3100' \
     --portal-origin 'http://localhost:8000' \
     --portal-client-id portal \
     --siteadmin-client-id siteadmin \
     --siteadmin-redirect-uri 'http://localhost:8101/oauth2-redirect.html' \
     --siteadmin-post-logout-redirect-uri 'http://localhost:8101' \
     --phone-otp-mode sms \
     --disable-email-verification true \
     --search-implementation postgresql
   ```

   You need to make changes according to the example shown above.

   `authgear.yaml` must contain the following contents for the portal to work.

   ```yaml
   oauth:
     clients:
     - client_id: portal
       issue_jwt_access_token: true
       name: Portal
       redirect_uris:
       # See nginx.conf for the difference between 8000, 8001, 8010, and 8011
       - "http://localhost:8000/oauth-redirect"
       - "http://localhost:8001/oauth-redirect"
       - "http://localhost:8010/oauth-redirect"
       - "http://localhost:8011/oauth-redirect"
       # This redirect URI is used by the iOS and Android demo app.
       - "com.authgear.example://host/path"
       # This redirect URI is used by the React Native demo app.
       - "com.authgear.example.rn://host/path"
       # This redirect URI is used by the Flutter demo app.
       - com.authgear.exampleapp.flutter://host/path
       # This redirect URI is used by the Xamarin demo app.
       - com.authgear.exampleapp.xamarin://host/path
       post_logout_redirect_uris:
       # This redirect URI is used by the portal development server.
       - "http://localhost:8000/"
       # This redirect URI is used by the portal production build.
       - "http://localhost:8010/"
       x_application_type: traditional_webapp
     - client_id: siteadmin
       issue_jwt_access_token: true
       name: Site Admin
       post_logout_redirect_uris:
       - "http://localhost:8101"
       redirect_uris:
       - "http://localhost:8101/oauth2-redirect.html"
       x_application_type: spa
   ```

3. Hostnames

   The default local configuration uses plain `localhost`:

   - `localhost:8000` to access the portal.
   - `localhost:3100` to access the main server.

   Because `localhost` always resolves to `127.0.0.1`, no `/etc/hosts` editing or `dnsmasq` is required.

## Set up the database

1. Start the database

   ```sh
   docker compose build postgres16
   docker compose up -d postgres16 pgbouncer
   ```

2. Apply migrations

   ```sh
   go run ./cmd/authgear database migrate up
   go run ./cmd/authgear audit database migrate up
   go run ./cmd/authgear images database migrate up
   go run ./cmd/authgear search database migrate up
   go run ./cmd/portal database migrate up
   ```

3. Create the initial portal app config source in the database

   Run this after `go run ./cmd/authgear init ...` has generated `./var`.

   ```sh
   go run ./cmd/portal internal configsource create ./var
   ```

4. Register the portal MCP server's resource and enable CIMD. Safe to re-run.

   ```sh
   go run ./cmd/portal internal mcp setup --portal-origin http://localhost:8000
   ```


## Set up MinIO

```sh
docker compose up -d minio
docker compose exec -it minio bash

# Inside the container
mc alias set local http://localhost:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD"
# Create a bucket named "images"
mc mb local/images
# Create a bucket named "userexport"
mc mb local/userexport
```

## Run

1. In case you have made changes to authui, you run `make authui` to re-build the assets, or run `make authui-dev` to start the development server (Hot Reload/Hot Module Replacement supported).
2. In case you have not started the dependencies, run `docker compose up -d`.
3. Run `make start` to run the main server.
4. Run `make start-portal` to run the portal server.
5. `cd portal; npm start` to run the portal frontend.

## Create an account for yourselves and grant you access to the portal

> If you ran `make setup`, the bootstrap account is already created and made owner of `accounts` — skip this section.

1. Create an account

   The following command assumes everything is running, as it invokes the Admin API server to create an account!

   ```sh
   go run ./cmd/authgear internal admin-api invoke \
     --app-id accounts \
     --endpoint "http://localhost:3002" \
     --host "localhost:3100" \
     --query '
       mutation createUser($email: String!, $password: String!) {
         createUser(input: {
           definition: {
             loginID: {
               key: "email"
               value: $email
             }
           }
           password: $password
         }) {
           user {
             id
           }
         }
       }
     ' \
     --variables-json "$(jq -cn --arg email "user@example.com" --arg password "password" '{email: $email, password: $password}')" | tee ./query_output
   ```

2. Make the account the owner of `accounts`

   ```sh
   decoded_node_id="$(jq <./query_output --raw-output '.data.createUser.user.id' | basenc --base64url --decode)"
   raw_id="${decoded_node_id#User:}"
   go run ./cmd/portal internal collaborator add \
      --app-id accounts \
      --user-id "$raw_id" \
      --role owner
   ```

3. Now you can navigate to your project in the [portal](http://localhost:8000)

## Known issues

cert-manager@v1.7.3 has transitive dependency problem.

When intl-tel-input is >= 21, it switched to use CSS variables. https://github.com/jackocnr/intl-tel-input/releases/tag/v21.0.0
The problem is that it uses `--custom-var: url("../some-path");`, which is rejected by Parcel https://github.com/parcel-bundler/parcel/blob/v2.10.2/packages/transformers/css/src/CSSTransformer.js#L135

When intl-tel-input is >= 20, the behavior of initialCountry. It no longer supports selecting the first country in its own sorted list of countries when we pass `initialCountry=""`.

When intl-tel-input is >= 19, isPossibleNumber is removed. isValidNumber becomes isPossibleNumber. isValidNumberPrecise is the old isValidNumber.

So the highest version of intl-tel-input is 18.

### Known issues on portaligraphql

I tried to update to graphiql to v5 on 2025-11-21, but it has UI glitches and the CTRL+SPACE autocomplete no longer works.

On the other hand, the newly built bundle contains `{{` that confuses Go `html/template`.
This issue can be worked around by using simple string replacement, instead of `html/template`.
When we do that, we should change `{{ $.CSPNONCE }}` to something like `@@CSPNONCE@@` so that the reader will not be confused `html/template` is being used.

### Known issues on portal

NPM has an outstanding issue related to optional native dependencies.
https://github.com/npm/cli/issues/4828
The issue will happen if the following conditions hold:
- The package.json, package-lock.json and node\_modules are in correct state. node\_modules only contain macOS arm dependencies.
- We update the version of parcel and run npm install to update package-lock.json
- package-lock.json becomes invalid.
- npm ci becomes broken on non macOS arm machines
So whenever we want to update dependencies, we first delete node\_modules and package-lock.json.
Then npm install will generate a correct package-lock.json.

Docker Desktop on Mac has [an issue](https://github.com/docker/for-mac/issues/5812#issuecomment-874532024) that would lead to an unresponsive reverse proxy.
One of the comment says enabling "Use the new Virtualization framework" would help.
After >5000 requests to the portal, "upstream timed out" errors will begin to pop up.
If enabling "Use the new Virtualization framework" did not help, you can restart Docker Desktop on Mac as a workaround.

[Radix Icons] https://www.radix-ui.com/icons can only be imported in code, and no fonts is available. Currently, vite will select a most suitable chunk to bundle the icons.

## Comment tags

- `FIXME`: Should be fixed as soon as possible
- `TODO`: Should be done when someone really needs it.
- `OPTIMIZE`: Should be done when it really becomes a performance issue.
- `SECURITY`: Known potential security issue.

## Common tasks

### How to create a new database migration?

```sh
go run ./cmd/authgear database migrate new my_new_migration
```

### Set up HTTPS to develop some specific features

Usually you can use `localhost` to bypass the requirement of HTTPS.
In case you are developing a feature that does not allow you to do so,
You can use [mkcert](https://github.com/FiloSottile/mkcert).

```sh
# Install mkcert
brew install mkcert
# Install the root CA into Keychain Access.
mkcert -install
# Generate the TLS certificate
make mkcert
# Uncomment the TLS config in nginx.confg to enable TLS, restart nginx to apply the change.
```

Update `public_origin` in `var/authgear.yaml` to your local https domain.

### Create release tag for a deployment

```sh
# Create release tag when deploying to staging or production
# For staging, prefix the tag with `staging-`. e.g. staging-2021-05-06.0
# For production, no prefix is needed. e.g 2021-05-06.0
# If there are more than 1 release in the same day, increment the last number by 1
git tag -a YYYY-MM-DD.0

# Show the logs summary
make logs-summary A=<previous tag> B=<current tag>
```

### Keep dependencies up-to-date

Various files in this project have versioned dependencies.

- [The go directive in go.mod](./go.mod)
- [The dependencies listed in go.mod](./go.mod)
- [The tool versions listed in .tool-versions](./.tool-versions)
- [The version of golangci-lint in Makefile](./Makefile)
- [The versions appearing in ./github/workflows/ci.yaml](./github/workflows/ci.yaml)
- [The FROM directives in ./cmd/authgear/Dockerfile](./cmd/authgear/Dockerfile)
- [The FROM directives in ./cmd/portal/Dockerfile](./cmd/portal/Dockerfile)
- [The dependencies in ./authui/package.json](./authui/package.json)
- [The dependencies in ./portal/package.json](./portal/package.json)
- [The dependencies in ./scripts/npm/package.json](./scripts/npm/package.json)
  - Note that you cannot simply upgrade `tzdata` because the version must match that of the server.
  - The server version is documented and enforced in the Dockerfiles during the build process.
  - Visit [https://github.com/rogierschouten/tzdata-generate/releases](https://github.com/rogierschouten/tzdata-generate/releases) to see which `tzdata` version correspond to which server version.
- [The cropperjs type definition in ./authui/src](./authui/src)
- [./pkg/util/geoip/GeoLite2-Country.mmdb](./pkg/util/geoip/GeoLite2-Country.mmdb)
- [GraphiQL](./pkg/util/graphqlutil/graphiql.go)
- [Material Icons](authui/src/authflowv2/icons/material-symbols-outlined.woff2)
  - Download the latest version from https://github.com/google/material-design-icons/tree/master/variablefont
  - Also need to update `.ttf`, `.codepoint` and `.gitcommit`
  - Run `make generate-material-icons` again after update
  - Then run `make authui` for updating the UI
- [Twemoji Mozilla](authui/src/authflowv2/icons/Twemoji.Mozilla.woff2)
  - Download the latest versions from https://github.com/mozilla/twemoji-colr
  - Also need to update `.ttf` and `.gitcommit`
  - Run `make generate-twemoji-icons` again after update

## Generate translation

Scripts are located at `scripts/python/generate_translations.py`.

1. Add translation to your `base_language` `translation.json` file. `base_language` is defaulted as `en`

```diff
# resources/authgear/templates/en/translation.json
     "v2-error-phone-number-format": "Incorrect phone number format.",
+++  "v2-error-new-error": "Translate me"
```

2. Log in to Claude (uses your Claude.ai subscription quota, no API key required)

```bash
claude login
```

3. Generate translations

```bash
make -C scripts/python generate-translations
```

4. You should see

```log
python -m venv venv
...
2024-07-12 16:34:45,060 - INFO - ja | Translation result: {
  "v2-error-new-error": "私を翻訳する",
}
2024-07-12 16:34:45,060 - INFO - ja | Finished translation of chunk 1/1
2024-07-12 16:34:45,068 - INFO - ja | Updated ../../resources/authgear/templates/ja/translation.json with latest keys.
2024-07-12 16:34:45,068 - INFO - ja | Updating ../../resources/authgear/templates/ja/messages/translation.json with latest keys.
2024-07-12 16:34:45,069 - INFO - ja | Found 0 missing keys in ../../resources/authgear/templates/ja/messages/translation.json.
2024-07-12 16:34:45,071 - INFO - ja | Updated ../../resources/authgear/templates/ja/messages/translation.json with latest keys.
2024-07-12 16:34:45,071 - INFO - ja | Finished translation for ja (Japanese)
...
```

## Set up LDAP for local development

An openldap server and phpldapadmin has been set up in docker-compose.yaml for you already.

In case you need to do some LDAP related development, you need

### Create a LDAP user

- Go to http://localhost:18080. This is phpldapadmin
- You should see the login page. You need to sign in with the admin account.
  - The username is the environment variable `LDAP_ADMIN_DN`.
  - The password is the environment variable `LDAP_ADMIN_PASSWORD`.
- And then you need to create a group.
  - You create a group under the tree, indicated by `LDAP_ROOT`.
- And then you need to create a user.
  - You create a user under the tree, indicated by `LDAP_ROOT`. Assign the user to belong to the group you just created.

### Configure Authgear

In `authgear.yaml`, you add

```
authentication:
  identities:
  # Add this.
  - ldap
identity:
  # Add this.
  ldap:
    servers:
    - name: myldap
      url: ldap://localhost:1389
      base_dn: "dc=example,dc=org"
      user_id_attribute_name: "uid"
      search_filter_template: "(uid={{ $.Username }})"
```

In `authgear.secrets.yaml`, you add

```
- data:
    items:
    - name: myldap
      dn: "cn=admin,dc=example,dc=org"
      password: "adminpassword"
  key: ldap
```

### Start with the profile `ldap`

The ldap related services in `docker-compose.yaml` belong to the profile `ldap`.
To start them, you need to add `--profile ldap` to `docker compose up -d`, like

```
docker compose --profile ldap up -d
```

## Switching between sessionType=refresh_token and sessionType=cookie

The default configuration

- Accessing the portal at port 8000 or 8010
- AUTHGEAR_WEB_SDK_SESSION_TYPE in .env.example

assumes sessionType=refresh_token.

In case you need to switch to sessionType=cookie, you

- Use `AUTHGEAR_WEB_SDK_SESSION_TYPE=cookie` in your .env
- Access the portal at port 8001 or 8011

## Switch to Database config source

1. In your `.env` set these values:

```
CONFIG_SOURCE_TYPE=database
CUSTOM_RESOURCE_DIRECTORY=./var
```

2. If you have not already done so during the initial local setup, create a row in `_portal_config_source`:

```sh
go run ./cmd/portal internal configsource create ./var
```

3. Create domains for `accounts`:

```sh
# This allows portal to access the admin api with accounts.localhost
go run ./cmd/portal internal domain create-default --default-domain-suffix ".localhost"
# This allows using localhost:3100
go run ./cmd/portal internal domain create-custom accounts --apex-domain="localhost" --domain="localhost"
```

4. Create a `free2026` plan

This is needed if you want to create new projects.

```sql
INSERT INTO "public"."_portal_plan"("id","name","feature_config","created_at","updated_at")
VALUES
(E'free2026',E'free2026',E'{}',NOW(),NOW());
```

Restart your server, then it should be running with database config source.

# Storybooks


|        |                                                                                                                                                                                                     |
| ------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Portal | [<img src="https://github.com/authgear/authgear-server/actions/workflows/chromatic.yaml/badge.svg?branch=ui-review-pending" />](https://ui-review-pending--67d2b9f5a864651d3793fe7e.chromatic.com/) |

# Agentic coding

Reusable agent instructions live in the skill directories:

- `./.claude/skills/`
- `./.agents/skills/`

Root-level agent guidance lives in `AGENTS.md`.

Add new reusable workflows as skills so both agent entrypoints can use the same instructions.

# Logging

## Goals

- Make production issues diagnosable from logs.
- Avoid noise from non-production issues.
- Keep logs consistent, searchable, and safe (no secrets/PII).
- Prefer structured attributes over string formatting.

## Choosing Severity

Authgear server supports 4 severity levels (`debug`, `info`, `warn`, `error`)

`Debug`

High noise. Use for developer diagnostics that are too noisy for prod by default.

- Debugging information

E.g. Branch decisions, cache hits/misses, detailed timings, payload sizes (not contents)

`Info`

Low noise. Use for normal, expected events in the system.

- Lifecycle events
- Business / domain events
- Successful completion of important operations
- Not every request, only meaningful ones.

E.g. Service started, subscription created.

`Warn`

Something unexpected happened, but the system can continue **without immediate action**.

- Auto-retries happen
- Fallbacks are used
- Inputs are suspicious but not fatal
- Something may become an incident if frequent

E.g. CSRF Forbidden, Rate limit exceeded

`Error`

An operation failed or data integrity might be affected, **action is needed**.

- User request fails (5xx)
- Data may be lost or corrupted
- "This should not happen" situations

E.g. Runtime exception, failed to send email or SMS, config invalid at startup.

## Message Style

- Keep messages short, stable, and human-readable.
- Don’t embed variable data into the message, put it in attributes.

Good:

- `logger.Info("user created", slog.String("user_id", userID), ...)`
- `logger.WithError(err).Error("failed to create user", ...)`

Bad:

- `logger.Info("user created: %s", user.ID)`
- `logger.Error("failed to create user: %s", err)`

## Quick Checklist

- Correct severity (Debug/Info/Warn/Error)
- The message is readable and stable, variable data is in attributes
- No unnecessary noise
  - Avoid high volume Info logs (e.g. per-request)
  - Use Debug for non-production diagnostics
  - Use Error only when action or investigation is required
- No secrets/PII
- No duplicate error logs across layers

## OTel Logs

In local development, logs are sent to a loki instance on `http://localhost:3102`.

You can query the logs using the following command (logcli need to be installed):

```sh
logcli query --addr="http://localhost:3102" \
  '{service_name="authgear"} | app="YOUR_APP"' \
  --since=1h \
  -o jsonl -q
```

This could be useful when you need to verify if the log is properly sent via otlp handler.
