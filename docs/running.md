# Running Stelis

Requires Docker Compose. Run commands from the project root.

## Start

```sh
sudo docker compose up -d --build
```

Server: <http://localhost:3611>. `GET /health` returns `{"stelis":"0.0.1"}`.
Edit the root `VERSION` file to change the backend version.
API docs: <http://localhost:3611/docs>. OpenAPI: <http://localhost:3611/openapi.json>.
Database setup runs automatically on first startup.

## Everyday commands

```sh
sudo docker compose logs -f   # Follow logs; Ctrl+C to exit
sudo docker compose ps        # Check status
sudo docker compose down      # Stop; keeps database data
```

## Session lifetime

Set `auth.session_lifetime` in `resources/config/config.yaml` to a positive Go
duration such as `30m`, `24h`, or `168h`. The default is `24h`. Override it with
`STELIS_AUTH_SESSION_LIFETIME`; for Compose, set it in `.env` and recreate the
server. Restart the server after changing the setting. New sessions use the new
lifetime; existing session expiry times stay as stored.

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
