# Stelis

1. Start Docker with Compose and Linux containers. Open a terminal in this folder.
2. On first installation, copy `.env.example` to `.env`. Set different passwords for
   `POSTGRES_PASSWORD` and `STELIS_DATABASE_PASSWORD`. Keep the file private.
3. Run `docker compose up -d --build --wait` to start the backend and PostgreSQL.
4. Open [Stelis](http://127.0.0.1:3611/web/) in your browser and choose Register or Login.
   The server hosts the web app. You can also launch the native terminal UI with `./stelis-tui` on Linux or macOS, or
   `.\stelis-tui.exe` in Windows PowerShell.

Press Ctrl+C to close the terminal UI. Run `docker compose down` to stop both
containers and keep the database. Restart them with `docker compose up -d --wait`.

[User guide](https://saricluka.github.io/stelis/) · [Server health](http://127.0.0.1:3611/health)
