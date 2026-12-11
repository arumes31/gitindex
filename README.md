<p align="center">
  <img src="./assets/readme/hero.svg" width="100%" alt="gitindex: every public repository of a GitHub user, mirrored with its README on your own domain">
</p>

<p align="center">
  <a href="https://github.com/arumes31/gitindex/actions/workflows/go.yml"><img src="https://github.com/arumes31/gitindex/actions/workflows/go.yml/badge.svg" alt="Go build and test status"></a>
  <a href="https://github.com/arumes31/gitindex/actions/workflows/golangci-lint.yml"><img src="https://github.com/arumes31/gitindex/actions/workflows/golangci-lint.yml/badge.svg" alt="golangci-lint status"></a>
  <a href="https://github.com/arumes31/gitindex/actions/workflows/gosec.yml"><img src="https://github.com/arumes31/gitindex/actions/workflows/gosec.yml/badge.svg" alt="gosec status"></a>
  <a href="https://github.com/arumes31/gitindex/actions/workflows/govulncheck.yml"><img src="https://github.com/arumes31/gitindex/actions/workflows/govulncheck.yml/badge.svg" alt="govulncheck status"></a>
  <a href="https://github.com/arumes31/gitindex/actions/workflows/gitsecret.yml"><img src="https://github.com/arumes31/gitindex/actions/workflows/gitsecret.yml/badge.svg" alt="Gitleaks status"></a>
  <a href="https://github.com/arumes31/gitindex/actions/workflows/ghcr.yml"><img src="https://github.com/arumes31/gitindex/actions/workflows/ghcr.yml/badge.svg" alt="Container image build status"></a>
  <br>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.27.5-00ADD8?logo=go&logoColor=white" alt="Go 1.27.5"></a>
  <a href="https://github.com/arumes31/gitindex/pkgs/container/gitindex"><img src="https://img.shields.io/badge/ghcr.io-arumes31%2Fgitindex-2496ED?logo=docker&logoColor=white" alt="Container image on ghcr.io"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-green.svg" alt="MIT license"></a>
</p>

# gitindex

**gitindex** is a small Go web app that lists every public repository of a
GitHub user and mirrors each repository's README on its own page. It exists so
search engines can index your projects under your own domain.

