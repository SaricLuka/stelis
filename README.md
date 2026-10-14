# stelis
Modern, quick and easy interface for AI.

## Project structure

```text
cmd/
  server/main.go       Server entry point and dependency wiring
  tui/main.go          Terminal interface entry point
internal/
  config/             Configuration loading and validation
  server/             HTTP server, routes, and handlers
resources/
  config/             Runtime configuration files
scripts/              Build and development scripts
docs/                 Project documentation
```

Keep executable entry points small. Application code belongs in named packages
under `internal`, grouped by responsibility rather than collected at its root.

As features are implemented, add packages such as `chat` for conversation logic,
`provider` for AI integrations, `storage` for persistence, and `tui` for terminal
screens. Create packages when they have code to own, and split larger packages
into focused subpackages when their responsibilities become distinct.

HTTP handlers and terminal screens call application logic. Application logic
should not depend on HTTP or terminal UI packages. Internal packages may import
each other, but imports must remain acyclic. Avoid catch-all packages such as
`utils`, `helpers`, or `common`; keep helpers with the feature that uses them.
