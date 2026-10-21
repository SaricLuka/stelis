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

## Reapply database setup

Changing `.env` does not update existing database passwords. To apply the current
application credentials and rerun setup while keeping existing rows:

```sh
sudo docker compose up -d postgres
sudo docker compose exec postgres sh -c 'psql -X -U "$POSTGRES_USER" -d postgres -v ON_ERROR_STOP=1 -f /docker-entrypoint-initdb.d/10-setup-db.sql'
```

Existing table changes require migrations.
