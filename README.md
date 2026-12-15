# stelis
Modern, quick and easy interface for AI.

See [TODO.md](TODO.md) for implementation priorities and the course requirements checklist.

See [Running Stelis](docs/running.md) for startup, logs, shutdown, and database
setup commands. Copy `.env.example` to `.env` and edit it for your environment;
application defaults live in Go, and no YAML configuration is needed.

Run the terminal UI from the project root with `go run ./cmd/tui`.
Use ↑/↓ or W/S to move, Enter, →, or D to select, and Esc, ←, or A to go back.
The TUI fills the terminal and keeps shortcuts along the bottom. Press Ctrl+C
to quit and restore the shell view.
Login, Check health, and Register use the local backend at `http://127.0.0.1:3611`.
Register is the last main-menu option. Enter a username, password, and matching
confirmation to create an account. Successful registration returns to the menu
with Login selected.
Selecting Login checks server availability first. If the check fails, press
Enter to retry or Esc to go back. In the login form, use Tab to advance and
Shift+Tab to go back a field. Enter advances from username and submits from
password. Esc returns to the welcome menu. After signing in, the list shows
`+ start new chat` followed by saved chat titles. For a first chat, press Ctrl+X,
open `/connection`, and choose **New connection**. Select a provider and give
the connection a name. If you enter an API key, supply your account password
to encrypt it. Both fields are masked. Then run `/default-chat` from the
chat list. Choose a saved connection, then a model. Esc cancels without
changing your defaults.

Select **+ start new chat** to open a local draft with those defaults, or
select a saved chat to open its history. Press Enter to send. A spinner
shows the elapsed time until the reply arrives. The first send creates the
chat. Esc discards an unsent draft and its provider and model selections.
Use the mouse wheel or ↑/↓ to scroll through messages, PgUp/PgDn to move a
page at a time, and Esc to return to the chat list.

On the chat list, press Ctrl+X, open `/chat`, and choose **Delete chat**.
Use ↑/↓ to move and Space to toggle individual chats. Press Space on **All**
to select or clear every chat. Press Enter to review the selection count.
Choose **Delete** with ←/→ and press Enter to permanently delete the selected
chats and their messages. The confirmation defaults to **Cancel**.

Use `/connection` from the chat list or an open chat to edit or delete a
connection. Editing lets you keep, replace, or remove a saved key. Changing
providers clears the previous key and affected model selections. **Deleting
a connection permanently deletes its associated chats and messages.** The
confirmation defaults to Cancel.

Inside a chat, use Ctrl+X and run `/provider` or `/model` to change that chat's
selection. Changing the provider connection clears the model so you can select
one for the new connection. The selected provider receives the saved
conversation history with the next message. To enter a model ID manually,
select **Enter model ID…** in `/model` or the second step of `/default-chat`
and submit the form.

Back from the chat list opens a logout prompt. Use ←/→ to choose and Enter to
confirm. Signing in saves the session so the TUI can reopen your chats while
it is valid. Logging out removes the saved session.

Press Ctrl+X to open commands from any screen. Press it again to close the
prompt, except while saving changes. Type a command name to narrow the list,
or use ↑/↓ to browse. Press Enter or Tab to open the highlighted command.
In a dropdown, type any part of a choice to filter the list. Use ↑/↓ to
highlight a match and Enter to confirm. Press Esc inside a command to return
to the command list. Press Esc there to close the prompt.

Open `/help` and choose a topic or **All commands** for the current screen.
Open `/theme` and choose **high-contrast** for black and white or **stelis**
for purple accents on a near-black plum background.
Open `/footer` and choose **Compact** to hide all keyboard shortcut labels,
or **Full** to show them. List position and status remain visible, and the
keys work in both modes.

On the Chats screen, admins can use ← or → to switch between **user 1/2**
and **admin 2/2** once the role check completes. Switching pages clears the
filter. The picker always opens on the user page.

- `/users` lists accounts and roles. Select an account to view and revoke sessions,
  change its role, or delete it. Each change requires confirmation.
- `/add-provider` lets you choose a protocol and enter a provider name and base
  URL. The new provider is available to everyone through `/connection`.

The TUI creates a JSON config file on first launch:

- Linux uses `~/.config/stelis/tui.json`, or `$XDG_CONFIG_HOME/stelis/tui.json` when set.
- macOS uses `~/Library/Application Support/stelis/tui.json`.
- Windows uses `%APPDATA%\stelis\tui.json`.

