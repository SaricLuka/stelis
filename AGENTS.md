# Project organization

- Keep `cmd/server/main.go` focused on configuration, dependency wiring, and process lifecycle.
- Keep one root Go module for the backend and TUI.
- Keep the public backend startup API and dependency wiring in the `server` package.
- Put backend implementation code in responsibility-specific packages under `server/internal/`; do not add Go files directly to `server/internal/`.
- Keep HTTP server setup, route wiring, and middleware in `server/internal/httpserver`, configuration in `server/internal/config`, and terminal UI code in `tui/internal/` when implemented.
- Organize HTTP handlers, services, and repositories by feature under `server/internal/`; add each layer only when needed. Keep health and version handlers in `server/internal/health`.
- Give every endpoint an explicit feature tag with `huma.OperationTags` at route registration, before the final `httpaccess` option. Reuse `Auth`, `API Connections`, `API Providers`, and `Health` for existing features; add clear feature tags for new ones. Go package names do not automatically group API documentation.
- Add feature packages such as `chat`, `provider`, and `storage` when implementing those responsibilities; do not scaffold empty packages.
- Keep transport and UI concerns out of application logic, and keep package dependencies acyclic.
- Split growing packages along clear responsibilities rather than creating catch-all `utils`, `helpers`, or `common` packages.
- Keep tests alongside the packages they exercise.
- Keep Huma response `Body` wrappers in backend handlers. For object bodies, keep the definition nested in the output struct and embed the shared contract when appropriate; array bodies can use shared slice contracts directly. Initialize the output and then assign its body fields or array.
- Update the project structure in `README.md` when adding or reorganizing packages.

# Shared models and API contracts

- Keep application entity models in root `internal/models` so backend features and the Go frontend/TUI share the same definitions and meaning. Organize them by responsibility, such as `auth.go` and `apiconnection.go`.
- Keep reusable JSON request and response payload types in root `internal/contracts`, including validation and documentation tags on request fields. Import these types directly instead of duplicating them or adding feature-local aliases.
- Keep both shared packages independent of Huma, backend implementation packages, and UI packages. Frontends decode the contents of a Huma response's `Body`, not its backend wrapper.
- Keep Huma-specific input/output wrappers, path parameter binding, and HTTP behavior in backend adapters. Use the shared contracts inside those wrappers.
- Exclude password hashes, session token hashes, and encrypted API credentials from JSON with `json:"-"`; do not expose them in responses or logs.
- Keep the README's project structure and shared-contract guidance aligned with these conventions when adding or moving types.

# AI API connections and providers

- Keep connection management in `server/internal/apiconnection`, using the existing `api` and `api_provider` tables. Scope every connection read, update, and delete to the authenticated user, including admin requests; return HTTP 404 for missing or unowned connections.
- Return plain JSON arrays for successful connection list, get, create, and update responses. A single connection is a one-item array; an empty list is `[]`. Delete returns HTTP 204 without a body. Return provider choices as a plain array too.
- Require a positive `providerId` referencing the database catalog. Let users select it through `GET /api-providers`; connection input must not accept custom URLs or URL overrides. Provider URLs belong to the catalog. Keep the admin endpoint for adding providers tracked in TODO until implemented.
- Maintain provider presets in `scripts/setup-db.sql` with conflict handling that preserves existing entries and administrator edits. Document when an existing database needs setup rerun; adding seed SQL does not update a running database automatically.
- Encrypt nonempty API keys before persistence using a verified account password and a password-based authenticated encryption format with fresh randomness; never use the bcrypt hash as the encryption key. Keep encryption code with the connection feature and runtime AI requests separate.
- On connection update, omitted/null tokens preserve the key for the same provider; an empty token removes it. Changing providers clears the old key unless a new key is supplied. Return only `hasToken` as credential status.
- Exclude query arguments and raw database errors from SQL tracing because they can contain ciphertext, password hashes, or rejected row contents. Use explicit guarded migrations for provider/schema changes in existing databases.

# Input validation

