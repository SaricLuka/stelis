# Stelis

## Download

**[Choose your frontend and backend](https://saricluka.github.io/stelis/downloads/)** · [All release files](https://github.com/SaricLuka/stelis/releases/tag/release-build)

Select Linux, macOS or Windows and your processor for each component. Choose **Docker** for a containerized backend. Downloads require GitHub repository access.

[Frontend guide](https://saricluka.github.io/stelis/) · [Admin commands](https://saricluka.github.io/stelis/#admin-commands) · [API reference](https://saricluka.github.io/stelis/#api)

## Install

1. Extract the packages into separate folders. Start [Docker with Compose](https://docs.docker.com/compose/install/) using Linux containers. Docker Desktop must be able to mount the backend folder.
2. In the backend folder, copy `.env.example` to `.env`. Set different passwords for `POSTGRES_PASSWORD` (database admin) and `STELIS_DATABASE_PASSWORD` (backend). Keep port 3611 for the frontend.
3. For an initial admin, provide `STELIS_ADMIN_USERNAME` and a single-quoted bcrypt hash in `STELIS_ADMIN_PASSWORD`. Otherwise leave both blank. Keep `.env` private.

Native and Docker backends use separate database volumes. If you already use the full archive, choose **Docker** to keep using its database.

## Run after installation

Run the command for your backend package in its folder.

| Backend | Start |
| --- | --- |
| Linux or macOS | `docker compose up -d --wait` then `./stelis-server` |
| Windows PowerShell | `docker compose up -d --wait` then `.\stelis-server.exe` |
| Docker | `docker compose up -d --build --wait` |

Check [server health](http://127.0.0.1:3611/health) for `{"stelis":"1.2.0"}`. In another terminal on the same computer, open the frontend folder and run `./stelis-tui` or `.\stelis-tui.exe` on Windows. Choose **Register** or **Login**.

Press Ctrl+C to close a native process. Run `docker compose down` in the backend folder to stop containers and keep the data.

The [full archive](https://github.com/SaricLuka/stelis/releases/download/release-build/stelis-release.tar.gz) still works with the Docker instructions above. Run Compose from `release/` and find the frontend under `dist/frontend/<os>-<arch>/` (`darwin` for macOS).

## Project structure

| Source directory | Contents |
| --- | --- |
| `cmd/` | Server and terminal UI entry points |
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
./release/build.sh       # Optional target: frontend, backend or docker
./release/package.sh     # Package a full build with tar and zip
go run ./server/cmd/docs # Generate dist/docs/
```

Local builds write to `dist/frontend/` and `dist/backend/`. Packages are written to `dist/stelis-*`.
Both binaries accept `--version`. GitHub Actions checks every push.
Push `main` to `release` with `git push origin main:release` to publish the build and documentation after checks pass.

## Run from source

Use Bash, Go 1.27.2 and Docker Compose from the repository root.
On first use, copy `.env.example` to `.env` and set both database passwords.

```sh
./scripts/start.sh      # Start the backend and PostgreSQL in Docker
./scripts/frontend.sh   # Launch the terminal UI locally
```

Press Ctrl+C to close the UI. The backend and database keep running.

```sh
./scripts/compose.sh logs -f server   # Follow backend logs
./scripts/stop.sh                     # Stop both containers and keep the data
```
