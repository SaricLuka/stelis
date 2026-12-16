# Stelis

## Download

**[Download Stelis](https://saricluka.github.io/stelis/downloads/)** · [Latest release](https://github.com/SaricLuka/stelis/releases/latest)

Choose the terminal UI for your operating system and processor. Each archive includes the same browser frontend and Docker setup for the backend and PostgreSQL. Downloads require GitHub repository access.

[Frontend guide](https://saricluka.github.io/stelis/) · [Admin commands](https://saricluka.github.io/stelis/#admin-commands) · [API reference](https://saricluka.github.io/stelis/#api)

## Install

1. Start [Docker with Compose](https://docs.docker.com/compose/install/) using Linux containers. Extract the archive and open a terminal in the `stelis/` folder.
2. Copy `.env.example` to `.env`. Set different passwords for `POSTGRES_PASSWORD` (database admin) and `STELIS_DATABASE_PASSWORD` (backend). Keep port 3611 and keep the file private.
3. For an initial admin, provide `STELIS_ADMIN_USERNAME` and a single-quoted bcrypt hash in `STELIS_ADMIN_PASSWORD`. Otherwise leave both blank.

## Run after installation

Start both containers from `stelis/` and check [server health](http://127.0.0.1:3611/health) for `{"stelis":"1.3.1"}`.

```sh
docker compose up -d --build --wait
```

Open [Stelis in your browser](http://127.0.0.1:3611/web/) and choose **Register** or **Login**. The backend serves the entire frontend on the API port.

To use a native terminal, launch the UI in the same folder with `./stelis-tui` on Linux or macOS, or `.\stelis-tui.exe` in Windows PowerShell.

Ctrl+C closes the UI. Run `docker compose down` to stop both containers and keep the database.

**Upgrading from v1.2.0:** Docker installs reuse the `stelis-release` database volume. The former native backend used a separate `stelis-native` volume. Its data is not migrated automatically.

## Project structure

| Source directory | Contents |
| --- | --- |
| `cmd/` | Server and terminal UI entry points |
| `web/` | WebAssembly entry point, browser worker, xterm.js client and static build script |
| `server/`, `tui/` | Backend and terminal UI implementations |
| `internal/` | Shared models, JSON contracts and validation rules |
| `scripts/` | Development commands and PostgreSQL setup |
| `release/` | Build script, Dockerfile, Compose configuration and example environment |
| `dist/` | Generated binaries, documentation and release packages |
| `docs/` | [Frontend commands and UML diagrams](docs/frontend.md) and page template |
| `server/cmd/docs/` | Static documentation generator |

## Documentation

The [online guide](https://saricluka.github.io/stelis/) and [OpenAPI schema](https://saricluka.github.io/stelis/openapi.json) are static. [Local API docs](http://127.0.0.1:3611/docs) require a running backend.

## Test and build

```sh
go vet ./...
go test ./...
./release/build.sh       # Optional target: frontend or docker
./release/package.sh     # Create six packages with tar and zip
go run ./server/cmd/docs # Generate dist/docs/
```

Local builds write to `dist/frontend/` and `dist/backend/`. Packages are written to `dist/stelis-*`.
Both binaries accept `--version`. GitHub Actions checks every push.
For a new version, update both `VERSION` files on `main`, then run `git push origin main:release` to publish after checks pass.

## Run from source

Use Bash, Go 1.27.2, Node.js with npm and Docker Compose from the repository root.
On first use, copy `.env.example` to `.env` and set both database passwords.

```sh
./scripts/start.sh      # Build and start the backend, browser frontend and PostgreSQL
./scripts/frontend.sh   # Optional native terminal UI
```

Press Ctrl+C to close the UI. The backend and database keep running.

```sh
./scripts/compose.sh logs -f server   # Follow backend logs
./scripts/stop.sh                     # Stop both containers and keep the data
```

### Browser frontend

Once the server starts, open [Stelis](http://127.0.0.1:3611/web/). Clients need only a browser. For a remote server, use its HTTPS address followed by `/web/`.

The backend serves the [web frontend](web/) and API on the same origin. Each tab runs the Go TUI in a WebAssembly worker. Preferences use local storage and login tokens stay in memory until the session ends. Authentication, chats and data storage still use the backend.

For development outside Docker, run `./web/build.sh` before starting the Go server from the repository root. This builds `dist/frontend/web/` using temporary browser compatibility files for Bubble Tea and the clipboard dependency. Run `node --test web/smoke.test.cjs` with Node.js 22+ to check the built worker offline. Docker and release builds include these assets automatically.