The file starts with `{"theme": "stelis"}`. It stores your theme and footer
preference. Under `accounts` it stores each signed-in account's `defaultChat`
and per-chat choices by chat ID. Each choice stores an API connection ID and a model ID.
The file also stores the current username and bearer session token. The TUI
writes it with owner-only permissions on Unix. The server stores conversation
history and manages API credentials.

### Adding a TUI command

Add a file under `tui/internal/command/builtin/` and register its constructor
in that package's `catalog.go`. Define its name, description, and `Open` action.
Use `Screens: []command.Screen{command.Login}` for a Login-only command or
leave the list empty for a global command. Return `Choices` for a dropdown,
`Form` for typed input, or `Load` to fetch choices in a Bubble Tea command.
Pass callbacks into the constructor for actions owned by another part of the
TUI, as `/theme` does for saving settings. Commands that belong to a screen
instance can be supplied by that screen's `commands()` method. It returns
the regular catalog and an optional loader for the admin page.

## Project structure

```text
go.mod                Single module shared by the backend and TUI
internal/
  models/             Shared application entities, independent of backend and UI
    auth.go           User, session, role, and authenticated principal models
    apiconnection.go  Connection, provider, and protocol catalog models
    chat.go           Conversation and message entities
  contracts/          Shared JSON request and response data for backend and Go TUI
    auth.go           Credentials, login token, and current session details
    apiconnection.go  Connection settings and connection/provider/protocol arrays
    admin.go          Role changes, provider creation, and admin response arrays
    chat.go           Chat targets, creation, new messages, and chat/message/model arrays
    health.go         Backend health/version response
  envfile/            Optional .env loading that preserves environment overrides
  logging/            ECS JSON and text logger configuration
  serror/             Structured diagnostic errors shared by startup and backend code
  validations/        go-playground validation rules shared by the backend and TUI
    validator.go      Generic validator setup, registration, and field/message errors
    username.go       Username rule and messages
    password.go       Password character rules and bcrypt byte limit
    bcrypt.go         Bcrypt hash validation for initial admin configuration
    connection.go     Connection name validation
    apitoken.go       API key byte limit and character validation
    provider.go       Provider name and HTTP/HTTPS base URL rules
    chat.go           Chat model identifiers, titles, and message validation
cmd/
  server/main.go      Backend entry point and process lifecycle
  tui/main.go         Standalone terminal UI entry point
server/
  VERSION             Backend version embedded at build time
  version.go          Public backend Version() accessor
  server.go           Public startup API and dependency wiring
  database.go         PostgreSQL connection pool setup
  repositories.go     Repository dependency wiring
  services.go         Service dependency wiring
  internal/
    apiconnection/    User-owned AI API connection settings and provider catalog
      handler.go      Authenticated CRUD and provider catalog HTTP endpoints
      service.go      Connection management and password-verified key encryption
      token.go        Password-based compact JWE encryption/decryption
      session.go      Login-scoped API keys, logout cleanup, and owned runtime lookup
      repository.go   PostgreSQL queries scoped to the authenticated owner
    admin/            Admin-only account, session, role, and provider management
      handler.go      Route registration, request/response adapters, and errors
      repository.go   Account mutations and catalog persistence
    auth/             Registration, login, logout, and PostgreSQL persistence
      handler.go      HTTP routes, Huma wrappers, and request validation
      service.go      Registration, password verification, sessions, and login credential unlocking
      context.go      Authenticated session identity shared through request context
      repository.go   User creation, lookup, and session persistence/deletion
      token.go        Random session tokens and SHA-256 hashing
    chat/             User-owned conversations and synchronous AI replies
      handler.go      Chat, message, and model listing HTTP routes
      service.go      Owned context loading and AI turn orchestration
      repository.go   PostgreSQL chat/message persistence and atomic turns
    provider/         Runtime text generation and model catalog adapters
      protocol.go     Shared Protocol interface and text message encoding
      client.go       Select the saved API protocol and validate replies
      transport.go    Shared HTTP/JSON requests, timeouts, and redirect handling
      openai.go       OpenAI-compatible Chat Completions and model listing
      anthropic.go    Anthropic Messages and model listing
      gemini.go       Gemini generateContent and model listing
    config/           Environment settings, defaults, and validation
    health/           Health and backend version endpoint
    httpaccess/       Reusable public, user, and admin route access options
      access.go       Huma operation options and role policy checks
    httpinput/        Generic Huma request body validation
      input.go        Input[T] wrapper and shared field-error conversion
    httpserver/       HTTP server setup, routing, and middleware
      server.go       HTTP listener and OpenAPI setup
      routes.go       Feature route registration
      logging.go      ECS HTTP request method, path, status, and duration logging
      recovery.go     Request panic recovery with server-side cause and stack trace
      session.go      Bearer session authentication middleware and OpenAPI security
      trim.go         Trim surrounding whitespace from query and JSON string values
tui/
  VERSION             Frontend version embedded at build time
  version.go          Public frontend Version() accessor
  tui.go              Public TUI startup API
  internal/
    backend/          HTTP client for health, auth, admin, connections, and chats
    command/          Slash command catalog, prompts, dropdowns, and forms
      builtin/        Built-in command definitions, one file per command
    components/       Shared layout, lists, forms, panels, and shortcuts
      multiselect.go  Huh multi-select with an All option
    config/           Per-user JSON settings for the TUI
    screens/          Root navigation and individual screen models
      main.go         Main menu model and choices
      chat_commands.go  Default and per-chat connection and model choices
      admin.go          User, role, session, and provider commands
      connection.go     Connection forms and provider selection
      delete_chat.go    Chat selection and deletion
    theme/            Default and high-contrast terminal styles
scripts/              Build, development, and PostgreSQL setup scripts
docs/                 Project documentation
```

