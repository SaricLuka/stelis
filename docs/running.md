# Running Stelis

The container setup requires Docker Compose; local builds require Go.
Run commands from the project root. Copy the example configuration once:

```sh
cp .env.example .env
```

Edit `.env` to set database passwords and any other settings before starting.
To create an initial application admin, also set `STELIS_ADMIN_USERNAME` and
`STELIS_ADMIN_PASSWORD`. Use a username with 3–32 ASCII letters, digits,
underscores, or hyphens. `STELIS_ADMIN_PASSWORD` must already be hashed with bcrypt
(a complete 60-character `$2a$`, `$2b$`, or `$2y$` hash). Enclose the hash in single
quotes in `.env` so its `$` characters stay literal. The server validates and
stores that hash unchanged. Generate it from a password that meets login rules:
lowercase, uppercase, a digit, and punctuation or a symbol, at most 72 bytes.
Log in with that original password. Surrounding configuration whitespace is trimmed.
Leave both blank to disable automatic creation; setting only one fails startup.
The backend creates this user before serving requests only when the username
is absent. Existing users retain their password and role. These are application
credentials, separate from `POSTGRES_USER` and `POSTGRES_PASSWORD`. Compose passes
them to the server on every startup; this works with existing database volumes.
Changing `.env` requires restarting the local binary or recreating the Compose
server (`docker compose up -d --build server`).
All available settings are listed in `.env.example`. The backend loads `.env`
from its working directory; existing environment variables take precedence,
then `.env`, then Go defaults. A missing `.env` is allowed when the environment
supplies the settings. Invalid values fail startup with an error naming the setting.

Compose reads `.env` and passes settings to the containers. Inside Compose, the
server always listens on `0.0.0.0` and connects to `postgres:5432`;
`STELIS_SERVER_HOST`, `STELIS_DATABASE_HOST`, and `STELIS_DATABASE_PORT` in `.env`
apply to local binaries. `STELIS_SERVER_PORT` also controls the published HTTP port.
`POSTGRES_PORT` controls the database port published on the host; if you change it,
set `STELIS_DATABASE_PORT` to match when running a local binary.

The commands below use Docker Desktop's active context without `sudo`. When using
the system Docker Engine, add `sudo` if your user lacks permission to access it.

## Start

```sh
docker compose up -d --build
```

Server: <http://localhost:3611>. `GET /health` returns `{"stelis":"0.0.1"}`.
Edit `server/VERSION` and rebuild to change the backend version. The version is
embedded at build time.
API docs: <http://localhost:3611/docs>. OpenAPI: <http://localhost:3611/openapi.json>.
Database setup runs automatically on first startup.

## Build the standalone backend

The backend and TUI share the root `go.mod`. Build the standalone backend from
the project root:

```sh
go build -o dist/stelis-server ./cmd/server
```

Run the backend from the project root so it can read `.env`:

```sh
./dist/stelis-server
```

Ctrl+C stops the backend; HTTP shutdown allows up to five seconds for active
requests to complete.

The Windows packaging script includes `stelis-server.exe` and `.env.example`.
After extracting, copy `.env.example` to `.env` and edit it, then run the executable
from that directory.

## Log format

The backend writes logs to stdout so IDE consoles use their normal text color.
In text format, only level labels are colored. Set `STELIS_LOG_LEVEL` to `debug`, `info`
(default), `warn`, or `error` to choose the minimum level.
Choose the format with `STELIS_LOG_FORMAT`:

- `ecs` (default): newline-delimited JSON using Elastic Common Schema (ECS) 9.5.0,
  suitable for Elasticsearch.
- `text`: `time - level - [session-id] - message`, with colored levels and no field labels.
  Additional values, such as URLs and request details, follow the message. Missing
  session IDs appear as `[]`. DEBUG is cyan, INFO green, WARN yellow, and ERROR red.

Example text output (the level is colored in the terminal):

```text
2026-11-05 17:08:06.401 - INFO - [] - Starting server http://localhost:3611
2026-11-05 17:08:07.125 - INFO - [session-123] - HTTP request GET /health 200 2ms
```

For Docker Compose, set `STELIS_LOG_FORMAT=text` (or `ecs`) in `.env`, then
recreate the server:

```sh
docker compose up -d --build server
docker compose logs -f server
```

For a local binary, set the environment variable when starting it:

```sh
STELIS_LOG_FORMAT=text ./dist/stelis-server
```

The backend also loads this setting from `.env`. Unsupported formats cause startup to fail with a clear error.

