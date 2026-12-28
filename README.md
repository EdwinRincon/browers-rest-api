# BrowersFC REST API

A production-ready REST API for managing a football league system. It is built with Go and organized around Clean Architecture and Hexagonal Architecture principles.

## Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Prerequisites](#prerequisites)
- [Quick Start](#quick-start)
- [Environment Variables](#environment-variables)
- [Running the Application](#running-the-application)
- [Docker Deployment](#docker-deployment)
- [API Documentation](#api-documentation)
- [Database](#database)
- [Security Model](#security-model)
- [Project Structure](#project-structure)
- [Development](#development)
- [CI/CD](#cicd)

## Overview

BrowersFC REST API is a backend service for managing football league operations, including:

- **User management** - Authentication, authorization, and user profiles.
- **Team management** - Create, update, and manage teams.
- **Player management** - Manage the players of the club and its squad in each season.
- **Match management** - Schedule, update, and track matches.
- **Season management** - Organize leagues by season.
- **Lineups** - Record the lineup of the club in its matches and what every player did.
- **Standings and statistics** - Calculated from the matches, never entered by hand. The standings need the results of the whole league.
- **Rivals** - Only a name and the results of their matches. They have no players.
- **Article management** - Publish club news and articles.

## Architecture

This project follows **Hexagonal Architecture** (Ports and Adapters) and clean code principles to keep business logic isolated from frameworks and infrastructure concerns.

```text
┌─────────────────────────────────────────────────────┐
│                   API Layer                         │
│                 (api/handler/)                      │
└──────────────────┬──────────────────────────────────┘
                   │
┌──────────────────▼──────────────────────────────────┐
│              Domain Services Layer                  │
│         (internal/domain/service/)                  │
└──────────────────┬──────────────────────────────────┘
                   │
┌──────────────────▼──────────────────────────────────┐
│                 Domain Models                       │
│                   (domain/)                         │
└──────────────────┬──────────────────────────────────┘
                   │
        ┌──────────┴──────────┐
        │                     │
┌───────▼────────┐   ┌────────▼────────┐
│  Repositories  │   │   DTOs/Mappers  │
│    (Ports)     │   │   (Adapters)    │
└───────┬────────┘   └────────┬────────┘
        │                     │
┌───────▼─────────────────────▼───────────────────────┐
│            Infrastructure / Persistence             │
│      (internal/infrastructure/persistence/)         │
└─────────────────────────────────────────────────────┘
```

### Design Principles

- **SOLID principles** - Clear separation of responsibilities and maintainable abstractions.
- **Dependency injection** - Services depend on interfaces, not concrete implementations.
- **Repository pattern** - Data access is abstracted through domain interfaces.
- **DTOs** - API request and response models are separated from domain entities.
- **Minimal exports** - Only required types and functions are exposed from packages.

## Prerequisites

Make sure you have the following installed:

- **Go** 1.27 or later
- **PostgreSQL** 15+
- **Docker** and **Docker Compose** (optional, for containerized deployment)
- **Git**

## Quick Start

### 1. Clone the repository

```bash
git clone https://github.com/EdwinRincon/browersfc-api.git
cd browersfc-api
```

### 2. Set up environment variables

Create a local `.env.development` file:

```bash
cp .env.example .env.development
```

| File | Used by | Purpose |
|------|---------|---------|
| `.env.development` | `go run ./cmd/browersfc` | Local development, with secrets in `secrets/dev/` |
| `.env` | `docker compose up` | Production, with secrets in `secrets/` |

A local run never reads `.env`. Variables that are already set in the shell take precedence over `.env.development`.

See the [Environment Variables](#environment-variables) section for details.

### 3. Install dependencies

```bash
go mod download
```

### 4. Configure secrets

Create a `secrets/dev/` directory and add the required files. The JWT secret must have at least 32 bytes, or the API does not start.

```bash
mkdir -p secrets/dev
openssl rand -base64 48 > secrets/dev/jwt_secret.txt
printf '%s' 'postgresql://browersfc:browersfc@localhost:5433/browersfc?sslmode=disable' > secrets/dev/db_url.txt
```

### 5. Generate the Swagger docs

`docs/` is not committed, and the application does not compile without it:

```bash
go install github.com/swaggo/swag/cmd/swag@v1.16.6
swag init -g server/server.go --output docs
```

### 6. Start the application

Start the development database first. The schema is migrated automatically when the API starts.

```bash
docker compose -f docker-compose.dev.yml up -d --wait
go run ./cmd/browersfc
```

The API will be available at `http://localhost:5050`.

## Environment Variables

### Core configuration

| Variable | Type | Default | Description |
|----------|------|---------|-------------|
| `PORT` | string | `5050` | API server port |
| `GIN_MODE` | string | - | Set to `debug` for local development. Any other value, or none, uses production security settings. The Docker image sets `release` |
| `LOG_LEVEL` | string | `debug` in development / `info` in production | Log level (`DEBUG`, `INFO`, `WARN`, `ERROR`) |
| `LOG_FORMAT` | string | `text` in development / `json` in production | Log output format |

### Database configuration

| Variable | Type | Required | Description |
|----------|------|----------|-------------|
| `DB_URL_FILE` | string | Yes | Path to the file containing the database URL |

Default connection example:

```text
postgresql://user:password@localhost:5432/browersfc
```

### Authentication

| Variable | Type | Required | Description |
|----------|------|----------|-------------|
| `JWT_SECRET_FILE` | string | Yes | Path to the JWT signing secret file (at least 32 bytes; generate it with `openssl rand -base64 48`) |
| `WEB_ORIGIN` | string | Yes | Scheme and host of the website, for example `https://browersfc.example.com`. It must use HTTPS, except `http://localhost` in development. Browsers can call the API only from it, invitation links point to it, and passkeys are bound to its domain: **changing the domain makes every passkey unusable** |

### Security headers

Security headers are configured automatically based on the environment:

- **Content-Security-Policy** - Restricts resource loading.
- **X-Content-Type-Options** - Prevents MIME type sniffing.
- **X-Frame-Options** - Protects against clickjacking.
- **Strict-Transport-Security** - Tells browsers to use HTTPS.

## Running the Application

### Local development

To start the database, the API and the website together, run `pnpm local` in the [browersfc-web](https://github.com/EdwinRincon/browersfc-web) repository. To run only the API:

```bash
# Standard run
go run ./cmd/browersfc

# Run with database seeding (development only)
go run ./cmd/browersfc -seed
```

### Hot reload

Install `air` for live reload during development:

```bash
go install github.com/air-verse/air@latest
air
```

### Build the binary

```bash
# Build for the current platform
go build -o browersfc ./cmd/browersfc

# Cross-compile for Linux
GOOS=linux GOARCH=amd64 go build -o browersfc ./cmd/browersfc

# Run the binary
./browersfc
```

## Docker Deployment

### Docker Compose

```bash
# Build and start all services (generate the Swagger docs first)
docker compose up -d --build

# View logs
docker compose logs -f api

# Stop services
docker compose down
```

### Multi-stage build

The `Dockerfile` uses a multi-stage build:

1. **Builder stage** - Compiles the Go application.
2. **Runtime stage** - Ships only the compiled binary in a lightweight image.

### Services

| Service | Port | Description |
|---------|------|-------------|
| `api` | `5050` (internal) | BrowersFC REST API |
| `nginx` | `80` | Reverse proxy |

Compose does not start a database. Point `secrets/db_url.txt` at a PostgreSQL server the `api` container can reach.

### Docker secrets

Sensitive data is managed with Docker secrets:

```yaml
secrets:
  db_url:
  jwt_secret:
```

### Container resource limits

```yaml
api:
  limits:
    cpus: '1'
    memory: 1G
  reservations:
    cpus: '0.25'
    memory: 512M
```

## API Documentation

### Swagger / OpenAPI

Interactive API documentation is available at `http://localhost:5050/swagger/index.html`. It is served only when `GIN_MODE=debug`.

To regenerate Swagger documentation:

```bash
go install github.com/swaggo/swag/cmd/swag@v1.16.6
swag init -g server/server.go --output docs
```

### Base path

All endpoints are served under:

```text
/api
```

### Authentication routes

**Public routes**

```text
POST /api/auth/login/begin
POST /api/auth/login/finish
POST /api/auth/invitations/begin
POST /api/auth/invitations/finish
```

**Protected routes**

```text
GET    /api/users/me
GET    /api/users/me/passkeys
POST   /api/users/me/passkeys/begin     (recent login)
POST   /api/users/me/passkeys/finish    (recent login)
DELETE /api/users/me/passkeys/:id       (recent login)
POST   /api/auth/reauthentication/begin
POST   /api/auth/logout
```

**Admin routes**

```text
GET    /api/users
GET    /api/users/:username
POST   /api/admin/users                 (recent login)
PUT    /api/admin/users/:id             (recent login)
DELETE /api/admin/users/:id             (recent login)
POST   /api/admin/users/:id/invitation  (recent login)
```

### Main resource endpoints

- `/api/teams` - Team management
- `/api/club` - Team that owns the website, and its current squad
- `/api/players/:id` - Public profile of a player, without date of birth or injuries
- `/api/admin/players` - Player management, with all their data
- `/api/matches` - Match management, with filters by season, team and status
- `/api/matches/:id/players` - Lineup of the club in a match and what each player did
- `/api/seasons` - Season management
- `/api/seasons/:id/standings` - League table of a season
- `/api/seasons/:id/player-stats` - Player totals of a season
- `/api/articles` - News and articles
- `/api/squad-members` - Players and squad numbers of the club in each season
- `/api/admin/roles` - Roles (read-only)

## Database

### Database engine

- **Primary database**: PostgreSQL 15+
- **ORM**: GORM with parameterized queries

### Schema management

The schema is managed by GORM AutoMigrate (`pkg/orm/orm.go`), which runs on startup. There are no versioned migration files, and AutoMigrate does not drop or rename columns. The GORM models are in `internal/infrastructure/persistence/model/`.

Deletes are permanent: the models do not use soft deletes.

### Connection string example

```text
postgresql://browersfc:password@localhost:5432/browersfc
```

### Database setup

```sql
CREATE DATABASE browersfc;

CREATE USER browersfc WITH PASSWORD 'password';
GRANT ALL PRIVILEGES ON DATABASE browersfc TO browersfc;
```

## Security Model

### Authentication

**Passkeys**

- Only the team has accounts. An administrator creates each one and sends its invitation link, which works once, for 24 hours.
- The link lets the person create a passkey (WebAuthn): the device keeps the private key and asks for a fingerprint, a face or a PIN. The database holds only public keys, so there are no passwords to steal.
- A new invitation is also how a lost device is replaced: using it deletes the previous passkeys and ends every session of the user.
- The database stores only the hash of an invitation. The token goes in the fragment of the link, which browsers do not send to servers.
- Each challenge works once, for 5 minutes, and only for the operation it was created for.
- Operations on accounts and passkeys need a login in the last 5 minutes. Otherwise the API returns 403 with `"reason": "recent_login_required"`, and the client logs the user in again and retries.
- The last passkey of a user, and the last administrator with access, cannot be removed.

**First administrator**

Create the first administrator, or recover access if nobody can log in, from a terminal on the server:

```bash
go run ./cmd/browersfc -invite-admin admin@example.com
```

With Docker Compose, run `docker compose run --rm api -invite-admin admin@example.com`. The command prints an invitation link. Anyone who can run it can become an administrator, so protect the server accordingly.

**Accounts of the previous Google login**

Administrators keep their accounts and need an invitation. The users with other roles (`fan`, `player`) can no longer log in, but nothing is deleted automatically. To see what is left, and to delete it permanently after making a backup:

```bash
go run ./cmd/browersfc -remove-legacy-accounts
go run ./cmd/browersfc -remove-legacy-accounts -confirm
```

**JWT**

- Issued only after using a passkey, and never renewed
- Signed using the secret from `JWT_SECRET_FILE`
- Read from the `token` cookie, or else the `Authorization: Bearer <token>` header
- Contains the user ID, session version, issuer, login time and expiry (1 hour), but no personal data
- Validated on every protected route. The user and role are loaded from the database, so deleting a user or changing a role takes effect immediately
- Revoked by `POST /api/auth/logout`, which ends every session of the user

### Authorization

Role-based access control (**RBAC**) is used throughout the API.

| Role | Permissions |
|------|-------------|
| `admin` | Everything, including all `/api/admin` routes |
| `team` | Non-admin routes (default for new users) |

Some read endpoints are public; the rest require a valid token. See `api/router/`.

### Security headers

```text
Content-Security-Policy: default-src 'self'; script-src 'self'; ...
X-Content-Type-Options: nosniff
X-Frame-Options: DENY
Referrer-Policy: strict-origin-when-cross-origin
Strict-Transport-Security: max-age=31536000; includeSubDomains; preload
```

### Input validation

- All request inputs are validated at the handler boundary.
- Validation uses `github.com/go-playground/validator/v10`.
- Parameterized queries help prevent SQL injection.
- CORS allows only the website in `WEB_ORIGIN`.

### Middleware stack

1. **Request logging middleware** - Provides structured logs.
2. **Recovery middleware** - Turns a panic into a generic 500 response and logs it.
3. **Security headers middleware** - Applies HTTP security headers.
4. **CORS middleware** - Controls cross-origin access.
5. **Body limit middleware** - Rejects request bodies over 1 MiB.
6. **JWT authentication middleware** - Validates the token and loads the user.
7. **RBAC middleware** - Enforces role permissions.
8. **Recent login middleware** - Protects sensitive operations.

### Security events

Security events are logged with an `event` field for monitoring: `login_succeeded`, `login_failed`, `user_created`, `logout`, `authentication_failed`, `access_granted` and `access_denied`. Users are identified by ID; email addresses are not logged.

## Project Structure

```text
browersfc-api/
├── adapter/                          # Hexagonal adapters
│   ├── http/                         # HTTP response mappers
│   ├── mapper/                       # Authentication mappers
│   └── persistence/                  # Entity-to-model mappers
├── api/                              # HTTP API layer
│   ├── constants/                    # Constants and configuration
│   ├── dto/                          # Data Transfer Objects
│   ├── handler/                      # HTTP request handlers
│   ├── middleware/                   # HTTP middleware
│   └── router/                       # Route definitions
├── cmd/browersfc/                    # Application entry point
├── config/                           # Configuration loading
│   ├── app.go                        # App configuration
│   ├── security.go                   # Security configuration
│   └── web.go                        # Website that uses the API
├── docs/                             # Swagger/OpenAPI documentation
├── domain/                           # Entities and repository interfaces
│   ├── *_repository.go               # Repository interfaces (ports)
│   └── *.go                          # Domain models
├── helper/                           # Utility functions
├── internal/                         # Internal-only packages
│   ├── domain/service/               # Domain services
│   └── infrastructure/
│       ├── passkey/                  # WebAuthn verification
│       └── persistence/              # Database adapters
├── pkg/                              # Shared packages
│   ├── jwt/                          # JWT token handling
│   ├── logger/                       # Structured logging
│   ├── orm/                          # GORM setup
│   ├── security/                     # Security helpers
│   ├── seed/                         # Database seeding
│   └── validation/                   # Custom validators
├── server/                           # Server initialization
├── secrets/                          # Gitignored secret files
├── .env                              # Gitignored production variables (Docker Compose)
├── .env.development                  # Gitignored local development variables
├── docker-compose.yml                # Docker Compose configuration
├── docker-compose.dev.yml            # Local development database
├── Dockerfile                        # Multi-stage Docker build
├── go.mod
├── go.sum
└── README.md
```

### Package overview

**`domain/`**

- Contains entities, repository interfaces and sentinel errors.
- Has no direct dependency on frameworks.

**`adapter/`**

- Implements ports and maps data between layers.
- Includes persistence and HTTP-facing adapters.

**`internal/`**

- Contains domain services and infrastructure implementations.
- Prevents external packages from depending on internal application details.

**`api/`**

- Contains handlers, routes, DTOs, and middleware.
- Defines the HTTP boundary of the system.

## Development

### Code standards

- Prefer simple, readable code over clever abstractions.
- Write tests for business logic and services.
- Write comments to explain **why**, not **what**.
- Use clear and descriptive names.
- Handle errors explicitly.
- Follow SOLID principles consistently.

### Run tests

```bash
# Run all tests (repository tests are skipped without TEST_DATABASE_URL)
go test ./...

# Include the repository tests. They erase all data in this database!
TEST_DATABASE_URL='postgres://postgres:test@localhost:5432/browersfc_test' go test ./...

# Run tests with coverage
go test -cover ./...

# Generate an HTML coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Linting

```bash
# Install golangci-lint
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run the linter
golangci-lint run
```

### Seed development data

```bash
go run ./cmd/browersfc -seed
```

This command populates the database with sample:

- Users and roles (fake `@example.com` accounts, which need an invitation to log in)
- The club with its squad, and four rivals with only a name
- Three seasons of matches, with lineups and player data of the club that agree with the results
- Articles

It needs `GIN_MODE=debug` and a database without league data, and it either creates everything or nothing. With league data already present, it changes nothing. Existing roles and users are kept. To start over, delete the league data and seed again. Accounts and passkeys are kept:

```bash
go run ./cmd/browersfc -reset-league-data   # erases seasons, teams, players, matches and articles
go run ./cmd/browersfc -seed
```

The API refuses to start on a database with the league tables of an earlier version. `-reset-league-data` also solves that.

## CI/CD

### Pre-commit checks

Before committing, run:

```bash
go fmt ./...
go vet ./...
go test ./...
golangci-lint run
```

### Production build

```bash
# Build optimized binary
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
  -ldflags="-w -s" \
  -o browersfc ./cmd/browersfc

# Build Docker image
docker build -t browersfc-api:1.0 .
```

---

Built for **BrowersFC**.