Keep executable entry points small. The public `server` package loads backend
configuration and wires dependencies; HTTP setup belongs in
`server/internal/httpserver`. Backend implementation packages under
`server/internal` can only be imported by code within `server/`. The backend
entry point calls `server.Run(ctx)` and cancels it when the process receives a
shutdown signal. The HTTP server drains active requests for up to five seconds.
The backend and TUI packages embed their own `VERSION` files, so runtime version
files are not required. The terminal UI entry point calls `tui.Run(ctx)`, and
TUI implementation packages live under `tui/internal`.
Each screen defines its header and body in its own file and can add shortcuts
after the shared Quit and Back columns in the footer.

Conversation logic lives in `chat`, and runtime AI integrations live in `provider`.
Add further responsibility-specific packages, such as `storage`, when they have
code to own. Split larger packages into focused subpackages when their
responsibilities become distinct.

Feature packages own their handlers, services, and repositories as needed.
HTTP handlers and terminal screens call application logic. Application logic
should not depend on HTTP or terminal UI packages. Package imports must remain
acyclic. Avoid catch-all packages such as `utils`, `helpers`, or `common`; keep
helpers with the feature that uses them.

## Shared models and API contracts

`internal/models` owns application entities shared across features and the Go TUI:
`User`, `Session`, `Principal`, `Role`, `Connection`, `Provider`, `Protocol`, `Chat`, and `Message`. Database IDs and
timestamps remain on these models. Password hashes, session token hashes, and
encrypted API tokens use `json:"-"` to exclude them from JSON and must also stay
out of logs.

`internal/contracts` owns JSON payload types: `Credentials`, `Token`,
`ConnectionSettings`, `Connections`, `Providers`, `Protocols`, `UserRole`, `ProviderSettings`,
`Roles`, `Users`, `Sessions`, `ChatSettings`, `NewMessage`,
`Chats`, `Messages`, `AIModel`, `AIModels`, and `Health`. Both the backend
and frontend import these definitions directly, without aliases in feature
packages. For example, a Go frontend can decode `/api-connections` into
`contracts.Connections` and submit `contracts.ConnectionSettings` when creating
or updating a connection. Pass shared requests to `validations.Struct` for
struct validation.

Huma's `Body` wrappers, path parameter binding, validation resolver, and HTTP
error conversion remain in backend adapters. Frontends consume the JSON body,
so they do not need to import Huma or `server/internal` packages. Keep the shared
packages independent of Huma, backend implementation, and UI code. Both shared
packages are available to Go code within this module; a separately built web
frontend can use the generated OpenAPI schema as its contract.

Follow these conventions for future features, keeping shared types organized by
responsibility. See [AGENTS.md](AGENTS.md) for the development rules.

## Request validation

Shared rules live in `internal/validations`, which both the backend and Go TUI can
import. The package uses `go-playground/validator` and returns field names and
messages without HTTP types or submitted values. Use `validations.Struct(value)`
for structs with `validate` tags, or `validations.Username(value)` and
`validations.Password(value)` for individual fields. Struct validation returns
input problems as `[]FieldError`; a non-nil error means incorrect validator usage.