ECS logs include `@timestamp`, `log.level`, `message`,
`ecs.version`, and source location fields. Configure your log collector to parse
the JSON before sending it to Elasticsearch. Error UUIDs are indexed as
`error.id`; an attached diagnostic session identifier appears as `session.id`.
Text logs show the complete error message once and omit the Go error type and UUID.
Failures before logging is configured use a bootstrap ECS logger; startup errors
include the same diagnostic fields as backend errors.

Unexpected Go panics during an HTTP request are logged at ERROR with their cause
and stack trace in the backend's stdout output. For Compose, read them with:

```sh
docker compose logs -f server
```

For a local binary, they appear in the terminal running the backend. The IDE's
SQL console only shows queries executed by the IDE, not backend Go errors.
Ordinary returned errors still need explicit handling; panic recovery cannot
catch ignored error values or panics in separate goroutines.

## Everyday commands

```sh
docker compose logs -f   # Follow logs; Ctrl+C to exit
docker compose ps        # Check status
docker compose down      # Stop; keeps database data
```

## Session lifetime

Set `STELIS_AUTH_SESSION_LIFETIME` in `.env` to a positive Go duration such as
`24h`, `168h`, or `720h`. The default is `24h`. For Compose, recreate the server
after changing it; restart local binaries. New sessions use the new lifetime;
existing session expiry times stay as stored. Login loads all saved AI API keys
for that session, and logout clears them. Keys expire with the login session.
Adding or replacing an API key loads it
immediately for the session that saved it. Log in again after a server restart
to reload previously saved keys.

## Temporary SQL logging

Database trace events are emitted at DEBUG; application failures are still
logged separately at ERROR. Query logging is off by default. To enable
it, set both `STELIS_DATABASE_LOG_QUERIES=true` and `STELIS_LOG_LEVEL=debug` in
`.env`, or override them for the server:

```sh
STELIS_LOG_LEVEL=debug STELIS_DATABASE_LOG_QUERIES=true docker compose up -d --build server
docker compose logs -f server
```

Logs include SQL statements, execution time, process IDs, and command tags such
as `SELECT 1` or `INSERT 0 1`. Failures include a flag and PostgreSQL SQLSTATE
when available. Bound parameter values and raw driver errors are excluded because
they can contain credentials or rejected row contents. Command tags report row
counts; returned row contents are not logged.

To disable logging, recreate the server with the flag set to false:

```sh
STELIS_DATABASE_LOG_QUERIES=false docker compose up -d server
```

Outside Docker, set `STELIS_DATABASE_LOG_QUERIES=true` in `.env` or the environment
before starting the server, and set `STELIS_LOG_LEVEL=debug`. Restart the server
after changing either setting.

## Reapply database setup

Changing `.env` does not update existing database passwords. To apply the current
application credentials and rerun setup while keeping existing rows:

```sh
docker compose up -d postgres
docker compose exec postgres sh -c 'psql -X -U "$POSTGRES_USER" -d postgres -v ON_ERROR_STOP=1 -f /docker-entrypoint-initdb.d/10-setup-db.sql'
```

Setup initializes the current schema and seeds its roles and provider catalog.
It is intended for an empty application database. Rerunning it against the same
schema preserves rows and provider edits, but it does not upgrade older schemas
or convert old data. `CREATE TABLE IF NOT EXISTS` does not alter existing tables.

## Test API connection persistence

The normal Go suite uses isolated test doubles. To also exercise real PostgreSQL
persistence, initialize a test database with the current setup script, and run:

```sh
STELIS_TEST_DATABASE=1 go test ./server/internal/apiconnection -run TestPostgresConnectionLifecycle -count=1
```

The test reads the usual database settings from `.env`, creates a unique test
user, verifies encrypted-key creation/replacement/removal and ownership checks,
and deletes its temporary rows. Configure the host and port for the environment
running the test; from the host, use the published PostgreSQL port.

### Chat storage

The setup script creates chat/message tables and their ownership constraints as
part of the initial schema. New database volumes receive them automatically.
Chat deletion cascades to messages; connection deletion also cascades to its chats.

To test chat ownership, message pagination, atomic turns, concurrent revision
conflicts, and deletion cascades against an initialized test database:

```sh
STELIS_TEST_DATABASE=1 go test ./server/internal/chat -run TestPostgresChatOwnershipAndTurns -count=1
```

Like the connection test, this uses database settings from `.env` and removes its
own temporary rows. Normal provider tests use local mock servers and do not send
requests to paid AI APIs.
