# ADR 0009: Reload the Go server with air while developing

Status: accepted (2026-12-23)

## Context
Vite reloads the web app on each change, but the Go server had to be rebuilt and restarted by
hand. Go has no reload of its own.

## Decision
- `make dev` runs air next to Vite, on the demo data. air rebuilds `bin/placard` and restarts it.
- The version of air is pinned in the Makefile and run by `go run`: nothing to install, and its
  dependencies stay out of `go.mod`.
- air runs the built binary, not `go run .`, which would turn on PocketBase's dev mode.
- air stops the server with an interrupt, so that PocketBase closes its database.

## Consequences
- air is a development tool only: neither the binary, the image nor the CI use it.
- The first `make dev` downloads and builds air.
- Updating air is a change of its version in the Makefile.
- Rejected alternatives: a `tool` line in `go.mod` (adds all the dependencies of air to ours);
  watchexec or entr (to install on each machine).
