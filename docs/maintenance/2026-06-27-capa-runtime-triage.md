# Capa Runtime Triage - 2026-06-27

## Repository

- GitHub: `capa-cloud/capa`
- Documentation: `https://capa.rxcloud.group/`
- Category: Go runtime/sidecar infrastructure

## Actions Taken

- Added `AGENTS.md` with runtime maintenance rules and safe command entry points.
- Added `.env.example` for local runtime ports/config placeholders.
- Added `DEPLOYMENT.md` for sidecar, Docker, and release checks.

## Validation

- `git diff --check`: passed
- `go test -race ./...`: passed on 2026-07-11.
- `go vet ./...`: passed on 2026-07-11.
- `go build ./...`: passed on 2026-07-11.
- `govulncheck ./...` with Go 1.26.5: no reachable vulnerabilities.
- `docker build -f docker/Dockerfile -t capa-runtime:local .`: passed.
- Container signal/startup smoke test: passed.

## Resolution (2026-07-11)

- Removed incomplete, unreachable HTTP and proxy prototypes that prevented
  whole-repository builds.
- Registered the generated Runtime service with the gRPC server.
- Added configuration validation, bounded idempotent shutdown, and lifecycle
  regression tests.
- Replaced the CentOS 7 runtime image with a statically linked multi-stage image.
- Added CI for tests, vet, and build checks.
