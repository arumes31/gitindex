<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-dark.svg">
  <img src=".github/assets/banner-light.svg" width="100%" alt="gitindex: every public repo, on your own domain">
</picture>

**Put every public GitHub repo on your own domain, READMEs included.**

[Live example](https://gitindex.reitetschlaeger.com/) ·
[Guide](guides/operations-guide.md) ·
[Changelog](CHANGELOG.md) ·
[Issues](https://github.com/arumes31/gitindex/issues)

[![Go version][badge-go]][go]
[![CI status][badge-ci]][ci]
[![License: MIT][badge-license]](LICENSE)
[![Container image on GHCR][badge-ghcr]][ghcr]
[![GitHub stars][badge-stars]][stars]

</div>

gitindex is a small Go web app. Every public repository of one GitHub user gets its
own page with the README, so search engines can index your projects.

![Searching the repository list and opening a mirrored README](.github/assets/demo.webp)

<details>
<summary>Table of contents</summary>

- [Features](#features)
- [How it works](#how-it-works)
- [Quick start](#quick-start)
- [Installation](#installation)
- [Configuration](#configuration)
- [Documentation](#documentation)
- [Contributing](#contributing)
- [Community and support](#community-and-support)
- [Star history](#star-history)
- [License](#license)

</details>

## Features

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/features-dark.svg">
  <img src=".github/assets/features-light.svg" width="100%" alt="Repo index, README mirror, SEO ready, image proxy, Redis cache, strict CSP">
</picture>

| Feature | What you get |
|---------|--------------|
| **Repo index** | All public repos with stars, forks, issues and pull requests, plus search |
| **README mirror** | Sanitized GitHub Flavored Markdown with a table of contents |
| **SEO ready** | Canonical URLs, Open Graph, JSON-LD, `sitemap.xml`, `robots.txt` |
| **Image proxy** | README images load from your domain through signed URLs |
| **Redis cache** | Cached pages stay up when GitHub is down |
| **Strict CSP** | No third-party scripts, fonts or CDNs |

It also serves legal notice and privacy pages (`/impressum`, `/datenschutz`).

## How it works

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/how-it-works-dark.svg">
  <img src=".github/assets/how-it-works-light.svg" width="100%" alt="Fetch from the GitHub API, render safe HTML, cache in Redis, serve on your domain">
</picture>

A background job fetches the repository list from the GitHub API. The first visit
to a repo page renders its README to safe HTML and caches it in Redis. Visitors
only ever talk to your domain.

## Quick start

You need Docker with Compose 2.24 or newer.

```bash
git clone https://github.com/arumes31/gitindex.git && cd gitindex
cp .env.example .env
docker compose up -d
```

To show your own repos, set `GITHUB_USER` in `.env` before the last command. Then open
<http://localhost:6541>. To switch users later, clear the cache with `docker compose down -v` first.

## Installation

<details open>
<summary><b>Docker (GHCR)</b></summary>

Without a clone, save this as `docker-compose.yml`:

```yaml
services:
  app:
    image: ghcr.io/arumes31/gitindex:edge
    restart: unless-stopped
    ports:
      - "6541:6541"
    environment:
      # Your GitHub user name
      GITHUB_USER: arumes31
      # Optional, raises the API limit
      GITHUB_TOKEN: ${GITHUB_TOKEN:-}
      # Your public URL once it is online
      SITE_URL: http://localhost:6541
    depends_on:
      - redis

  redis:
    image: redis:7-alpine
    restart: unless-stopped
    volumes:
      # Cache only, safe to delete
      - redis-data:/data

volumes:
  redis-data:
```

```bash
docker compose up -d
```

The [`docker-compose.yml`](docker-compose.yml) in this repository also waits for Redis,
makes the app file system read-only and limits Redis memory. In a clone,
`docker compose up -d --build` builds the image yourself.

**Plain `docker run`:**

```bash
docker network create gitindex
docker run -d --name gitindex-redis --network gitindex redis:7-alpine
docker run -d --name gitindex --network gitindex -p 6541:6541 \
  -e GITHUB_USER=arumes31 -e REDIS_ADDR=gitindex-redis:6379 \
  ghcr.io/arumes31/gitindex:edge
```

| Tag | Points to |
|-----|-----------|
| `edge`, `main` | Latest build of the `main` branch |
| `sha-<commit>` | One exact build, for pinning |
| `latest`, `X.Y.Z`, `X.Y` | Releases; these tags appear with the first release |

Images are built for `linux/amd64` and `linux/arm64`.

To update, back up your `.env` (Redis is only a cache), then run the commands below. If `.env`
still has `IMAGE_NAME=gitindex:latest`, delete that line first, or the old image keeps running.

```bash
docker compose pull
docker compose up -d
```

<details>
<summary>Troubleshooting</summary>

- **`denied` when pulling:** the image is public, so an old login is the usual
  cause. Run `docker logout ghcr.io` and pull again.
- **Apple Silicon:** `edge` runs natively. Older `sha-` images are amd64 only; add
  `--platform linux/amd64`.
- **`permission denied` on the Docker socket:** use `sudo`, or add your user to
  the `docker` group. The app itself runs as non-root and writes no files.
- **Empty repo list:** without a token GitHub allows 60 requests per hour. Set
  `GITHUB_TOKEN`.
- **Anything else:** read `docker compose logs -f app`, or `docker logs -f gitindex`.

</details>
</details>

<details>
<summary><b>From source with Go</b></summary>

Needs Go 1.27.5 or newer and a Redis instance.

```bash
docker run -d -p 127.0.0.1:6379:6379 redis:7-alpine
REDIS_ADDR=localhost:6379 go run .
```

</details>

## Configuration

Settings are environment variables. The defaults work, but show the repositories of `arumes31`.
"Online" means: set it before you publish the site.

| Variable | Default | Required | Description |
|----------|---------|----------|-------------|
| `GITHUB_USER` | `arumes31` | Yes | User to list |
| `SITE_URL` | `http://localhost:6541` | Online | Public base URL |
| `IMPRESSUM_NAME` | empty | Online | Legal notice name |
| `IMPRESSUM_EMAIL` | empty | Online | Legal notice contact |
| `GITHUB_TOKEN` | empty | No | 5000 instead of 60 API requests per hour; use a [read-only token](guides/operations-guide.md#github-token) |
| `IMAGE_PROXY_SECRET` | random | No | Keeps image URLs stable across restarts |
| `REDIS_PASSWORD` | empty | No | Redis password |
| `REDIS_ADDR` | `redis:6379` | No | Redis address |
| `INCLUDE_FORKS` | `false` | No | Also list forks |
| `INCLUDE_ARCHIVED` | `false` | No | Also list archived repos |
| `SITE_NAME` | `arumes31 · …` | No | Site title |
| `SITE_AUTHOR` | `arumes31` | No | Author name |
| `TRUSTED_PROXIES` | private ranges | No | Proxies whose client IP headers count |
| `PORT` | `6541` | No | Port the app listens on |

[All variables](guides/operations-guide.md#configuration) are in the guide. Read
[going live](guides/operations-guide.md#going-live) before you publish.

## Documentation

- [Architecture and routes](guides/operations-guide.md#project-architecture)
- [Going live](guides/operations-guide.md#going-live)
- [Security model](guides/operations-guide.md#security)
- [Local development](guides/operations-guide.md#local-development-without-docker)

## Contributing

Issues and pull requests are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md), then
pick a [good first issue][good-first-issue] or open your own.

[![Contributors](https://contrib.rocks/image?repo=arumes31/gitindex)](https://github.com/arumes31/gitindex/graphs/contributors)

## Community and support

- Questions, bugs and ideas: [open an issue](https://github.com/arumes31/gitindex/issues/new/choose).
- Security problems: follow [SECURITY.md](SECURITY.md), not a public issue.
- Everyone here follows the [code of conduct](CODE_OF_CONDUCT.md).

## Star history

<a href="https://star-history.com/#arumes31/gitindex&Date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=arumes31/gitindex&type=Date&theme=dark">
    <img src="https://api.star-history.com/svg?repos=arumes31/gitindex&type=Date" width="100%" alt="Star history of arumes31/gitindex">
  </picture>
</a>

## License

[MIT](LICENSE)

[badge-go]: https://img.shields.io/github/go-mod/go-version/arumes31/gitindex?style=flat-square&logo=go&logoColor=white&labelColor=black
[badge-ci]: https://img.shields.io/github/actions/workflow/status/arumes31/gitindex/go.yml?branch=main&style=flat-square&logo=githubactions&logoColor=white&label=CI&labelColor=black
[badge-license]: https://img.shields.io/github/license/arumes31/gitindex?style=flat-square&logo=opensourceinitiative&logoColor=white&labelColor=black
[badge-ghcr]: https://img.shields.io/badge/GHCR-gitindex-2496ED?style=flat-square&logo=docker&logoColor=white&labelColor=black
[badge-stars]: https://img.shields.io/github/stars/arumes31/gitindex?style=flat-square&logo=github&labelColor=black
[go]: https://go.dev/
[ci]: https://github.com/arumes31/gitindex/actions/workflows/go.yml
[ghcr]: https://github.com/arumes31/gitindex/pkgs/container/gitindex
[stars]: https://github.com/arumes31/gitindex
[good-first-issue]: https://github.com/arumes31/gitindex/issues?q=is%3Aissue+is%3Aopen+label%3A%22good+first+issue%22
