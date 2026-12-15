# Stelis

## Download

**[Download Stelis for Linux, Windows and macOS](https://github.com/SaricLuka/stelis/releases/download/release-build/stelis-release.tar.gz)** · [Release details](https://github.com/SaricLuka/stelis/releases/tag/release-build)

[Frontend guide](https://saricluka.github.io/stelis/) · [Admin commands](https://saricluka.github.io/stelis/#admin-commands) · [API reference](https://saricluka.github.io/stelis/#api)

## Install

### 1. Extract the download

Start [Docker with Compose](https://docs.docker.com/compose/install/) using Linux containers.
Open a terminal in the download folder (PowerShell on Windows).

```sh
tar -xzf stelis-release.tar.gz
cd release
cp .env.example .env
```

### 2. Configure the environment

Open `.env` in the current folder (`release/`) with a text editor. Keep it private.
Shell variables override values in this file.

- Set different passwords for `POSTGRES_PASSWORD` (database admin) and `STELIS_DATABASE_PASSWORD` (backend).
- Keep `STELIS_SERVER_PORT=3611` for the terminal UI.
- To create an initial admin, set `STELIS_ADMIN_USERNAME` and put a single-quoted bcrypt hash in `STELIS_ADMIN_PASSWORD`. Otherwise, leave both blank.

### 3. Build the backend image

Save `.env`, then run this once from `release/`.

```sh
docker compose build server
```

## Run after installation

With Docker running, start PostgreSQL and the backend from `release/`.

```sh
docker compose up -d --wait
```

Open [server health](http://127.0.0.1:3611/health). You should see `{"stelis":"1.0.0"}`.

### Launch the terminal UI

Run the command for your computer from `release/`.

| System | Intel or AMD (x64) | ARM64 (including Apple silicon) |
| --- | --- | --- |
| Linux | `./dist/frontend/linux-amd64/stelis-tui` | `./dist/frontend/linux-arm64/stelis-tui` |
| macOS | `./dist/frontend/darwin-amd64/stelis-tui` | `./dist/frontend/darwin-arm64/stelis-tui` |
| Windows PowerShell | `.\dist\frontend\windows-amd64\stelis-tui.exe` | `.\dist\frontend\windows-arm64\stelis-tui.exe` |

Choose **Register** or **Login**. Ctrl+C closes the UI. To reopen it, repeat the UI command.

To stop the backend and PostgreSQL, run `docker compose down` in `release/`. Database data persists.

## Project structure

| Source directory | Contents |
| --- | --- |
| `cmd/` | Server and terminal UI entry points |
| `server/`, `tui/` | Backend and terminal UI implementations |
| `internal/` | Shared models, JSON contracts and validation rules |
| `scripts/` | PostgreSQL setup and Windows build |
| `release/` | Build script, Compose files and generated `dist/` |
| `docs/` | [Frontend commands and UML diagrams](docs/frontend.md) and page template |
| `server/cmd/docs/` | Static documentation generator |

## Documentation

The [online guide](https://saricluka.github.io/stelis/) and [OpenAPI schema](https://saricluka.github.io/stelis/openapi.json) are static. [Local API docs](http://127.0.0.1:3611/docs) require a running backend.

## Test and build

From the repository root with Go 1.27.2 and Bash installed, run the following commands.

```sh
go vet ./...
go test ./...
./release/build.sh       # Optionally specify frontend or backend
go run ./server/cmd/docs # Generate dist/docs/
```

Both binaries accept `--version`. GitHub Actions checks every push.
Push `main` to `release` with `git push origin main:release` to publish the build and documentation after checks pass.