HTTP handlers use `*httpinput.Input[BodyType]` and read the parsed body through
`input.Body`. Huma automatically calls the wrapper's resolver before the handler.
The resolver validates the body and returns HTTP 422 with errors such as
`body.username`. Incorrect validator usage is logged and returns HTTP 500.
Huma's `doc` tags describe the rules in OpenAPI; go-playground's tags are not
translated into OpenAPI constraints automatically. Huma's own validation and
parsing errors may include rejected values in responses.

Login and registration use `validate:"username"` and `validate:"password"`:

- Usernames contain 3–32 ASCII letters, numbers, underscores, or hyphens. Length
  and allowed characters have separate error messages.
- Passwords contain a lowercase ASCII letter, uppercase ASCII letter, digit, and
  special character (Unicode punctuation or symbol). Each missing requirement
  has its own message. Spaces do not count as special characters.
- Passwords are limited to 72 **bytes** for bcrypt. Character-count limits alone
  cannot enforce this for Unicode passwords.

These rules are stricter than the database's username length constraint. Existing
accounts must meet the same rules to log in. HTTP requests are validated before
service calls; calling the service directly bypasses this input validation.

Add reusable string rules in their own file under `internal/validations`. Register
the tag and its message-producing function with `registerField` in that file's
`init` function. Supporting custom checks use `register`; built-in checks and their
messages can be listed in a `[]rule` and run with `checkRules`. Keep `validator.go`
generic: new rules must not require rule-specific cases there. Add tests beside
the rules, then apply the tag to request fields and update their `doc` descriptions.

HTTP middleware trims surrounding Unicode whitespace from query values and every
JSON string value, including nested values and passwords, before Huma validates
them. Internal whitespace is preserved. Object keys, URL paths, headers, and
non-JSON bodies are unchanged. JSON bodies are limited to 1 MiB before trimming,
matching Huma's default, and numbers retain their precision. The TUI validates
and sends login input as entered.

## PostgreSQL setup

Compose runs PostgreSQL 18 with a persistent `postgres_data` volume and initializes
it with `scripts/setup-db.sql`. The server uses separate application credentials
and waits for the database health check. Database credentials come from `.env`;
the Go configuration defaults leave the username and password empty.

The server creates a PostgreSQL connection pool and injects the auth repository
into the auth service, then the service into the HTTP routes. Connections are
opened lazily when queries run. The user lookup queries PostgreSQL by username.
`POST /auth/login` accepts a username and password, verifies the bcrypt password
hash, and returns a `sessionToken` on success. Sessions expire after the configured
`STELIS_AUTH_SESSION_LIFETIME` (default `24h`). The auth service sets `expires_at` before
passing the session to the repository.
Invalid login input returns HTTP 422; incorrect credentials return HTTP 401.
Unexpected failures are logged and return a generic HTTP 500 response.
API routes require `Authorization: Bearer <sessionToken>` by default. Login,
registration, and health explicitly opt out with an empty OpenAPI operation
`Security` list. Documentation and OpenAPI schema endpoints remain public.
The session middleware hashes the token and queries sessions joined with users
and roles, then rejects unknown, revoked, or expired sessions with HTTP 401 and a
`WWW-Authenticate: Bearer` header. Database failures return a generic HTTP 500.
`auth.PrincipalFromContext` exposes the session ID, user ID, current role, and
expiry to handlers. Roles stay on users and are loaded on every authenticated
request, so role changes take effect immediately.
Pass `httpaccess.Public`, `httpaccess.User`, or `httpaccess.Admin` as the final
argument to `huma.Get`, `huma.Post`, or other Huma route registration helpers.
`Public` skips authentication; `User` allows user and admin roles; `Admin` allows
only admins. Authenticated requests with an insufficient role return HTTP 403.
Routes without an access option still require a valid session but have no role
restriction. For example:

```go
huma.Get(api, "/health", healthHandler, httpaccess.Public)
huma.Get(api, "/profile", profileHandler, httpaccess.User)
huma.Get(api, "/admin/users", listUsersHandler, httpaccess.Admin)
```

`GET /auth/session` returns the authenticated session's `userId`, `sessionId`,
and current `role`. The TUI checks this each time you open commands on the Chats
screen. Reopen the prompt to see changes to your role. The server checks
permissions on every request.

