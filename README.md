# stelis
Modern, quick and easy interface for AI.

See [Running Stelis](docs/running.md) for startup, logs, shutdown, and database
setup commands.

## Project structure

```text
cmd/
  server/
    main.go           Server configuration and process lifecycle
  tui/main.go          Terminal interface entry point
internal/
  auth/               Login handler, service, and PostgreSQL repository
    handler.go        HTTP request/response types and login route
    service.go        Password verification and session creation
    repository.go     User lookup and session persistence
    token.go          Random session tokens and SHA-256 hashing
  config/             Configuration loading and validation
  health/             Health and backend version endpoint
  server/             API startup, dependency wiring, and HTTP server setup
    database.go       PostgreSQL connection pool setup
    logging.go        HTTP request method, path, status, and duration logging
    repositories.go   Repository dependency wiring
    services.go       Service dependency wiring
    routes.go         Feature route registration
resources/
  config/             Runtime configuration files
scripts/              Build, development, and PostgreSQL setup scripts
docs/                 Project documentation
```

Keep executable entry points small. Application code belongs in named packages
under `internal`, grouped by responsibility rather than collected at its root.

As features are implemented, add packages such as `chat` for conversation logic,
`provider` for AI integrations, `storage` for persistence, and `tui` for terminal
screens. Create packages when they have code to own, and split larger packages
into focused subpackages when their responsibilities become distinct.

Feature packages own their handlers, services, and repositories as needed.
HTTP handlers and terminal screens call application logic. Application logic
should not depend on HTTP or terminal UI packages. Internal packages may import
each other, but imports must remain acyclic. Avoid catch-all packages such as
`utils`, `helpers`, or `common`; keep helpers with the feature that uses them.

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
`auth.session_lifetime` (default `24h`). The auth service sets `expires_at` before
passing the session to the repository.
The handler currently maps all login errors, including database failures, to HTTP 401.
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
  per-user revocation and expired-session cleanup. Session handling is not yet
  implemented beyond session creation during login.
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
