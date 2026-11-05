# Running Stelis

The container setup requires Docker Compose; local builds require Go.
Run commands from the project root.

## Start

```sh
sudo docker compose up -d --build
```

Server: <http://localhost:3611>. `GET /health` returns `{"stelis":"0.0.1"}`.
Edit `server/VERSION` for the backend or `tui/VERSION` for the frontend, then
rebuild the corresponding binary. Versions are embedded at build time. The
combined binary reports both versions on startup.
API docs: <http://localhost:3611/docs>. OpenAPI: <http://localhost:3611/openapi.json>.
Database setup runs automatically on first startup.

## Build separate binaries

The backend and TUI share the root `go.mod`. Build them independently from the
project root:

```sh
go build -o dist/stelis-server ./cmd/server
go build -o dist/stelis-tui ./cmd/tui
```

The standalone TUI currently logs a placeholder message and waits for Ctrl+C. Run the backend from the project
root so it can read `server/resources/config/config.yaml`:

```sh
./dist/stelis-server
```

## Build the combined binary

```sh
go build -o dist/stelis ./cmd/stelis
./dist/stelis
```

Run from the project root so the binary can read
`server/resources/config/config.yaml`. This starts the backend and the TUI placeholder
in the same process. The TUI currently logs a message and waits for cancellation;
terminal screens are not implemented yet. Ctrl+C stops both components. A failure
in either component also stops the other; HTTP shutdown allows up to five seconds
for active requests to complete. The backend still needs PostgreSQL configured
as described above.

The Windows packaging script builds and includes all three executables.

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

Query logging is off by default. To enable it for the server:

```sh
sudo env STELIS_DATABASE_LOG_QUERIES=true docker compose up -d --build server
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
the server after changing the setting.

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
