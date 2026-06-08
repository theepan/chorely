# Chorely

**Family chores, made simple.** Chorely turns the weekly chore routine into a game kids actually enjoy: parents plan chores by weekday, kids check them off to earn points, and points get spent in a rewards store you control. Self-hosted, no accounts, no ads, no tracking — it runs on your own machine and your data never leaves it.

![Chorely — a child's Today screen](docs/images/child-today.png)

---

## What it is

Chorely is a single small Go binary that serves a fast React web app and talks to a Postgres database. It has two sides:

- **A kids' side** (one friendly, installable web app per child) where a child sees today's chores, checks them off, watches their points grow, and spends them on rewards.
- **A parent area** (PIN-protected) where you add your kids, build a reusable chore catalog, plan the week, and run the rewards store.

There are no user accounts to manage. Each child gets their own URL (e.g. `/sam`); the parent area lives at `/parent` behind a 4-digit PIN.

## Features

- 📅 **Weekly planner, three ways** — a tasks × weekdays grid, a per-child schedule with day chips, or a drag-and-drop board. Pick whichever fits how you think.
- 🧒 **Manage your kids** — add, edit, and remove children right from the parent area. Each kid gets a color theme, an avatar, an age, and a starting points balance.
- ✅ **Reusable chore catalog** — define chores once (emoji, title, points) and schedule them on any day. Edit any chore inline.
- 🎁 **Rewards store** — set up rewards with a points cost and a category. Kids redeem points they've earned. Edit rewards inline.
- 🪙 **Automatic points ledger** — completing a chore credits points; redeeming a reward debits them. Balances are always computed from the ledger, never hand-maintained.
- 📱 **Installable PWA** — each child's page installs to the home screen as its own app and works offline.
- 📆 **Calendar history** — kids (and you) can look back at how each day went.
- 🔒 **Private by design** — self-hosted, PIN-gated parent area, no third-party calls.

## Screenshots

| Kids — Today | Kids — Rewards store |
|---|---|
| ![Today](docs/images/child-today.png) | ![Rewards](docs/images/child-rewards.png) |

| Parent — Weekly plan | Parent — Kids |
|---|---|
| ![Weekly plan](docs/images/parent-plan.png) | ![Kids](docs/images/parent-kids.png) |

| Parent — Chore catalog (inline edit) | Parent — Rewards store |
|---|---|
| ![Catalog](docs/images/parent-catalog-edit.png) | ![Rewards store](docs/images/parent-rewards.png) |

> New to Chorely? The **[parent's getting-started guide](docs/getting-started.md)** walks through setup screen by screen.

## How it works

```
Parent plans chores  →  Kid completes them  →  Points are earned  →  Kid spends points on rewards
   (by weekday)            (checks them off)      (auto-credited)        (you approve the catalog)
```

Each night the app materializes the next day's chores for every child from your weekly plan, so kids always open to a fresh, correct list.

## Self-hosting

Chorely is a single binary plus a Postgres database you provide. You'll need:

- **Go** 1.26+
- **Node** 20+ (only to build the web app)
- **PostgreSQL** 14+

### 1. Clone and configure

```bash
git clone https://github.com/theepan/chorely.git
cd chorely
cp .env.example .env
```

Edit `.env` and set, at minimum, a database URL and a session secret:

```bash
DATABASE_URL=postgres://chorely:chorely@localhost:5432/chorely
SESSION_SECRET=$(openssl rand -hex 32)
```

### 2. Build

This builds the web app, embeds it into the binary, and compiles `bin/chorely`:

```bash
make web-build embed build
```

### 3. Create the database and run migrations

```bash
createdb chorely
./bin/chorely migrate
```

### 4. Set the parent PIN

```bash
./bin/chorely setpin            # prompts for a 4-digit PIN
# or non-interactively:
./bin/chorely setpin --pin 1234
```

### 5. Run it

```bash
./bin/chorely serve
```

Open **http://localhost:8080** — you'll land on the first child's page. The parent area is at **/parent**.

A fresh database is seeded with a small demo (two kids, a starter chore catalog, sample rewards, and a weekly schedule) so you can click around immediately. Delete the demo kids from the **Kids** tab and add your own whenever you're ready.

### Configuration

All configuration is via environment variables (a `.env` file in the working directory is loaded automatically in development).

| Variable | Default | Description |
|---|---|---|
| `DATABASE_URL` | _(required)_ | Postgres connection string. |
| `SESSION_SECRET` | _(required to serve)_ | Random secret used to sign parent session cookies. Generate with `openssl rand -hex 32`. |
| `HTTP_ADDR` | `127.0.0.1:8080` | Address the server listens on. Set to `0.0.0.0:8080` to expose it on your network. |
| `DB_SCHEMA` | `chorely` | Postgres schema to use. |
| `APP_TZ` | `UTC` | Timezone for "today" and the nightly chore rollover. Set to your local zone, e.g. `America/Toronto`. |
| `COOKIE_SECURE` | `true` | Send the session cookie only over HTTPS. Set `false` for local HTTP testing. |

### Running behind a reverse proxy

Chorely speaks plain HTTP and expects TLS to be terminated in front of it. Point any reverse proxy (Caddy, nginx, Traefik) at `HTTP_ADDR` and keep `COOKIE_SECURE=true`. Example systemd and Caddy files are in [`deploy/`](deploy/).

## Development

Run the backend and the Vite dev server with hot reload:

```bash
# terminal 1 — API on :8080
./bin/chorely serve

# terminal 2 — web with hot reload on :5173 (proxies /api to :8080)
cd web && npm install && npm run dev
```

Tests:

```bash
make test                                              # unit tests
TEST_DATABASE_URL=postgres://… make test-integration   # integration tests (needs a throwaway Postgres)
```

## Tech stack

- **Backend:** Go, [chi](https://github.com/go-chi/chi) router, [pgx](https://github.com/jackc/pgx) + [sqlc](https://sqlc.dev) for type-safe queries, [goose](https://github.com/pressly/goose) migrations. The compiled web app is embedded into the binary.
- **Frontend:** React + TypeScript + Vite, installable as a PWA.
- **Database:** PostgreSQL.

## Project layout

```
cmd/chorely/            entry point (serve · migrate · setpin)
internal/api/           HTTP handlers + embedded web assets
internal/store/         sqlc queries, generated db code, goose migrations
internal/jobs/          nightly chore materializer
internal/domain/        scheduling logic
web/                    React + Vite frontend
deploy/                 example systemd unit + Caddyfile
docs/                   getting-started guide + screenshots
```

## Contributing

Issues and pull requests are welcome. For anything non-trivial, open an issue first to talk it through. Please run `make test` before submitting.

## License

[MIT](LICENSE) © Chorely contributors.
