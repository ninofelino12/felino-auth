# API Contract (initial scaffold)

Base path: `/api/v1`

## GET /auth/providers

Returns provider availability and implementation status.

## POST /auth/demo

Development-only endpoint. Returns a demo identity descriptor, not a signed session. Production deployments must disable this route until isolated demo-session issuance and authorization are implemented.

## Planned endpoints

- `GET /auth/google/start`
- `GET /auth/google/callback`
- `POST /auth/email/register`
- `POST /auth/email/login`
- `POST /auth/email/verify`
- `POST /auth/email/forgot-password`
- `POST /auth/email/reset-password`
- `POST /auth/qr/challenges`
- `GET /auth/qr/challenges/{id}`
- `POST /auth/qr/challenges/{id}/approve`
- `POST /auth/qr/challenges/{id}/complete`
- `POST /auth/refresh`
- `POST /auth/logout`

All protected endpoints will use server-validated credentials, consistent error envelopes, request validation, rate limits, and audit events.