`POST /auth/logout` deletes the authenticated session by ID and returns HTTP 204
without a body. Other login sessions remain active. Reusing the deleted session
returns HTTP 401.
`POST /auth/register` accepts the same credentials, hashes the password with bcrypt,
and creates a user assigned to the `user` role. Success returns HTTP 204 without a
session; call login separately. Invalid registration input returns HTTP 422 with
field-specific messages in the `errors` array (`location` and `message`). An
existing username returns HTTP 409 with a `body.username` error, and unexpected
failures return HTTP 500.
Set `STELIS_ADMIN_USERNAME` and `STELIS_ADMIN_PASSWORD` in `.env` to create an
initial application administrator at backend startup. Both default to blank
(disabled); set both together. The username follows registration rules;
`STELIS_ADMIN_PASSWORD` must already contain a complete bcrypt hash, enclosed in
single quotes in `.env` to preserve its `$` characters. Startup validates the
hash and stores it unchanged, without hashing it again. Use a hash of a password
that meets the login password rules; login still accepts the original password.
Surrounding whitespace in the configuration is trimmed. Docker Compose forwards both variables to the server. Before
opening the HTTP listener, the server creates the account with the `admin` role
only if the username is absent. An existing account keeps its password and role,
even if it is a regular user. Changing these environment values does not reset
an existing account. Concurrent startups preserve whichever account already
exists. Configured initialization failures stop startup; the database must
already contain the `admin` role. No schema migration is needed.

The setup script seeds `admin` and `user` roles by name.
For an existing database, rerun setup or insert that role before using registration;
Docker initialization scripts only run automatically for a new database volume.
Create diagnostic errors with `serror.New("message")`, or wrap an existing error
with `serror.New("operation", err)`. Passing an explicit nil cause returns nil.
Unexpected authentication failures are logged once by the handler. `serror.New("operation", err)`
captures the original caller's file and line; further wrapping preserves that
origin and adds operations to the cause chain for `errors.Is` and
`errors.As`. The error's `Log()` method writes its operation, source location,
and the full cause chain in the error message through the configured logger. The handler calls
`serror.Log(err)` to create and log diagnostic context in one call; passwords and session tokens are
not added as context.
Errors capture their creation time and default to the error log level. Set
`err.Level` to change severity and `err.SessionID` to attach a diagnostic session
identifier (never the bearer token). `Log()` preserves that timestamp and
respects the configured logger's minimum level. Empty session IDs are omitted;
login failures have no established session to attach.
The first enabled `Log()` call generates a time-ordered UUID v7 using
`github.com/google/uuid`, included as
`error.id` and available through `err.UUID()`. Later log calls reuse that ID;
errors filtered out by the log level do not receive an ID.
The backend entry point loads an optional `.env` from the working directory without
replacing existing environment variables, then configures logs on stdout at the minimum
`STELIS_LOG_LEVEL` (`info` by default; also `debug`, `warn`, or `error`). `STELIS_LOG_FORMAT=text` selects `time - level - [session-id] - message`
with colored levels and unlabeled values; a missing session ID appears as `[]`. The default
`ecs` selects newline-delimited ECS 9.5.0 JSON. Events use `@timestamp`, `log.level`, `message`,
`ecs.version`, and `log.origin` (source file, line, and function). Error fields
are `error.id`, `error.message`, and `error.type`; cause chains are included in
`error.message`. Text output includes the error message once and omits error types
and UUIDs. Session identifiers use Elastic APM's `session.id` convention
when supplied. A log collector must parse the JSON before indexing it in
Elasticsearch; the application does not send logs directly to Elasticsearch.
HTTP logs use `http.request.method`, `url.path`, `http.response.status_code`,
and `event.duration` in nanoseconds. Startup URLs use `url.full`.
Unexpected panics in HTTP request handlers are recovered by shared middleware.
The backend logs the panic cause, stack trace, HTTP method, and path at ERROR,
then returns a generic JSON 500. A panic after response headers were sent aborts
the response. Request bodies, authorization headers, and query strings are not
included in recovery logs. Recovery covers the request goroutine; separately
started goroutines need their own recovery. Normal returned errors must still be
handled explicitly and are logged by the existing handlers.

See [Running Stelis](docs/running.md) for commands.

The initial schema contains:

- `role`: application roles with a unique name and description.
- `users`: users identified by a unique username, with a required `password_hash`
  and `role_id`. Store a password hash rather than a plaintext password.
  Create an application role before adding its users.
- `sessions`: user-owned login sessions with a unique 32-byte SHA-256 token hash
  and an expiry after creation. Store only the hash; return the original random
  token to the client. Authentication must reject expired sessions, and logout
  deletes the session row. Deleting a user deletes their sessions. Indexes support
  per-user revocation and expired-session cleanup. Login creates sessions and
  logout deletes them; protected routes validate sessions through shared middleware.
- `api_protocol`: catalog of supported API protocols, seeded with `openai`,
  `anthropic`, and `gemini`. IDs identify database entries; names identify adapters.
