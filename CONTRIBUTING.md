# Contributing to gitindex

Bug reports, ideas and pull requests are welcome. For larger changes, open an
[issue](https://github.com/arumes31/gitindex/issues/new/choose) first so we can agree on the approach.
Report security problems as described in [SECURITY.md](SECURITY.md).

## Set up

You need Git and either Docker or Go 1.27.5+. Start the app with
`docker compose up -d --build`, or run it
[without Docker](guides/operations-guide.md#local-development-without-docker).

## Test and lint

Tests need neither Redis nor network access. With Docker only:

```bash
docker run --rm -v "$PWD:/src" -w /src golang:1.27.5 go test -race ./...
docker run --rm -v "$PWD:/src" -w /src golangci/golangci-lint:v2.14.0 golangci-lint run ./...
```

With a local toolchain, run `go fmt ./...`, `go vet ./...`, `go test -race ./...` and
`golangci-lint run ./...`.

## Open a pull request

1. Branch from `main`. It only changes through pull requests.
2. Keep the change small, and add a test for new behavior.
3. Use [Conventional Commits](https://www.conventionalcommits.org/), for example
   `fix(security): reject zoned IPv6 addresses`.
4. Add user-visible changes to `CHANGELOG.md` under `Unreleased`.
5. CI must be green before the merge.

The [coding standards](guides/operations-guide.md#coding-standards) list the rules for
errors, logging, HTTP clients and the frontend.

By contributing you agree that your work is released under the [MIT license](LICENSE)
and that you follow the [code of conduct](CODE_OF_CONDUCT.md).
