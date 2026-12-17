<div align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-dark.svg">
  <img src=".github/assets/banner-light.svg" width="100%" alt="gitindex: Index your public GitHub projects">
</picture>
</div>

<p align="center">
  <a href="https://github.com/arumes31/gitindex/actions/workflows/go.yml"><img src="https://github.com/arumes31/gitindex/actions/workflows/go.yml/badge.svg" alt="Go build and test status"></a>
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

## Get started

### Prerequisites

- Docker with Compose, or Go 1.27.5+ and a Redis instance.
- Recommended: a GitHub token (classic, `public_repo` scope). Without it the
  GitHub API allows 60 requests per hour; with it 5000.

### Build locally with Docker Compose

The bundled [`docker-compose.yml`](docker-compose.yml) runs the app and its
Redis cache with working defaults:

```bash
git clone https://github.com/arumes31/gitindex.git && cd gitindex
cp .env.example .env   # pins the host port to 6541; set GITHUB_TOKEN, SITE_URL, IMPRESSUM_*
docker compose up -d --build
```

Open <http://localhost:6541>; the health probe is `/healthz`. Without a `.env`
(or `APP_PORT`), Compose publishes a random host port; print it with
`docker compose port app 6541`.

### Run the prebuilt image (GHCR)

Every push to `main` that changes more than documentation, and every `v*.*.*`
tag, publishes `ghcr.io/arumes31/gitindex`. The verified `:main` image is `linux/amd64`; do not assume there is a `:latest` alias or a native arm64 image. Image tags: `main`, `X.Y.Z` / `X.Y`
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



## Features

- Mirrors public repositories and README pages under your own domain.
- Serves rendered pages and cached images using the app and Redis.
- Includes a sitemap, legal-notice and privacy-policy routes, and a health probe.

## Configuration and development

Start with [the example environment](.env.example). Set `GITHUB_USER` to the
account to mirror, `SITE_URL` to the public base URL, and the legal-notice fields
before publishing. Read the [operations guide](guides/operations-guide.md) for
[configuration options](guides/operations-guide.md#configuration),
[architecture](guides/operations-guide.md#project-architecture),
[security and proxy settings](guides/operations-guide.md#security), and
[local development](guides/operations-guide.md#local-development-without-docker).

## License

[MIT](LICENSE)
