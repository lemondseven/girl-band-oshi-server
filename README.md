# Girl Band Oshi (Server)

Like Akinator, but only for girl bands. Think of a character from BanG Dream!, K-On!, Girls Band Cry, and more, answer a few questions, and it will try to guess your oshi.

This repo is the backend API, written in Go with Gin and PostgreSQL.

## Getting Started

You need Go 1.27+, PostgreSQL, and [goose](https://github.com/pressly/goose) for the migrations:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```

1. Create an empty PostgreSQL database.

2. Copy the example env file, then fill in your database credentials and `GOOSE_DBSTRING` (`postgres://user:password@localhost:5432/dbname?sslmode=disable`):

   ```bash
   cp scripts/env-exm.sh scripts/env-dev.sh
   ```

3. Create the tables:

   ```bash
   source scripts/env-dev.sh && goose up
   ```

4. Add the characters and questions:

   ```bash
   make seed
   ```

5. Run the server:

   ```bash
   make dev
   ```

The API runs on `http://localhost:8080`. If the frontend isn't on `http://localhost:3000`, set `CORS_ORIGINS` (comma-separated, no spaces).

## Commands

| Command | What it does |
|---|---|
| `make dev` | Run the server with `scripts/env-dev.sh` |
| `make stg` / `make prd` | Run with `scripts/env-stg.sh` / `scripts/env-prd.sh` |
| `make build` | Build the binary to `bin/api` |
| `make seed` | Load `seeds/` into the dev database, safe to run again |
| `make sqlc` | Regenerate `internal/database` after changing `sql/queries` or `migrations` (needs [sqlc](https://sqlc.dev)) |

Characters are loaded when the server starts, so restart it after `make seed`.
