# HighFive Backend

REST API for the HighFive Google Maps review reputation management platform. Built with Go, Gin, GORM, and PostgreSQL.

## Architecture

```
cmd/api/
  main.go                           # Entrypoint
  di/container.go                   # Dependency injection & routing
internal/
  domain/entity/                    # Core domain models (Merchant, GoogleConnection, Store)
  auth/
    domain/service/                 # JWT, BCrypt, AES encryption
    domain/valueobject/             # Email, Password value objects
    handler/                        # Auth HTTP handlers + DTOs
    handler/middleware/             # JWT auth middleware
    usecase/                        # Auth business logic
    repository/                     # Auth repository (Merchant persistence)
  merchant/
    domain/entity/                  # Merchant domain entities
    handler/                        # Google, Store, Profile HTTP handlers + DTOs
    usecase/                        # Google, Store, Profile business logic
    repository/                     # GORM repositories + ORM models
foundation/
  config/                           # Environment-based configuration
  database/                         # PostgreSQL connection + auto-migration
  http/                             # Response helpers, context keys, CORS middleware
  infrastructure/google/            # OAuth2 client, Google My Business Places client
  logger/                           # Zap structured logging
docs/                               # Auto-generated Swagger documentation
```

The codebase follows **clean architecture** with clear separation between domain, usecase, handler, and repository layers. Dependencies flow inward — handlers depend on usecases, usecases depend on repository interfaces, and repository implementations depend on GORM.

## Prerequisites

- Go 1.24+
- PostgreSQL 17+ (or Docker)
- Google Cloud project with OAuth 2.0 credentials and Google My Business API enabled

## Getting Started

### 1. Start PostgreSQL

```bash
make docker-up
```

This starts a PostgreSQL 17 container on port 5432 with database `highfive`.

### 2. Configure Environment

```bash
cp .env.example .env
```

Edit `.env` with your values:

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | Database user | `highfive` |
| `DB_PASSWORD` | Database password | `highfive` |
| `DB_NAME` | Database name | `highfive` |
| `DB_SSLMODE` | PostgreSQL SSL mode | `disable` |
| `JWT_SECRET` | Secret key for JWT signing | _(required)_ |
| `JWT_EXPIRY_HOURS` | Token expiry in hours | `72` |
| `GOOGLE_CLIENT_ID` | Google OAuth client ID | _(required)_ |
| `GOOGLE_CLIENT_SECRET` | Google OAuth client secret | _(required)_ |
| `GOOGLE_REDIRECT_URL` | OAuth callback URL | `http://localhost:8080/api/v1/google/callback` |
| `AES_KEY` | 32-byte key for encrypting refresh tokens | _(required)_ |
| `FRONTEND_URL` | Frontend app URL (for OAuth redirects) | `http://localhost:5173` |

### 3. Run the Server

```bash
make run
```

The API starts on `http://localhost:8080`. Database tables are auto-migrated on startup.

## API Endpoints

Interactive documentation available at **http://localhost:8080/swagger/index.html** when the server is running.

### Auth

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| `POST` | `/api/v1/auth/register` | No | Register a new merchant |
| `POST` | `/api/v1/auth/login` | No | Login and receive JWT |

### Merchant Profile

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| `GET` | `/api/v1/merchant/profile` | Bearer | Get current merchant profile |
| `PUT` | `/api/v1/merchant/profile` | Bearer | Update name, phone, image URL |

### Google Accounts

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| `GET` | `/api/v1/google/connect` | Bearer | Get Google OAuth authorization URL |
| `GET` | `/api/v1/google/callback` | No | OAuth callback (redirects to frontend) |
| `GET` | `/api/v1/google/accounts` | Bearer | List linked Google accounts |
| `DELETE` | `/api/v1/google/accounts/:id` | Bearer | Disconnect a Google account |

### Stores

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| `GET` | `/api/v1/stores` | Bearer | List merchant's managed stores |
| `POST` | `/api/v1/stores` | Bearer | Add a store (max 10 per merchant) |
| `DELETE` | `/api/v1/stores/:id` | Bearer | Remove a store |
| `GET` | `/api/v1/stores/discover` | Bearer | Discover stores from Google My Business |

### Health

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| `GET` | `/health` | No | Health check |

## Authentication

The API uses **JWT Bearer tokens**. After registering or logging in, include the token in subsequent requests:

```
Authorization: Bearer <token>
```

All responses from protected endpoints follow a standard envelope:

```json
{
  "success": true,
  "data": { ... }
}
```

Error responses:

```json
{
  "success": false,
  "message": "error description"
}
```

Auth endpoints (`/auth/*`) return the token directly without the envelope wrapper.

## Google OAuth Flow

1. Frontend calls `GET /api/v1/google/connect` to receive an `auth_url`
2. User is redirected to Google's consent screen
3. Google redirects back to `GET /api/v1/google/callback` with `state` and `code`
4. Backend validates the HMAC-signed state, exchanges the code for tokens, fetches user info, and stores the encrypted refresh token
5. Backend redirects to `FRONTEND_URL/google/callback?status=success` (or `?error=...`)

Refresh tokens are AES-encrypted before storage. The OAuth state parameter is HMAC-SHA256 signed to prevent CSRF.

## Store Capacity

Each merchant can manage a maximum of **10 stores**. The limit is enforced in the store usecase layer. Attempting to add an 11th store returns a `403 Forbidden` response.

## Development

```bash
make run          # Start development server
make test         # Run tests with race detection + coverage
make lint         # Run golangci-lint
make build        # Build production binary to bin/api
make docker-up    # Start PostgreSQL container
make docker-down  # Stop PostgreSQL container
```

### Regenerating Swagger Docs

After modifying handler annotations:

```bash
swag init -g cmd/api/main.go -o docs
```

Requires `swag` CLI: `go install github.com/swaggo/swag/cmd/swag@latest`

## Docker

Build and run the full stack:

```bash
docker-compose up -d
```

This starts both PostgreSQL and the API. The API binary is built in a multi-stage Docker build with Alpine for a minimal image.

## Project Conventions

- No comments unless absolutely necessary — code should be self-explanatory
- Clean architecture: domain entities have no framework dependencies
- Repository interfaces defined alongside domain code, implementations use GORM
- Handlers convert between HTTP and domain via DTOs
- All sensitive data (refresh tokens) encrypted at rest with AES-256
