# Security policy

## Supported versions

Fixes go to `main` and are published as the `edge` image. There is no release yet; once
there is one, only the latest release gets fixes.

## Report a vulnerability

Please do not open a public issue. Use
[**Report a vulnerability**](https://github.com/arumes31/gitindex/security/advisories/new)
on GitHub. Only the maintainer can read the report.

If GitHub does not offer that form, open an
[issue](https://github.com/arumes31/gitindex/issues/new) that only asks for a private contact
channel, without any details of the problem.

Please include:

- the image tag or commit
- the steps or request that show the problem
- what an attacker gains from it

There is no guaranteed response time.

## Scope

In scope: this code, its container image and the bundled `docker-compose.yml`. Good places to
look are the image proxy, the README sanitizer and the client IP detection. Do not test against
the live example site; run your own copy.

The [security model](guides/operations-guide.md#security) describes the existing protections and
the known limitations.
