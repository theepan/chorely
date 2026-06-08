# Deploying Chorely

Chorely is a single Go binary that serves the embedded web app and talks to
Postgres. A common production setup runs it as a systemd service behind a
reverse proxy that terminates TLS. These files are examples — adapt the user,
paths, domain, and proxy to your host.

## One-time host setup

1. **Database** — run [`provision-db.sql`](provision-db.sql) as the Postgres
   superuser to create the `chorely` role and database (replace `<PASSWORD>`).
2. **App user & dirs** — create a `chorely` user and `/opt/chorely`,
   `/etc/chorely`.
3. **Binary** — build with `make web-build embed build` and copy `bin/chorely`
   to `/opt/chorely/chorely`.
4. **Env** — copy the repo's [`.env.example`](../.env.example) to
   `/etc/chorely/app.env` (owner `root:chorely`, mode `640`) and fill it in.
   Keep `COOKIE_SECURE=true` behind TLS.
5. **Migrate & PIN** — `:/opt/chorely/chorely migrate` then
   `/opt/chorely/chorely setpin --pin <PIN>` (or `CHORELY_PIN=…`).
6. **systemd** — install [`chorely.service`](chorely.service) to
   `/etc/systemd/system/`, then `systemctl enable --now chorely`.
7. **Reverse proxy** — point your proxy at `127.0.0.1:8080`. An example
   [`Caddyfile`](Caddyfile) is included; nginx or Traefik work too.

## Updating

Rebuild the binary (`make web-build embed build`), copy it over the old one,
run `chorely migrate`, and `systemctl restart chorely`.
