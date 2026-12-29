# Browers FC REST API

[![Test](https://github.com/EdwinRincon/browers-rest-api/actions/workflows/test.yml/badge.svg)](https://github.com/EdwinRincon/browers-rest-api/actions/workflows/test.yml)
[![Lint](https://github.com/EdwinRincon/browers-rest-api/actions/workflows/lint.yml/badge.svg)](https://github.com/EdwinRincon/browers-rest-api/actions/workflows/lint.yml)

REST API of Browers FC, a 7-a-side football club. It manages seasons, teams, the squad, matches, lineups and news, and calculates the standings and the player statistics from the matches. During a match it sends the score to the connected browsers, and notifications to those that ask for them. The website is [browersfc-web](https://github.com/EdwinRincon/browersfc-web).

**Stack:** Go, Gin, GORM, PostgreSQL, passkeys (WebAuthn) and Docker.

## Getting started

You need the Go version in [go.mod](go.mod) and Docker. To start the database, the API and the website together, use `pnpm local` in the website repository. To run only the API:

1. Clone the repository and create the local settings and secrets:

   ```bash
   git clone https://github.com/EdwinRincon/browers-rest-api.git
   cd browers-rest-api
   cp .env.example .env.development
   mkdir -p secrets/dev
   openssl rand -base64 48 > secrets/dev/jwt_secret.txt
   printf '%s' 'postgresql://browersfc:browersfc@localhost:5433/browersfc?sslmode=disable' > secrets/dev/db_url.txt
   ```

2. Generate the Swagger docs, which the application needs to compile:

   ```bash
   go install github.com/swaggo/swag/cmd/swag@v1.16.6
   swag init -g server/server.go --output docs
   ```

3. Start the database and the API:

   ```bash
   docker compose -f docker-compose.dev.yml up -d --wait
   go run ./cmd/browersfc
   ```

The API listens on `http://localhost:5050` and, in development, serves its documentation at `/swagger/index.html`.

## Configuration

| Variable          | Required | Description                                                                 |
| ----------------- | -------- | --------------------------------------------------------------------------- |
| `DB_URL_FILE`     | Yes      | File that holds the PostgreSQL URL                                          |
| `JWT_SECRET_FILE` | Yes      | File that holds the signing secret, of at least 32 bytes                    |
| `WEBSITE_SECRET_FILE` | No | File that holds the secret, of at least 32 bytes, that the website also has in `WEBSITE_SECRET`. With it, the request limits apply to each visitor of the website |
| `VAPID_PRIVATE_KEY_FILE` | No | File that holds the key that signs the notifications, created with `openssl rand -base64 32`. Without it, there are none. Changing it cancels every subscription |
| `CLOUDFLARE_REALTIME_SECRET_FILE` | No | File that holds the secret of an application of Cloudflare Realtime, which delivers the cameras. Without it, there are none |
| `CLOUDFLARE_REALTIME_APP_ID` | With the secret | ID of that application |
| `WEB_ORIGIN`      | Yes      | Scheme and host of the website. Passkeys belong to its domain               |
| `CLIENT_IP_HEADER` | No | Header in which the network in front of the API writes the address of each client, such as `CF-Connecting-IP`. Only if clients cannot reach the API in any other way |
| `PORT`            | No       | Port of the server, `5050` by default                                       |
| `GIN_MODE`        | No       | `debug` for local development. Any other value uses the production settings |
| `LOG_LEVEL`       | No       | `DEBUG`, `INFO`, `WARN` or `ERROR`                                          |
| `LOG_FORMAT`      | No       | `text` or `json`                                                            |

Local runs read `.env.development`, and Docker Compose reads `.env`. Git ignores both files and `secrets/`: never commit real values.

## Commands

| Command                                      | Description                                                 |
| -------------------------------------------- | ----------------------------------------------------------- |
| `go run ./cmd/browersfc`                     | Start the API and update the database schema                |
| `go run ./cmd/browersfc -invite-admin EMAIL` | Create the invitation of an administrator                   |
| `go run ./cmd/browersfc -seed`               | Add sample data (development only)                          |
| `go run ./cmd/browersfc -reset-league-data`  | Delete the league data, not the accounts (development only) |

## Architecture

The project follows a hexagonal architecture: the domain and its services do not depend on HTTP, the database or any framework, and a test checks it.

```text
adapter/          Mappers between the domain, the HTTP responses and the database
api/              Routes, handlers, middleware and DTOs
cmd/browersfc/    Entry point
config/           Settings
domain/           Entities and repository interfaces
internal/
├── domain/service/    Business rules
└── infrastructure/    PostgreSQL repositories, passkeys, live scores, cameras, chat and notifications
pkg/              Logging, tokens, schema, sample data and validation
server/           Dependency wiring
```

GORM updates the schema when the API starts, from the models in `internal/infrastructure/persistence/model/`.

## Tests

```bash
go vet ./...
go test ./...
golangci-lint run
```

The database tests run only with `TEST_DATABASE_URL`. They erase all its data, so use a disposable database:

```bash
docker run -d --rm --name browersfc-test -e POSTGRES_PASSWORD=test -p 127.0.0.1:5432:5432 postgres:18-alpine
TEST_DATABASE_URL='postgresql://postgres:test@localhost:5432/postgres?sslmode=disable' go test ./...
```

## Deployment

[render.yaml](render.yaml) describes the service for [Render](https://render.com/docs/infrastructure-as-code): it deploys `main` when its checks pass. The secret files go in the dashboard. With an external database, connect with `sslmode=verify-full` and the certificate of the provider in `sslrootcert`. `GET /health` tells whether the server is running.

`docker compose up -d --build` starts the API behind nginx. It needs `WEB_ORIGIN` in `.env`, the files `db_url.txt`, `jwt_secret.txt`, `website_secret.txt` and `vapid_private_key.txt` in `secrets/`, and a PostgreSQL server. Serve it over HTTPS. Run a single instance: the live scores and the chat are in memory.

## Security

To report a vulnerability, follow the [security policy](SECURITY.md). Please do not open a public issue.

## License

See [LICENSE](LICENSE).
