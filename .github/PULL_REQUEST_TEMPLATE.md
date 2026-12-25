## What and why

<!-- What does this change, and what problem does it solve? Link the issue: Fixes #123 -->

## Checklist

- [ ] `go test -race ./...` and `golangci-lint run ./...` pass
- [ ] New behavior has a test, security-relevant behavior always
- [ ] A new setting is in `internal/config/config.go`, `docker-compose.yml`, `.env.example` and the guide
- [ ] User-visible changes are in `CHANGELOG.md` under `Unreleased`
