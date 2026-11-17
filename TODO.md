# TODO

## My tasks

- [x] Add registration with bcrypt password hashing and the default user role.
- [x] Validate request parameters for login and future endpoints.
- [x] Authenticate requests using sessions, reject expired tokens, and add logout.
- [x] Add reusable public, user, and admin route access policies.
- [x] Manage API connection settings with CRUD and provider choices.
- [x] Catalog API protocols, list them through GET /api-protocols, and let admins assign providers by protocol ID.
- [x] Add synchronous AI chat endpoints and model listing.
- [x] Add admin endpoints to list and delete users, change user roles, list sessions by user ID and revoke sessions, add API providers, and list roles.

- [x] Encrypt API keys with a verified account password and exclude them from logs/responses.
- [ ] Mask API keys in the UI.
- [x] Load AI API keys on login and after saving them in the current session; clear them on logout or session expiry (24 hours by default).
- [ ] Re-encrypt API keys when changing account passwords.
- [x] Add simple AI request timeouts.
- [ ] Add AI rate limits.
- [ ] Add streaming AI replies.
- [ ] Add explicit generation cancellation endpoints and UI controls.
- [ ] Add generation status checks for pending, completed, failed, and cancelled replies.
- [x] Create, list, reopen through message history, and delete chats with ownership checks.
- [ ] Show messages, replies, loading states, and errors.

- [ ] Test auth success/failure, permissions, news, APIs, service failures, uploads, and mobile layouts; record expected/actual results.
- [ ] Document requirements, dependencies, config, database setup, installation, and startup in README.
- [ ] Document roles, all endpoints with examples/errors, integrations, test results, and AI-tool usage.
- [ ] Submit source, DB scripts/demo data, ER diagram, screenshots, paper, slides, and repo link via LMS; share test credentials privately.
- [ ] Demo the public UI, roles, CMS, access controls, internal/external APIs, errors, database, and code structure.
