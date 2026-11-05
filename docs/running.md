# Running Stelis

The container setup requires Docker Compose; local builds require Go.
Run commands from the project root.

## Start

```sh
sudo docker compose up -d --build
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

Run the backend from the project root so it can read `server/resources/config/config.yaml`:

```sh
./dist/stelis-server
```

Ctrl+C stops the backend; HTTP shutdown allows up to five seconds for active
requests to complete.

The Windows packaging script includes the backend executable and its configuration.

## Log format

The backend writes logs to stderr. Set `STELIS_LOG_LEVEL` to `debug`, `info`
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

Local binaries read logging settings from environment variables. Unsupported formats cause startup to fail with a clear error.

ECS logs include `@timestamp`, `log.level`, `message`,
`ecs.version`, and source location fields. Configure your log collector to parse
the JSON before sending it to Elasticsearch. Error UUIDs are indexed as
`error.id`; an attached diagnostic session identifier appears as `session.id`.
Text logs show the complete error message once and omit the Go error type and UUID.
Failures before logging is configured use a bootstrap ECS logger; startup errors
include the same diagnostic fields as backend errors.

## Everyday commands

```sh
sudo docker compose logs -f   # Follow logs; Ctrl+C to exit
sudo docker compose ps        # Check status
sudo docker compose down      # Stop; keeps database data
```

## Session lifetime

Set `auth.session_lifetime` in `server/resources/config/config.yaml` to a positive Go
duration such as `30m`, `24h`, or `168h`. The default is `24h`. Override it with
`STELIS_AUTH_SESSION_LIFETIME`; for Compose, set it in `.env` and recreate the
server. Restart the server after changing the setting. New sessions use the new
lifetime; existing session expiry times stay as stored.

## Temporary SQL logging

Database logs are emitted at DEBUG. Query logging is off by default. To see
database logs, enable both query logging and the DEBUG level:

```sh
sudo env STELIS_LOG_LEVEL=debug STELIS_DATABASE_LOG_QUERIES=true docker compose up -d --build server
sudo docker compose logs -f server
```

Logs forward pgx trace details to the application logger, including SQL statements,
bound parameter values, execution time, errors, and command tags such as `SELECT 1`
or `INSERT 0 1`. Command tags report row counts; returned row contents are not
included by pgx tracing. pgx truncates long string and byte parameters.

To disable logging, recreate the server with the flag set to false:

```sh
sudo env STELIS_DATABASE_LOG_QUERIES=false docker compose up -d server
```

Outside Docker, set `STELIS_DATABASE_LOG_QUERIES=true` before starting the server,
or set `database.log_queries: true` in `server/resources/config/config.yaml`. Restart
the server after changing the setting. Set `STELIS_LOG_LEVEL=debug` as well.

## Reapply database setup

Changing `.env` does not update existing database passwords. To apply the current
application credentials and rerun setup while keeping existing rows:

```sh
sudo docker compose up -d postgres
sudo docker compose exec postgres sh -c 'psql -X -U "$POSTGRES_USER" -d postgres -v ON_ERROR_STOP=1 -f /docker-entrypoint-initdb.d/10-setup-db.sql'
```

Existing table changes require migrations.

If your database was initialized with the old `"user"` table name, run this once
against the application database before starting the updated backend:

```sh
sudo docker compose exec postgres sh -c 'psql -X -U "$POSTGRES_USER" -d "$STELIS_DATABASE_NAME" -v ON_ERROR_STOP=1' <<'SQL'
BEGIN;
ALTER TABLE public."user" RENAME TO users;
ALTER INDEX public.user_role_id_idx RENAME TO users_role_id_idx;
COMMIT;
SQL
```

The rename preserves existing rows, triggers, and foreign key references.