**Live example:** <https://gitindex.reitetschlaeger.com/> (the default
configuration points at [`github.com/arumes31`](https://github.com/arumes31)).

```bash
git clone https://github.com/arumes31/gitindex.git && cd gitindex
docker compose up -d --build
```

## Technology Stack

| Layer | Technology | Version |
|-------|------------|---------|
| Language | [Go](https://go.dev/) standard library `net/http` router, `html/template`, `embed` | 1.27.5 |
| Markdown | [goldmark](https://github.com/yuin/goldmark) with GitHub Flavored Markdown | 1.8.7 |
| HTML sanitizer | [bluemonday](https://github.com/microcosm-cc/bluemonday) | 1.0.27 |
| Cache | [Redis](https://redis.io/) through [go-redis](https://github.com/redis/go-redis) | Redis 7, go-redis 9.23.0 |
| HTML parsing | `golang.org/x/net/html` | 0.62.0 |
| Frontend | Server-rendered templates, one CSS file, vanilla JS; no framework, no CDN | |
| Runtime image | `gcr.io/distroless/static-debian12:nonroot` (multi-stage build, pinned by digest) | |
| Deployment | Docker Compose (app and Redis), image published to GHCR | |

## Project Architecture

```mermaid
flowchart LR
    B[Browser] -->|HTML, CSS, /img| A["gitindex (Go, :6541)"]
    A -->|repo list, PR counts: token| G[GitHub API]
    A -->|README: anonymous| G
    A -->|"README images (https only, public IPs only)"| W[Image hosts]
    A <-->|repo list, rendered READMEs, images| R[(Redis)]
```

- The browser only ever talks to gitindex. README images are fetched by the
  server and re-served from `/img`, so a strict `Content-Security-Policy`
  (`default-src 'none'`) can forbid every third-party origin.
- A background job refreshes the repository list. Pages are served from Redis;
  if Redis is down the app keeps working and refetches from GitHub.
- READMEs are fetched without the token, so GitHub itself confirms a repository
  is public when its README is fetched. That happens on a cache miss: a README
  already in the cache is still served after its repository turns private,
  until the entry expires (`README_TTL`, 24h by default and at minimum).

### Routes

| Method | Path | Purpose |
|--------|------|---------|
| `GET` | `/` | Repository index |
| `GET` | `/repo/{name}` | A single repo with its rendered README |
| `GET` | `/img?u=<url>&s=<hmac>` | Same-origin, SSRF-guarded image proxy (signed URLs only) |
| `GET` | `/impressum` | Legal notice (Impressum) |
| `GET` | `/datenschutz` | Privacy policy (Datenschutz) |
| `GET` | `/robots.txt` | Robots policy |
| `GET` | `/sitemap.xml` | Dynamic sitemap |
| `GET` | `/healthz` | Liveness/readiness probe |
| `GET` | `/static/*` | Embedded CSS / static assets |

## Getting Started

### Prerequisites

- Docker with Compose, or Go 1.27.5+ and a Redis instance.
- Recommended: a GitHub token (classic, `public_repo` scope). Without it the
  GitHub API allows 60 requests per hour; with it 5000.

### Quick start (Docker Compose)

The bundled [`docker-compose.yml`](docker-compose.yml) runs the app and its
Redis cache with working defaults:

```bash
git clone https://github.com/arumes31/gitindex.git
cd gitindex
cp .env.example .env   # pins the host port to 6541; set GITHUB_TOKEN, SITE_URL, IMPRESSUM_*
docker compose up -d --build
```

Open <http://localhost:6541>; the health probe is `/healthz`. Without a `.env`
(or `APP_PORT`), Compose publishes a random host port; print it with
`docker compose port app 6541`.

### Run the prebuilt image (GHCR)

Every push to `main` that changes more than documentation, and every `v*.*.*`
tag, publishes `ghcr.io/arumes31/gitindex`. Image tags: `main`, `X.Y.Z` / `X.Y`
(from Git tag `vX.Y.Z`, without the `v`), and `sha-<commit>` for pinning.

<details>
<summary><code>docker run</code> and Compose examples</summary>

#### Option A — `docker run` (app + your own Redis)

```bash
# Redis (or point REDIS_ADDR at an existing instance)
docker run -d --name gitindex-redis redis:7-alpine

docker run -d --name gitindex \
  -p 6541:6541 \
  --link gitindex-redis:redis \
  -e GITHUB_USER=arumes31 \
  -e GITHUB_TOKEN=ghp_xxx \
  -e SITE_URL=https://projects.example.com \
  -e REDIS_ADDR=redis:6379 \
  ghcr.io/arumes31/gitindex:main
```

#### Option B — Compose using the prebuilt image (no local build)

Drop this into a `docker-compose.yml` to run the published image instead of
building from source:

```yaml
services:
  app:
    image: ghcr.io/arumes31/gitindex:main
    restart: unless-stopped
    ports:
      - "6541:6541"
    environment:
      GITHUB_USER: arumes31
      GITHUB_TOKEN: ${GITHUB_TOKEN:-}
      SITE_URL: https://projects.example.com
      REDIS_ADDR: redis:6379
    depends_on:
      redis:
        condition: service_healthy
    healthcheck:
      test: ["CMD", "/app/gitindex", "-healthcheck"]
      interval: 30s
      timeout: 5s
      retries: 3
      start_period: 10s

  redis:
    image: redis:7-alpine
    restart: unless-stopped
    command: >
      redis-server --save "60 1" --appendonly yes
      --maxmemory 256mb --maxmemory-policy allkeys-lru
    volumes:
      - redis-data:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 3s
      retries: 5

volumes:
  redis-data:
```

```bash
docker compose up -d
```

</details>

### Local development (without Docker)

```bash
docker run -d -p 6379:6379 redis:7-alpine

export REDIS_ADDR=localhost:6379
export SITE_URL=http://localhost:6541
export GITHUB_TOKEN=ghp_xxx   # optional but recommended

go run .
```

### Configuration

All configuration is via environment variables, and every value has a default
(see [`.env.example`](.env.example) and [`docker-compose.yml`](docker-compose.yml)).

<details>
<summary>All environment variables</summary>

#### App & GitHub source

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `6541` | Port the app listens on |
| `GITHUB_USER` | `arumes31` | GitHub user whose public repos are listed |
| `GITHUB_TOKEN` | _(empty)_ | Classic PAT (`public_repo`); raises API limit 60/h → 5000/h |
| `INCLUDE_FORKS` | `false` | Include forked repositories |
| `INCLUDE_ARCHIVED` | `false` | Include archived repositories |

#### Cache TTLs (Go duration syntax, e.g. `24h`, `90m`)

| Variable | Default | Floor | Description |
|----------|---------|-------|-------------|
| `README_TTL` | `24h` | `24h` | Rendered README cache lifetime |
| `REPO_LIST_TTL` | `24h` | `1h` | Repo-list cache + background refresh cadence |
| `IMAGE_TTL` | `24h` | `1h` | Proxied-image cache lifetime |

#### Redis

| Variable | Default | Description |
|----------|---------|-------------|
| `REDIS_ADDR` | `redis:6379` | Redis host:port |
| `REDIS_PASSWORD` | _(empty)_ | Redis password. Recommended; with Compose it also enables `requirepass` on the bundled Redis |
| `REDIS_DB` | `0` | Redis database number |

#### Rate limiting & proxy

| Variable | Default | Description |
|----------|---------|-------------|
| `RATE_LIMIT_ENABLED` | `true` | Enable per-IP rate limiting |
| `RATE_LIMIT_WINDOW` | `1m` | Sliding window duration |
| `RATE_LIMIT_REQUESTS` | `120` | Allowed requests per window |
| `TRUST_PROXY` | `true` | Honor `X-Forwarded-For` / `X-Real-IP` (and `CF-Connecting-IP`, see below) for the client IP, but only from `TRUSTED_PROXIES` |
| `TRUST_CF_CONNECTING_IP` | `false` | Also honor `CF-Connecting-IP`. Enable only when Cloudflare fronts every request; other proxies pass a client-sent copy through, which lets clients pick their own rate-limit key |
| `TRUSTED_PROXIES` | loopback + RFC1918 + `fc00::/7` | Comma-separated CIDRs/IPs whose forwarding headers are trusted. Requests from any other peer are keyed by their socket address. Add your CDN's ranges (e.g. Cloudflare) if it connects to the app directly |

#### Image proxy

| Variable | Default | Description |
|----------|---------|-------------|
| `IMAGE_PROXY_SECRET` | _(random per start)_ | HMAC secret used to sign `/img` URLs. Set a long random value (e.g. `openssl rand -hex 32`) so proxy and `og:image` URLs stay valid across restarts and replicas |

#### SEO / site identity

| Variable | Default | Description |
|----------|---------|-------------|
| `SITE_URL` | `http://localhost:6541` | Public base URL — drives canonicals, sitemap, OG tags |
| `SITE_NAME` | `arumes31 · Open Source Projects` | Site name |
| `SITE_TAGLINE` | _(empty)_ | Optional tagline |
| `SITE_AUTHOR` | `arumes31` | Author shown in metadata |
| `SITE_LOCALE` | `en_US` | OpenGraph locale |

#### Impressum (legal notice — required before publishing publicly)

| Variable | Default | Description |
|----------|---------|-------------|
| `IMPRESSUM_NAME` | _(empty)_ | Full name / company |
| `IMPRESSUM_ADDRESS` | _(empty)_ | Postal address |
| `IMPRESSUM_EMAIL` | _(empty)_ | Contact email |
| `IMPRESSUM_PHONE` | _(empty)_ | Contact phone |
| `IMPRESSUM_EXTRA` | _(empty)_ | Free-form extra lines, `\|`-separated (e.g. VAT id) |

#### Compose-only knobs (bundled Redis + container)

| Variable | Default | Description |
|----------|---------|-------------|
| `APP_PORT` | _(random)_ | Host port to publish; set `6541` to pin it |
| `APP_BIND` | `0.0.0.0` | Host address to publish on; set `127.0.0.1` behind a local reverse proxy |
| `IMAGE_NAME` | `gitindex:latest` | Local image tag when building |
| `HEALTHCHECK_INTERVAL` | `30s` | Container healthcheck interval |
| `REDIS_IMAGE` | `redis:7-alpine@sha256:…` | Bundled Redis image (pinned by digest) |
| `REDIS_SAVE` | `60 1` | Redis RDB snapshot policy |
| `REDIS_APPENDONLY` | `yes` | Redis AOF persistence |
| `REDIS_MAXMEMORY` | `256mb` | Redis memory cap |
| `REDIS_MAXMEMORY_POLICY` | `allkeys-lru` | Redis eviction policy |

</details>

### Going live

1. **Set `SITE_URL`** to the real public URL (e.g. `https://projects.example.com`).
   Canonicals, sitemap and OG tags depend on it.
2. **Fill in the Impressum** (`IMPRESSUM_*`) — `/impressum` warns until you do.
3. Serve over **HTTPS** (terminate TLS at your reverse proxy) and keep
   `TRUST_PROXY=true` so client IPs are read from `X-Forwarded-For`. Make sure
   the proxy's address is covered by `TRUSTED_PROXIES`.
4. Submit `https://<your-domain>/sitemap.xml` in **Google Search Console**.
   (Bing receives one automatic ping, sent the first time `/sitemap.xml` is
   requested after a start.)
5. Validate a repo page with Google's **Rich Results Test** (JSON-LD) and
   confirm `robots.txt` + sitemap are reachable.

## Project Structure

```text
main.go, assets.go        bootstrap, embedded templates and static files, -healthcheck probe
internal/config/          environment-based configuration
internal/cache/           failure-tolerant Redis wrapper
internal/github/          GitHub API client, caching, background refresh
internal/render/          Markdown to sanitized, same-origin HTML
internal/imageproxy/      signed, SSRF-guarded, caching image proxy
internal/server/          routing, middleware (CSP, rate limit), handlers, SEO, JSON-LD
web/templates/            html/template pages and partials
web/static/               CSS, JS and favicon (embedded into the binary)
assets/readme/            images used by this README
.github/workflows/        CI, security scans, image publishing
```

## Key Features

- **Live repository index.** All public repos of the user (paginated), with
  stars, forks, open issues and open pull requests, plus client-side search.
- **README mirroring.** Each repo gets `/repo/<name>` with its README rendered
  from GitHub Flavored Markdown to sanitized HTML, a table of contents and an
  image lightbox.
- **No third-party requests.** No external CSS, JS, fonts or CDNs; README
  images go through the same-origin image proxy.
- **Redis cache.** Repo list, rendered READMEs (at least 24h) and proxied
  images are cached; a stale repo list is kept for a week as outage fallback.
- **SEO built in.** Titles, descriptions, canonical URLs, Open Graph and
  Twitter cards, JSON-LD (`WebSite` / `SoftwareSourceCode`), `sitemap.xml` and
  `robots.txt`.
- **Impressum and Datenschutz pages**, filled from environment variables.

## Security

There are no accounts, sessions, uploads or SQL database; the attack surface is
the public pages, the image proxy and the content mirrored from GitHub.

- **Strict CSP.** `default-src 'none'`, scripts only with a per-request nonce,
  `frame-ancestors 'none'`. Also sent: `X-Frame-Options: DENY`,
  `X-Content-Type-Options: nosniff`, `Referrer-Policy`, `Permissions-Policy`,
  `Cross-Origin-Opener-Policy`, and `Strict-Transport-Security` when `SITE_URL`
  is `https://`.
- **Sanitized READMEs.** Rendered HTML passes bluemonday; ids are prefixed,
  site CSS classes cannot be reused, and only task-list checkboxes are allowed
  as inputs.
- **Image proxy.** https only; resolved IPs are validated at dial time
  (private, loopback, link-local, CGNAT, NAT64 and reserved ranges are refused),
  which closes the DNS-rebinding window. URLs are HMAC-signed, so only images
  the site links to can be fetched. Only image types are served, at most
  12 MiB, with a sandboxing CSP.
- **Rate limiting.** Per client IP (IPv6 by /64). Forwarding headers are only
  honored from `TRUSTED_PROXIES`.
- **Container.** Distroless, non-root image; in the bundled Compose file the
  app runs with a read-only root filesystem, all capabilities dropped and
  `no-new-privileges`. Redis is only reachable on the internal network; set
  `REDIS_PASSWORD` to require authentication.
- **Known limitation.** `CF-Connecting-IP` is honored from any trusted proxy.
  If your reverse proxy is not Cloudflare and passes that header through,
  clients can pick their own rate-limit key; strip the header at the proxy.

Please report vulnerabilities through
[GitHub security advisories](https://github.com/arumes31/gitindex/security/advisories/new).

## Development Workflow

1. Create a branch from `main`; `main` only changes through pull requests.
2. Use Conventional Commit subjects, e.g. `fix(security): ...`,
   `build(deps): ...`, `ci(deps): ...`.
3. Open a pull request. CI must be green before merging:

| Workflow | Purpose |
|----------|---------|
| [Go Build & Test](.github/workflows/go.yml) | `go build` + `go test` |
| [golangci-lint](.github/workflows/golangci-lint.yml) | Static linting and code formatting checks |
| [gosec](.github/workflows/gosec.yml) | Static security analysis |
| [govulncheck](.github/workflows/govulncheck.yml) | Known-vulnerability scanner |
| [Gitleaks](.github/workflows/gitsecret.yml) | Secret scanning |
| [GHCR image](.github/workflows/ghcr.yml) | Build & publish multi-stage container image |
| [GHCR cleanup](.github/workflows/ghcr-cleanup.yml) | Untagged package cleanup |
| [CodeQL](.github/workflows/codeql.yml) | GitHub security analysis |
| [Dependency Review](.github/workflows/dependency-review.yml) | Pull request dependency security review |
| [Release](.github/workflows/release.yml) | Automated GitHub release packaging |
| [Gito Code Review](.github/workflows/gito-code-review.yml) | Automated pull request code reviews by Gito |
| [OpenRabbit Reviewer](.github/workflows/openrabbit-reviewer.yml) | Automated pull request code reviews by OpenRabbit |
| [Strix Penetration Test](.github/workflows/strix-penetration-test.yml) | Automated penetration testing on PRs and dispatch |

Dependabot opens weekly, grouped update PRs for Go modules, GitHub Actions and
the Docker base images. Pushing a `vX.Y.Z` tag drafts release notes and
publishes the versioned container image.

## Coding Standards

- Format with `gofmt`; `golangci-lint` (v2, default linters) and `gosec` must
  pass. A `#nosec` annotation needs a reason on the same line.
- Keep packages small and under `internal/`; configuration comes only from
  environment variables in `internal/config`.
- Every outbound HTTP client has a timeout and every response body is read
  through a size limit.
- Cache errors are logged and never fatal. Log lines start with `[info]`,
  `[warn]` or `[error]`, and user-controlled values are logged with `%q`.
- Error pages show a generic message; details go to the log only.
- Frontend: no external assets and no inline event handlers (`onclick=`); the
  CSP blocks both. Inline `<script>` blocks need `nonce="{{.Nonce}}"`.
- GitHub Actions are pinned to a commit SHA and declare minimal `permissions`.

## Testing

Tests use the standard `testing` and `net/http/httptest` packages and live next
to the code as `*_test.go`, mostly table-driven. They need neither Redis nor
network access.

```bash
go test -race ./...   # what CI runs
go vet ./...

# or without a local Go toolchain
docker run --rm -v "$PWD:/src" -w /src golang:1.27.5 go test ./...
```

Security-relevant behavior (SSRF blocking, URL signing, sanitizing, client IP
detection, rate limiting, security headers) should get a test with every change.

## Contributing

Issues and pull requests are welcome. Follow the
[development workflow](#development-workflow) and
[coding standards](#coding-standards) above. Good examples to copy from:

- a hardened outbound fetch: [`internal/imageproxy/imageproxy.go`](internal/imageproxy/imageproxy.go)
- middleware and its tests: [`internal/server/middleware.go`](internal/server/middleware.go),
  [`internal/server/middleware_test.go`](internal/server/middleware_test.go)
- a new setting: [`internal/config/config.go`](internal/config/config.go), then
  [`docker-compose.yml`](docker-compose.yml), [`.env.example`](.env.example)
  and the configuration tables in this README

## License

[MIT](LICENSE)
