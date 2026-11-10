# stelis
Modern, quick and easy interface for AI.

See [TODO.md](TODO.md) for implementation priorities and the course requirements checklist.

See [Running Stelis](docs/running.md) for startup, logs, shutdown, and database
setup commands. Copy `.env.example` to `.env` and edit it for your environment;
application defaults live in Go, and no YAML configuration is needed.

## Project structure

```text
go.mod                Single module shared by the backend and TUI
internal/
  models/             Shared application entities for backend and Go TUI
    auth.go           User, session, and authenticated principal models
  contracts/          Shared JSON request and response payloads
    auth.go           Login/registration credentials and token response
    health.go         Backend health/version response
  envfile/            Optional .env loading that preserves environment overrides
  logging/            ECS JSON and text logger configuration
  serror/             Structured diagnostic errors shared by startup and backend code
  validations/        go-playground validation rules shared by the backend and TUI
    validator.go      Generic validator setup, registration, and field/message errors
    username.go       Username rule and messages
    password.go       Password character rules and bcrypt byte limit
cmd/
  server/main.go      Backend entry point and process lifecycle
server/
  VERSION             Backend version embedded at build time
  version.go          Public backend Version() accessor
  server.go           Public startup API and dependency wiring
  database.go         PostgreSQL connection pool setup
  repositories.go     Repository dependency wiring
  services.go         Service dependency wiring
  internal/
    auth/             Registration, login, logout, and PostgreSQL persistence
      handler.go      HTTP routes, Huma wrappers, and request validation
      service.go      Registration, password verification, and session lifecycle
      context.go      Authenticated session identity shared through request context
      repository.go   User creation, lookup, and session persistence/deletion
      token.go        Random session tokens and SHA-256 hashing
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
      session.go      Bearer session authentication middleware and OpenAPI security
      trim.go         Trim surrounding whitespace from query and JSON string values
tui/
  VERSION             Frontend version embedded at build time
  version.go          Public frontend Version() accessor
  tui.go              Public TUI startup API (currently a placeholder)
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
files are not required. The TUI package remains a placeholder with no executable
entry point.
TUI implementation packages belong under `tui/internal`
when implemented.

As features are implemented, add backend packages such as `chat` for conversation
logic, `provider` for AI integrations, and `storage` for persistence. Create
packages when they have code to own, and split larger packages into focused
subpackages when their responsibilities become distinct.

Feature packages own their handlers, services, and repositories as needed.
HTTP handlers and terminal screens call application logic. Application logic
should not depend on HTTP or terminal UI packages. Package imports must remain
acyclic. Avoid catch-all packages such as `utils`, `helpers`, or `common`; keep
helpers with the feature that uses them.

## Shared models and API contracts

Keep application entities in root `internal/models` and JSON request/response
payloads in root `internal/contracts`, organized by responsibility. Backend
features and the Go frontend/TUI import these definitions directly instead of
creating duplicate types or aliases. Both packages stay independent of Huma,
backend implementation packages, and UI code.

Auth uses shared `User`, `Session`, and `Principal` models, and shared
`Credentials` and `Token` payloads; health uses `contracts.Health`. Models retain
complete database fields, including IDs and timestamps. Password and session
token hashes use `json:"-"` and stay out of responses and logs.

Huma input/output wrappers, path binding, validation resolution, and HTTP errors
remain in backend adapters. The frontend decodes only the contents of `Body`,
using the shared contract. Before validating TUI input with `validations.Struct`,
trim it to match HTTP normalization. A separately built web frontend can use the
generated OpenAPI schema. See [AGENTS.md](AGENTS.md) for development rules.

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
matching Huma's default, and numbers retain their precision. The TUI should trim
input before calling the shared rules to match the HTTP behavior.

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

`POST /auth/logout` deletes the authenticated session by ID and returns HTTP 204
without a body. Other login sessions remain active. Reusing the deleted session
returns HTTP 401.
`POST /auth/register` accepts the same credentials, hashes the password with bcrypt,
and creates a user assigned to the `user` role. Success returns HTTP 204 without a
session; call login separately. Invalid registration input returns HTTP 422 with
field-specific messages in the `errors` array (`location` and `message`). An
existing username returns HTTP 409 with a `body.username` error, and unexpected
failures return HTTP 500.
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
replacing existing environment variables, then configures logs on stderr at the minimum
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
- `api_provider`: catalog of available API providers and their default base URLs.
  The catalog starts empty; add providers as integrations are implemented.
- `api`: user-owned connections with a required `user_id` and optional
  `api_provider_id`. Custom connections use a null provider and require their own
  `base_url`; catalog connections can optionally override the provider URL.
  Optional credentials use `token_encrypted`: a nonblank encoded encryption
  string, or null for connections that need no token.

Token encryption is not implemented yet. The application should derive an
encryption key from the user's password using a password KDF, with a random salt,
and use authenticated encryption with a fresh nonce. Do not use the stored
`password_hash` as the encryption key. Use a complete format such as password-based
JWE that includes algorithm identifiers, KDF settings, salt, nonce, and
authentication tag in the stored string. No separate version column is needed.
The application must validate the format and allow only supported algorithms
and KDF settings. Password changes will require re-encrypting tokens; resetting a
forgotten password cannot recover them without a separate recovery mechanism.
The credential column is part of the initial table definition; existing
API tables require a migration to change their schema.

Every table includes `created_at` and `updated_at` timestamps with time zone,
defaulting to `now()`. A database trigger refreshes `updated_at` on every row
update, including updates within the same transaction.

Rerunning setup preserves existing rows and resets the role password to the
configured value. All columns and constraints are defined in `CREATE TABLE`;
changes to existing table definitions require migrations.
