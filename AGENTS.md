# Project organization

- Keep `cmd/server/main.go` focused on configuration, dependency wiring, and process lifecycle.
- Keep one root Go module for the backend and TUI.
- Keep the public backend startup API and dependency wiring in the `server` package.
- Put backend implementation code in responsibility-specific packages under `server/internal/`; do not add Go files directly to `server/internal/`.
- Keep HTTP server setup, route wiring, and middleware in `server/internal/httpserver`, configuration in `server/internal/config`, and terminal UI code in `tui/internal/` when implemented.
- Organize HTTP handlers, services, and repositories by feature under `server/internal/`; add each layer only when needed. Keep health and version handlers in `server/internal/health`.
- Add feature packages such as `chat`, `provider`, and `storage` when implementing those responsibilities; do not scaffold empty packages.
- Keep transport and UI concerns out of application logic, and keep package dependencies acyclic.
- Split growing packages along clear responsibilities rather than creating catch-all `utils`, `helpers`, or `common` packages.
- Keep tests alongside the packages they exercise.
- Keep Huma response `Body` definitions nested in their output structs; initialize the output and then assign its body fields.
- Update the project structure in `README.md` when adding or reorganizing packages.

# Change workflow

- After each change request, review the touched code and nearby call sites for unnecessary complexity, duplication, and unused code before final validation.
- Simplify within the request's scope while preserving intended behavior; avoid speculative abstractions or unrelated rewrites.
- Preserve dedicated route-registration and repository/service dependency-wiring files. Keep intentionally listed dependencies in `go.mod`, including those reserved for future features.
- Preserve complete database model fields during cleanup, including IDs and timestamps, even when individual queries do not use them.
- Run checks appropriate to the changes and report material limitations.

# Commits

- Group changes into focused commits, with each commit covering one coherent purpose.
- Use Conventional Commit prefixes such as `feat:`, `fix:`, `refactor:`, `chore:`, and `docs:`.
- Write concise commit messages describing the change; do not add AI attribution or AI co-author trailers.
- Only create commits when the user requests them, and use the branch they specify.
