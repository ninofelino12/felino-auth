# Felino Auth

Reusable authentication service for applications in the Felino ecosystem.

## Providers

- **Email**: registration and login with bcrypt password hashing and short-lived HS256 access tokens.
- **Google**: OAuth 2.0 authorization-code flow (planned).
- **QR**: short-lived, single-use device pairing flow (planned).
- **Demo**: restricted development scaffold. It does not create a production-authenticated session.

## Stack

- Go 1.23
- Gin
- PostgreSQL / Neon via pgx
- bcrypt password hashing
- JWT access tokens

## Quick start

1. Create a PostgreSQL database and apply `migrations/001_init_auth.sql`.
2. Configure environment variables:

```bash
export DATABASE_URL='postgres://...'
export JWT_SECRET="$(openssl rand -hex 32)"
```

3. Run:

```bash
go mod tidy
go run ./cmd/server
```

The server listens on `:8080` by default. Without database configuration and a JWT secret of at least 32 bytes, email endpoints return HTTP 503 while health checks remain available.

## Discord access logging

Set `DISCORD_WEBHOOK_URL` to your Discord channel webhook URL to receive a message for every HTTP request handled by the service, including `/health`. Leave it empty to disable notifications. Delivery is asynchronous and best-effort: an invalid URL, Discord outage, or timeout will not change the API response. Messages include method, path, HTTP status, and duration only. Query strings, request bodies, passwords, bearer tokens, and request headers are not sent.

Configure the variable in your deployment environment or local `.env` loader. Never commit the actual webhook URL because it grants permission to post to that Discord channel.

## API

- `GET /health`
- `GET /api/v1/auth/providers`
- `POST /api/v1/auth/email/register`
- `POST /api/v1/auth/email/login`
- `POST /api/v1/auth/demo` (development scaffold only)

See [docs/email-auth.md](docs/email-auth.md) and [docs/database.md](docs/database.md).

## Security status

Email registration and login are an initial implementation milestone, not a complete production identity platform. Email verification, password reset, refresh-token rotation, rate limiting, session revocation, and application-scoped RBAC remain outstanding. Deploy behind HTTPS and an upstream rate limiter. Never commit secrets or expose production resources to demo identities.
