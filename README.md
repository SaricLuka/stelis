# stelis
Modern, quick and easy interface for AI.

See [Running Stelis](docs/running.md) for startup, logs, shutdown, and database
setup commands.

## Project structure

```text
cmd/
  server/main.go       Server entry point and dependency wiring
  tui/main.go          Terminal interface entry point
internal/
  config/             Configuration loading and validation
  health/             Health and backend version endpoint
  server/             HTTP server setup and route wiring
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

The server loads database configuration but does not open a database connection yet.
See [Running Stelis](docs/running.md) for commands.

The initial schema contains:

- `role`: application roles with a unique name and description.
- `"user"`: users identified by a unique username, with a required `password_hash`
  and `role_id`. Store a password hash rather than a plaintext password. Quote
  this reserved SQL name. Create an application role before adding its users.
- `api_provider`: catalog of available API providers and their default base URLs.
  The catalog starts empty; add providers as integrations are implemented.
- `api`: user-owned connections with a required `user_id` and optional
  `api_provider_id`. Custom connections use a null provider and require their own
  `base_url`; catalog connections can optionally override the provider URL.

Every table includes `created_at` and `updated_at` timestamps with time zone,
defaulting to `now()`. A database trigger refreshes `updated_at` on every row
update, including updates within the same transaction. Rerunning setup adds
`updated_at` to existing tables; existing rows initially receive the setup time.

Rerunning setup preserves existing rows and resets the role password to the
configured value. Other changes to existing table definitions require future migrations.
