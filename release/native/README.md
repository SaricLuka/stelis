# Stelis backend

Use Docker Compose with Linux containers for PostgreSQL. Open a terminal in
this folder. On Windows, use PowerShell.

1. Copy `.env.example` to `.env`. Set different values for `POSTGRES_PASSWORD`
   and `STELIS_DATABASE_PASSWORD`. If port 5432 is busy, add `STELIS_DATABASE_PORT=5433`.
2. Run `docker compose up -d --wait`. The first start initializes the database.
3. Run `./stelis-server` on Linux or macOS, or `.\stelis-server.exe` on Windows.
4. Check <http://127.0.0.1:3611/health> and launch the Stelis frontend on this computer.

Press Ctrl+C to stop the backend. Run `docker compose down` to stop PostgreSQL
and keep its data. This package uses the `stelis-native` Docker project.