- Keep reusable input rules in root `internal/validations` so the backend and Go TUI share them; do not import Huma or UI packages there.
- Use `go-playground/validator` tags on input fields. Put each reusable rule and its messages in a responsibility-specific file such as `username.go` or `password.go`.
- Register custom string rules with `registerField` in the rule file's `init` function. Register supporting checks with `register`, and use `checkRules` for lists of checks and messages. Complete registration before validation starts; do not mutate the shared validator at request time.
- Keep `internal/validations/validator.go` generic. Do not add rule-specific registration calls, switch cases, or messages there.
- Return precise messages for independent failures, including separate username length and character checks. Keep the bcrypt password limit in bytes, not Unicode character count.
- Use `*httpinput.Input[BodyType]` for Huma handlers with validated struct bodies; Huma calls its shared resolver automatically. Do not duplicate resolver/error-conversion code in feature handlers.
- Keep Huma error conversion in `server/internal/httpinput` and input normalization in `server/internal/httpserver`. Do not put HTTP concerns in shared validation rules or application services.
- The HTTP middleware trims surrounding Unicode whitespace from query values and JSON strings, including passwords, before server-side validation.
- Keep `doc` descriptions accurate: Huma does not derive OpenAPI constraints from go-playground tags. Test rule behavior alongside each validation package and HTTP error behavior at the adapter/handler boundary.

# Terminal UI

- Use Charm Huh for forms and confirmations and Bubbles for lists. Reuse shared screen styling and let the components handle focus, field navigation, validation display, and submission.
- Give each screen its own file and keep its keys, commands, and loading and error state there. Keep the root Bubble Tea model focused on active-screen routing and global events.
- Keep screen models and navigation in `tui/internal/screens`. Keep reusable layout, shortcuts, list rendering, and form adapters in `tui/internal/components`. Components must not depend on screen models.
- Use DTOs from `internal/contracts` and rules from `internal/validations` directly. Keep request completion messages private to the screen that handles them.
- Use `components.FieldValidator` to adapt shared string rules to Huh and display their messages together.
- Validate and submit login credentials as entered. Leave HTTP normalization to the server.
- Use the same key bindings for input and footer labels.
- Keep HTTP headers, status checks, and JSON decoding in `backend/client.go`. Keep endpoint methods in their feature files. Use lowercase, unpunctuated Go errors and add user-facing context in the screen.
- Run backend calls in Bubble Tea commands. Scope completion messages to the screen instance that started the request so late replies cannot update a reopened screen.
- Comment on non-obvious library behavior and constraints, such as measuring terminal columns or sanitizing text from the server. Use descriptive names and straightforward control flow for the rest.
- Check backend availability when the user selects Login. Open the credentials form only after the health check succeeds and provide Retry and Back on failure.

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

# Publishing a release

- Keep generated files under the ignored root `dist/`. The frontend and backend builds go in `dist/frontend/` and `dist/backend/`, the Pages site in `dist/docs/`, and the six platform packages in `dist/stelis-*`. Keep source Docker files and the build script in `release/`.
- Only the terminal UI differs by platform. Every package includes the same Docker Compose setup, both Linux server architectures and PostgreSQL initialization SQL. Never package a real `.env` file.
- For a requested version change, update `server/VERSION`, `tui/VERSION` and the README health response together. Run `go vet ./...`, `go test ./...`, `./release/build.sh`, `./release/package.sh` and `go run ./server/cmd/docs` from the repository root.
- When the user requests publication, fetch `origin`, check branch state and commit the reviewed changes on `main`. Promote the same commit with a fast-forward only. Stop on divergence and never force-push.

```sh
git push origin main
git switch release
git merge --ff-only main
git push origin release
git switch main
```

- Verify that both remote branches point to the intended commit. Check the GitHub Actions runs for both pushes. Every push runs tests. The `release` push publishes a versioned GitHub release and GitHub Pages. Each new release commit needs an unused `v<version>` tag. Rerunning the same commit can resume Pages deployment. Verify that every download selector links to an uploaded asset and check the published version and OpenAPI schema.
