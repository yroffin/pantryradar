# ADR 0002: Go: clean architecture enforced by a test

Status: accepted (2026-12-23)

## Context
Part of the code is written by AI agents. PocketBase makes it easy to put a rule in a route
or in a hook, where it can only be tested with a database. A rule written only in AGENTS.md
gets forgotten.

## Decision
| Package          | Contains                                            | May import                          |
|------------------|-----------------------------------------------------|-------------------------------------|
| `domain`         | entities, rules, ports (interfaces), domain errors  | standard library, without I/O       |
| `application`    | use cases                                           | `domain`, standard library, without I/O |
| `infrastructure` | PocketBase, IMAP, receipt parser, routes, settings  | the layers above, any library       |
| `main.go`        | composition root                                    | everything                          |

- `internal/architecture` parses the imports and fails on a violation, on any other package
  under `internal/`, and proves on fake files that it catches them.
- A use case receives its ports through its constructor.
- `domain` and `application` never see a PocketBase type.
- The gate is `make check`: gofmt, `go vet`, `go test`, then `tsc` and vitest for the web app.
- Weakening the check needs a new ADR.

## Consequences
- Rules are tested in milliseconds, without a database.
- PocketBase can be updated, or replaced, by changing `infrastructure/pocketbase` and
  `infrastructure/httpapi`.
- Cost: ports, fakes and some mapping. Accepted, it is cheap for agents to write.
- Limit: the test checks imports, not intent. Review still watches for rules in routes.
