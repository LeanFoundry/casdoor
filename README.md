# Door

> **Door is a fork of [Casdoor](https://github.com/casdoor/casdoor), not the original project.**
> It is based on Casdoor v4.27.1, and it is not affiliated with or supported by the Casdoor
> project. Until version 1.0.1 it was published as `LeanFoundry/casdoor`.

One door to all your apps. People sign in once, with a password or an account they already
have such as Google, and your apps use that sign-in over OpenID Connect, OAuth 2.0 or SAML 2.0.
You decide who may sign up and who may open each app.

Door keeps its data in [pqlite](https://leanfoundry.github.io/pqlite/), a small server that
speaks the PostgreSQL protocol and stores everything in one file. Postgres and SQLite work too.

**[Manual](https://leanfoundry.github.io/door/manual.html)**: install with Docker, choose who can
get in, connect an app, set up Google sign-in, move over from Casdoor.

## Install with Docker

You need a server with Docker, ports 80 and 443 open, and a domain name that points to it.

```bash
mkdir door && cd door
curl -fLO https://raw.githubusercontent.com/LeanFoundry/door/main/examples/docker/compose.yaml
echo DOOR_DOMAIN=idp.example.com > .env   # your domain
echo ADMIN_PASSWORD=$(openssl rand -base64 18) >> .env
docker compose up -d
```

Then open your domain and sign in as `admin` with the password in `.env`.

## Install on Kubernetes

The [manual](https://leanfoundry.github.io/door/manual.html#helm) has the values and
commands for an install with a domain and a generated password. The chart is
`oci://ghcr.io/leanfoundry/charts/door`, for Kubernetes 1.29 or newer. All values are in
[manifests/door](manifests/door/README.md).

## Coming from Casdoor

Door opens an existing Casdoor v4.27.1 database, or one of this fork, and reads the same
`app.conf` keys and environment variables. The image and chart are also published under their old
names. The [manual](https://leanfoundry.github.io/door/manual.html#casdoor) has the steps.
Make a backup first: Door removes features, and it adds tables and columns at the first start.

## What differs from Casdoor

Added:

- **Google and Entra ID accounts become local accounts.** `ana@gmail.com` signs in as
  `ana@<your domain>`, created at the first sign-in. You choose which domains get in.
- **An Access tab on each app**: who may sign up, who may sign in, and a button to add a person
  before their first sign-in.
- **A menu grouped by task**, and the sign-ins of 30 days on the dashboard.
- **pqlite as the database**, in a container of its own.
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

## Build

The two images need only Docker:

```bash
docker build -f tiny/Dockerfile -t door .
docker build -t door-pqlite tiny/pqlite
```

For development you need Go 1.26, Node.js 20 and a pqlite or Postgres server as in
`conf/app.conf`: `go run .` starts the server on port 8000
and `yarn start` in `web/` the console on port 7001. `web-old/` is the former console, kept
for reference.

`git log v4.27.1..main` lists the changes, once you have fetched the tag from the original
repository.

## Documentation

| Page | For |
|---|---|
| [Manual](https://leanfoundry.github.io/door/manual.html) | installing and using Door |
| [casdoor.ai/docs](https://casdoor.ai/docs) | Casdoor's documentation; most of it applies, except for the removed parts |

## Credits and license

Casdoor is made by [the Casdoor authors](https://github.com/casdoor/casdoor/graphs/contributors).
The name Casdoor and its logo belong to that project. Door is under the same
[Apache License 2.0](LICENSE). Report problems with Door
[here](https://github.com/LeanFoundry/door/issues), not to the Casdoor project.
