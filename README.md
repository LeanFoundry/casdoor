# Casdoor (Lean Foundry fork)

> **This is a fork of [Casdoor](https://github.com/casdoor/casdoor), not the original project.**
> It is based on Casdoor v4.27.1, and it is not affiliated with or supported by the Casdoor
> project. For the original, go to [casdoor/casdoor](https://github.com/casdoor/casdoor).

A small single sign-on server for self-hosted apps. People sign in once, with a password or
an account they already have such as Google, and your apps use that sign-in over OpenID
Connect, OAuth 2.0 or SAML 2.0. It runs as one container, with SQLite or Postgres.

**[Manual](https://leanfoundry.github.io/casdoor/manual.html)**: install with Docker, add
people, connect an app, set up Google sign-in.

## Install with Docker

You need a server with Docker, ports 80 and 443 open, and a domain name that points to it.

```bash
mkdir casdoor && cd casdoor
curl -fLO https://raw.githubusercontent.com/LeanFoundry/casdoor/main/examples/docker/compose.yaml
echo CASDOOR_DOMAIN=idp.example.com > .env   # your domain
echo ADMIN_PASSWORD=$(openssl rand -base64 18) >> .env
docker compose up -d
```

Then open your domain and sign in as `admin` with the password in `.env`.

## Install on Kubernetes

The [manual](https://leanfoundry.github.io/casdoor/manual.html#helm) has the values and
commands for an install with a domain and a generated password. The chart is
`oci://ghcr.io/leanfoundry/charts/casdoor`. It keeps a SQLite database on a volume, or uses your Postgres. All values are in
[manifests/casdoor](manifests/casdoor/README.md).

## What differs from Casdoor

Added:

- **Google and Entra ID accounts become local accounts.** `ana@gmail.com` signs in as
  `ana@<your domain>`, created at the first sign-in. You choose which domains get in.
- **A lighter setup**: one container, no other service needed.
- Fixes from a review of the whole code, many of them about security.
- An index that keeps the email lookup fast with many users on Postgres.

Removed:

- **Databases** other than Postgres and SQLite, and Redis sessions. Run one instance.
- **Protocols**: CAS, SCIM, LDAP, RADIUS, Kerberos and the MCP server.
- **Sign-in providers** other than Google, Microsoft Entra ID, OIDC and custom OAuth 2.0.
- **Sign-in methods**: passkeys, Face ID, SMS codes, and links that carry a password or an
  access token. Passwords, email codes, magic links and authenticator apps stay.
- **Services**: email other than SMTP, file storage other than the local disk, and most captchas
  (the built-in one, ALTCHA and Cloudflare Turnstile stay).
- **Larger features**: payments and shop, syncers, webhooks, the reverse proxy, access reviews,
  privileged accounts, agents, the AI assistant, and the paid-edition and cloud pages.

Don't point this fork at the database of a running Casdoor without a backup.

## Build

The image needs only Docker:

```bash
docker build -f tiny/Dockerfile -t casdoor .
```

For development you need Go 1.26 and Node.js 20: `go run .` starts the server on port 8000
and `yarn start` in `web/` the console on port 7001. `web-old/` is the former console, kept
for reference.

`git log v4.27.1..main` lists the changes, once you have fetched the tag from the original
repository.

## Documentation

| Page | For |
|---|---|
| [Manual](https://leanfoundry.github.io/casdoor/manual.html) | installing and using this fork |
| [casdoor.ai/docs](https://casdoor.ai/docs) | the original's documentation; most of it applies, except for the removed parts |
| `docs/deploy.html` | the setup on [tiny-k8s](tiny/k8s), a one-node Kubernetes with a shared Postgres |
| `docs/postgres.html` | a minimal Postgres with PgBouncer from `tiny/postgres` |
| `docs/resource-comparison.html` | memory, CPU and start time next to Zitadel |

The pages in `docs/` are HTML; open them from a clone.

## Credits and license

Casdoor is made by [the Casdoor authors](https://github.com/casdoor/casdoor/graphs/contributors).
The name and logo belong to that project. This fork is under the same
[Apache License 2.0](LICENSE). Report problems with the fork
[here](https://github.com/LeanFoundry/casdoor/issues), not to the Casdoor project.
