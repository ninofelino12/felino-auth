# Felino Auth

Reusable authentication service for the Felino ecosystem.

## Providers

- **Google**: OAuth 2.0 authorization-code flow (configuration scaffold).
- **Email**: email/password authentication (implementation scaffold; password hashing and verification are planned).
- **QR**: short-lived, single-use device pairing flow (API design scaffold).
- **Demo**: restricted demo sessions with explicit expiry.

## Stack

- Go
- Gin HTTP router
- PostgreSQL / Neon (planned persistence adapter)
- JWT sessions (planned; never accept unsigned or unverified tokens)

## Quick start

```bash
go run ./cmd/server
```

The server listens on `:8080` by default. Set `PORT` to override it.

## API

- `GET /health` - liveness check
- `GET /api/v1/auth/providers` - enabled provider list
- `POST /api/v1/auth/demo` - create a restricted demo session

The demo endpoint is a development scaffold, not production authentication. It returns a clearly marked demo identity and must not grant access to production data.

## Configuration

See `.env.example`. Secrets must be provided through environment variables or a secret manager. Never commit OAuth secrets, signing keys, or database credentials.

## Status

This repository currently provides the service skeleton and provider/API boundaries. Google OAuth, email verification, secure password storage, QR pairing, persistent sessions, refresh-token rotation, and RBAC require implementation and tests before production use.

## Security principles

- Hash passwords with Argon2id or bcrypt; never store plaintext.
- Validate Google ID tokens or complete the OAuth code flow server-side.
- QR challenges must be random, short-lived, bound to a device/session, and single-use.
- Demo identities must be isolated from production data and permissions.
- Use HTTPS, secure cookies where applicable, rate limits, CSRF protections, and audit logs.
- Store only hashed refresh tokens and rotate them on use.