- `api_provider`: catalog of available API providers and their base URLs, with a
  required `api_protocol_id` foreign key to `api_protocol` (deletion restricted).
  Setup seeds OpenAI, Anthropic, and Google Gemini as connection presets.
  Runtime adapters support these providers.
- `api`: user-owned connections with a required `user_id` and required
  `api_provider_id` referencing the catalog. Connection URLs come only from the
  provider. Optional credentials use `token_encrypted`: a complete compact JWE
  string, or null for connections that need no token.

API keys are encrypted using the verified account password, never the stored
`password_hash`. The [go-jose](https://pkg.go.dev/github.com/go-jose/go-jose/v4)
library produces compact JWE with `PBES2-HS512+A256KW` key management and `A256GCM`
authenticated encryption. Each encryption uses a fresh random 128-bit salt,
content key, and nonce; PBKDF2-HMAC-SHA512 uses 210,000 iterations. The JWE string
includes algorithms, KDF settings, salt, nonce, and authentication tag.
No extra version column is needed. The password is checked against the
current user's bcrypt hash before encryption, then only ciphertext reaches the
connection repository. Query tracing excludes arguments and raw errors, which
can otherwise expose credential values or rejected row contents.

Credential unlocking validates this algorithm/KDF profile before deriving a key.
Password changes are not implemented and will require re-encrypting
stored keys; forgotten-password resets cannot recover them without a separate
recovery mechanism. See the remaining tasks in [TODO.md](TODO.md).

`scripts/setup-db.sql` initializes the current schema in an empty application
database. It defines the protocol catalog, provider protocol references, required catalog connections, and
chat storage directly, without upgrading or converting older schemas.

Every table includes `created_at` and `updated_at` timestamps with time zone,
defaulting to `now()`. A database trigger refreshes `updated_at` on every row
update, including updates within the same transaction.

Rerunning setup against the same schema preserves rows and administrator edits
to seeded providers and resets the database role password to the configured value.
`CREATE TABLE IF NOT EXISTS` does not update existing table definitions; setup
does not support upgrading an older schema.

## API documentation

API documentation at `/docs` groups endpoints using explicit OpenAPI tags:
`Auth`, `API Connections`, `API Providers`, `API Protocols`, `Chats`, `Admin`, and `Health`. Go package names do not
automatically define documentation groups.

Tag every new endpoint at registration with `huma.OperationTags("Feature Name")`,
before the final `httpaccess` option. Reuse existing feature tags where applicable;
introduce a clear feature tag when adding a new responsibility. For example:

```go
huma.Get(api, "/health", healthHandler, huma.OperationTags("Health"), httpaccess.Public)
```

Restart/rebuild the backend and refresh `/docs` after changing route tags.

## AI API connection settings

The `apiconnection` package uses the existing `api` and `api_provider` tables.
All endpoints require a user or admin session. Connections always belong to the
current user, including for admins. Another user's connection returns HTTP 404.

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/api-providers` | List provider choices with their URLs and protocol IDs |
| GET | `/api-protocols` | List supported protocols with IDs, names, and timestamps |
| GET | `/api-connections` | List your connections |
| POST | `/api-connections` | Create a connection (HTTP 201) |
| GET | `/api-connections/{id}` | Read your connection |
| PUT | `/api-connections/{id}` | Replace connection settings |
| DELETE | `/api-connections/{id}` | Delete your connection (HTTP 204) |

Create a connection by selecting a provider from `GET /api-providers`:

```json
{"name":"My OpenAI","providerId":1,"token":"your-provider-api-key","password":"your-account-password"}
```

`providerId` must identify an existing catalog entry. Connection input does not
accept `baseUrl`; the chosen provider owns the URL. API keys are optional for
providers that need no authentication. Supplying a nonempty key requires your
account password, used to verify the account and encrypt the key. Use HTTPS when
sending credentials outside local development.

On update, omit `token` or send null to preserve the key for the same provider;
send an empty string to remove it, or a new key and password to replace it.
Changing providers clears the previous key unless a new key is supplied.
`hasToken` in responses reports whether a key is stored without exposing it.
Keys contain at most 4096 bytes and no null characters. Surrounding whitespace
is trimmed from keys and passwords, matching other JSON input.

Invalid settings or an unknown provider return HTTP 422. A missing password when
saving a key returns HTTP 422 at `body.password`; an incorrect password returns
HTTP 401. Unexpected failures return a generic HTTP 500. Successful connection
reads, creates, and updates return plain JSON arrays. Single-connection responses
contain one item; empty lists return `[]`. Provider choices also use a plain
array. Delete returns HTTP 204 without a body. Clients decode these bodies into
shared contracts without a `Body`, `connections`, or `providers` object wrapper.

Stored credentials and account passwords are excluded from responses and logs.
Runtime AI requests use the chat endpoints described below.

Setup seeds presets for [OpenAI](https://developers.openai.com/api/reference/overview),
[Anthropic](https://platform.claude.com/docs/en/api/overview), and
[Google Gemini](https://ai.google.dev/api/models). The seed entries live in
[`scripts/setup-db.sql`](scripts/setup-db.sql). Rerun the setup command in
[Running Stelis](docs/running.md) to add them to an existing database, preserving
existing entries and administrator edits. Editing seed SQL alone does not update
a running database. Administrators can also add providers with
`POST /api-providers`.

## Administrator endpoints

These endpoints appear under the `Admin` documentation tag with action summaries
such as “Delete a user by ID”. They require an admin bearer session. Missing or invalid sessions return
HTTP 401; other roles return HTTP 403. IDs must be positive integers.

| Method | Path | Body | Success |
| --- | --- | --- | --- |
| GET | `/admin/users` | None | 200, plain array of users |
| GET | `/admin/users/{id}/sessions` | None | 200, plain array of this user's sessions |
| DELETE | `/admin/users/{id}` | None | 204, no body |
| PUT | `/admin/users/{id}/role` | `{"roleId":2}` | 204, no body |
| DELETE | `/admin/sessions/{id}` | None | 204, no body |
| GET | `/admin/roles` | None | 200, plain array of roles |
| POST | `/api-providers` | `{"name":"Local AI","baseUrl":"http://localhost:8080/v1","protocolId":1}` | 201, one-item provider array |

Role IDs come from `/admin/roles`, which includes ID, name, description, and
timestamps for every database role. Changing a role affects the user's next
request, including existing sessions. Revoking a session uses its database ID,
never the raw bearer token, and immediately invalidates that session. Deleting a
user also deletes their sessions and API connections through database cascades.
Admins may target their own account or session; deleting themselves or changing
their own role can remove their administrative access.

Missing users or sessions return HTTP 404. Unknown roles and invalid request
fields return HTTP 422. Provider names must be unique (HTTP 409 on conflict).
Provider URLs must be absolute HTTP or HTTPS URLs with a host, without embedded
credentials, query parameters, or fragments. Each new provider must select a
positive `protocolId` from `GET /api-protocols`. The endpoint requires a user or
admin login and returns a plain array of protocol records (`id`, `name`,
`createdAt`, `updatedAt`); an empty catalog returns `[]`. Names are `openai`
(OpenAI-compatible Chat Completions), `anthropic` (Anthropic Messages), and `gemini`
(Google Gemini). Do not assume fixed IDs: use those returned by the catalog.

Omitted, zero, negative, or unknown protocol IDs return HTTP 422. An unknown ID
is reported at `body.protocolId`. Provider responses include `protocolId`, which
references the protocol catalog. Provider names do not select an adapter. Base URLs must match the
chosen protocol. Creation preserves existing catalog entries and makes the new
provider available through `GET /api-providers`. Unexpected failures return a
generic HTTP 500.

Setup seeds explicit protocol rows and resolves their IDs by name when seeding
providers. Provider records store only the foreign key. Rerunning setup against
the same schema preserves catalog entries and administrator provider edits.

User and session lists are ordered by ID and return `[]` when empty.
Session listing requires a positive user ID at `/admin/users/{id}/sessions`;
there is no endpoint to list all users' sessions together. A user with no stored
sessions or a nonexistent user ID returns `[]`. Users include
`id`, `username`, `roleId`, `createdAt`, and `updatedAt`. Sessions include `id`,
`userId`, `expiresAt`, `createdAt`, and `updatedAt`, including expired sessions
that have not been deleted. Password hashes and token hashes are neither loaded
by these queries nor included in JSON responses. Use the listed IDs to change
roles, delete users, or revoke sessions.

## Chats and AI requests

All new routes are under `/chats` and require a bearer session. Chats, messages,
and connections are scoped to the current user, including admins; unowned or
missing resources return HTTP 404. Clients cannot submit message roles or user IDs.

| Method | Path | Body / query | Success |
| --- | --- | --- | --- |
| GET | `/chats/connections/{id}/models` | None | 200, model array |
| POST | `/chats` | `{"connectionId":1,"model":"provider-model-id","title":"Optional title"}` | 201, one-item chat array |
| GET | `/chats` | Optional `before` chat ID and `limit` (default 50, maximum 100) | 200, chat array |
| DELETE | `/chats/{id}` | None | 204 |
| GET | `/chats/{id}/messages` | Optional `after` message ID and `limit` (default 100, maximum 200) | 200, message array |
| POST | `/chats/{id}/messages` | `{"content":"Hello"}`, optionally with `"target":{"connectionId":2,"model":"other-model"}` | 201, user message followed by assistant reply |

Login loads all saved API keys for the new session; logout clears them. Keys use
the login session's expiry (24 hours by default). The account password
is verified once at login, used to decrypt the keys, and never retained. Keys stay
only in server memory, scoped to their user and login session. Restarting the
server clears them, so log in again afterward. Multiple backend instances need
sticky routing for this in-memory implementation.

After login, list the selected connection's models, create a chat using an
available text model, and post a message. Chat lists are newest ID first; message
history is oldest ID first. Continue pagination using the last returned ID.
Empty lists return `[]`. Sending a message uses the chat's original connection
and model by default. A message's optional target selects an owned connection
and model for that turn. The TUI saves target overrides locally and includes them
when sending. The original connection remains the chat's database association.
Chat titles are optional, limited to 200 characters. Model identifiers are limited
to 200 ASCII letters/digits or `._:/-`, beginning with a letter or digit.

Unreadable saved keys are skipped during login so they cannot block account
access. Saving those keys again with the current password loads them immediately
for the current session. Credential lookup failures fail login and clear the new session. Adding or
replacing a key immediately loads it into the session that saved it, using the
already verified password. Other sessions do not receive the new key, and the
existing login expiry is unchanged. Metadata-only edits preserve the cached key;
removing a key clears it from the current session. Runtime lookups recheck ownership and ciphertext, preventing deleted or changed connections from
using stale cached keys. Keyless connections need no cached credential.

AI requests without loaded session credentials return HTTP 401 with instructions
to log in again; changed or unreadable credentials return HTTP 409. Chat creation,
listing, deletion, and history access only require the normal login session.

Provider requests have a 60-second deadline, inherit request cancellation, reject
redirects to avoid forwarding credentials, and decode provider responses as JSON.
Adapters use [OpenAI Chat Completions](https://developers.openai.com/api/reference/resources/chat)
and [model listing](https://developers.openai.com/api/reference/resources/models/methods/list),
[Anthropic Messages](https://platform.claude.com/docs/en/api/messages) and its model catalog,
and [Gemini content generation](https://ai.google.dev/api/generate-content) and its model catalog.
Each provider's `protocolId` references the protocol catalog. Runtime lookup
joins that foreign key to the protocol name: `openai` selects the OpenAI-compatible
adapter, `anthropic` selects Anthropic Messages, and `gemini` selects Google Gemini.
The adapters implement the shared `provider.Protocol` interface (`Reply` and
`Models`), which the chat service accepts as a dependency. Each protocol has its
own file, while `client.go` selects the adapter and `transport.go` shares HTTP
handling. Unknown protocol names are rejected rather than falling back to another
adapter. Gemini model listing filters for `generateContent`; OpenAI-compatible catalogs may also include models
for other tasks, which cannot be used for chat. Model availability still depends
on provider permissions. No model ID is hardcoded.

Replies are synchronous: the response arrives after generation finishes. The
server fetches the selected connection's current model list on each send. A
model ID missing from that list returns HTTP 422 before generation starts. The
server supplies saved conversation history, assigns the new message's `user`
role, and atomically stores the user/assistant pair after success. Provider failure
returns a generic HTTP 502 and stores neither message; upstream error bodies,
credentials, and prompts are not logged or returned. Concurrent sends to the same
chat use a revision check: one can succeed, while a stale turn returns HTTP 409
without changing history. Reload history before trying again. Deletion during
generation prevents saving the reply. Network retries after an uncertain response
are not deduplicated; check history before resending.

Messages must be nonblank and contain no null characters. The server sends the
complete saved conversation without application-level message-size or context
limits. The shared HTTP request-body limit still applies, and providers enforce
their own model context limits. Streaming, explicit cancellation, generation
status checks, and rate limits remain tracked in TODO.

Chat storage is included in the fresh database schema. See
[chat database setup](docs/running.md#chat-storage).
Deleting a chat deletes its messages. Deleting a connection deletes its chats and
messages; deleting a user deletes all of their connections, chats, and messages.
