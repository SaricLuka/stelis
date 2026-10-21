# Project organization

- Keep `cmd/<program>/main.go` focused on configuration, dependency wiring, and process lifecycle.
- Put application code in responsibility-specific packages under `internal/`; do not add Go files directly to `internal/`.
- Keep HTTP server setup and route wiring in `internal/server`, configuration in `internal/config`, and terminal UI code in `internal/tui` when implemented.
- Organize HTTP handlers, services, and repositories by feature under `internal/`; add each layer only when needed. Keep health and version handlers in `internal/health`.
- Add feature packages such as `chat`, `provider`, and `storage` when implementing those responsibilities; do not scaffold empty packages.
- Keep transport and UI concerns out of application logic, and keep package dependencies acyclic.
- Split growing packages along clear responsibilities rather than creating catch-all `utils`, `helpers`, or `common` packages.
- Keep tests alongside the packages they exercise.
- Update the project structure in `README.md` when adding or reorganizing packages.

# Commits

- Group changes into focused commits, with each commit covering one coherent purpose.
- Use Conventional Commit prefixes such as `feat:`, `fix:`, `refactor:`, `chore:`, and `docs:`.
- Write concise commit messages describing the change; do not add AI attribution or AI co-author trailers.
- Only create commits when the user requests them, and use the branch they specify.
