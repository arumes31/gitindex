# Changelog

Notable changes to gitindex. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions will follow
[Semantic Versioning](https://semver.org/). Routine dependency updates are not listed.

## [Unreleased]

No version has been released yet, so this section covers everything since the first
commit in June 2026.

### Added

- Index page with the public repositories of a GitHub user and a search field.
- One page per repository with its README, rendered from GitHub Flavored Markdown.
- Same-origin image proxy, Redis cache with background refresh, sitemap, JSON-LD, legal
  notice and privacy pages.
- Open pull request counts for each repository ([#1]).
- `TRUSTED_PROXIES`, `IMAGE_PROXY_SECRET` and `APP_BIND` settings ([#37]).
- Container images for `linux/arm64` with build provenance, and the `edge` tag for builds of `main`.
- Contribution guide, code of conduct, security policy, and issue and pull request templates.

### Changed

- Compose pulls the published `edge` image by default. Use `--build` for a local build. If your
  `.env` still has `IMAGE_NAME=gitindex:latest`, delete that line to get the published image.
- Compose runs the app with a read-only file system and without Linux capabilities ([#66]).
- `REDIS_PASSWORD` also turns on password protection in the bundled Redis ([#37]).
- Base images and the bundled Redis are pinned by digest ([#37]).
- Go 1.27.5 is required ([#66]).

### Removed

- Strix, Gito and OpenRabbit workflows ([#75]).

### Fixed

- XML, text and image responses no longer carry the page's Content Security Policy ([#12]).
- The avatar in the header loads again, and the button on the 404 page works ([#66]).
- Images over 12 MiB are rejected instead of cached as a truncated copy ([#66]).
- Re-running the release workflow keeps edited release notes ([#67]).
- Long repository descriptions are no longer cut inside a multi-byte character.
- Rate limiter timestamps stay in order under load.

### Security

- `/img` only serves signed URLs and known image types, and refuses more reserved address
  ranges ([#37]).
- IPv6 addresses with a zone can no longer bypass the image proxy's address check ([#44]).
- READMEs are fetched without the GitHub token, so GitHub only returns them for public
  repositories ([#44]).
- Client IP headers are only trusted from `TRUSTED_PROXIES` ([#37]).
- Rate limits count IPv6 clients by /64 network ([#62]).
- All `X-Forwarded-For` header lines are read, so clients behind a proxy that adds its own
  line can no longer choose their rate-limit key.
- READMEs may only contain checkbox inputs, and cannot reuse site styles or ids
  ([#37], [#66]).
- HTTPS sites send `Strict-Transport-Security`, and all pages send
  `Cross-Origin-Opener-Policy` ([#66]).

[Unreleased]: https://github.com/arumes31/gitindex/commits/main
[#1]: https://github.com/arumes31/gitindex/pull/1
[#12]: https://github.com/arumes31/gitindex/pull/12
[#37]: https://github.com/arumes31/gitindex/pull/37
[#44]: https://github.com/arumes31/gitindex/pull/44
[#62]: https://github.com/arumes31/gitindex/pull/62
[#66]: https://github.com/arumes31/gitindex/pull/66
[#67]: https://github.com/arumes31/gitindex/pull/67
[#75]: https://github.com/arumes31/gitindex/pull/75
