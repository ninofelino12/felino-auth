# API Contract

Base path: `/api/v1`

## GET /auth/providers

Returns provider availability and implementation status.

## POST /auth/email/register

Creates an email account and stores a bcrypt password hash. Requires the database migration and JWT secret configuration. Email ownership verification is not yet implemented, so this endpoint is not ready for public production registration.

## POST /auth/email/login

Checks the email/password pair and returns a 15-minute HS256 access token. The token is not yet scoped to an application; consuming apps must not treat it as a complete RBAC solution.

## POST /auth/demo

Development-only scaffold. Returns a demo identity descriptor, not a signed session. Production deployments must disable this route until isolated demo-session issuance and authorization are implemented.

## Planned endpoints

- `GET /auth/google/start`
- `GET /auth/google/callback`
- `POST /auth/email/verify`
- `POST /auth/email/forgot-password`
- `POST /auth/email/reset-password`
- `POST /auth/qr/challenges`
- `GET /auth/qr/challenges/{id}`
- `POST /auth/auth/qr/challenges/{id}/approve`
- `POST /auth/qr/challenges/{id}/complete`
- `POST /auth/refresh`
- `POST /auth/logout`

Rate limiting, audit events, email verification, refresh-token rotation, and application-scoped RBAC remain required before production use.
