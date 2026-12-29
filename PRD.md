# PRD: Felino Auth

## 1. Overview

Felino Auth is a reusable authentication service for applications in the Felino ecosystem. It centralizes identity and session handling while allowing each application to define its own roles and permissions.

## 2. Goals

- Support Google, email, QR device pairing, and demo access.
- Expose a consistent REST API.
- Support multiple consuming applications.
- Keep provider secrets and token signing server-side.
- Separate demo identities and data from production.

## 3. User stories

- As a user, I can sign in with my Google account.
- As a user, I can register and sign in using email.
- As a user, I can pair a device by scanning a QR code and explicitly approving the login.
- As a visitor, I can explore a restricted demo environment without registration.
- As an application administrator, I can enable providers and configure application permissions.

## 4. Functional requirements

### Google
- Authorization Code flow handled server-side.
- Validate state and provider response.
- Verify identity claims before resolving the user.
- Support safe account linking only after ownership verification.

### Email
- Registration and email verification.
- Password login and reset.
- Argon2id or bcrypt password hashing.
- Rate limits and abuse protection.

### QR
- Generate cryptographically random, short-lived challenges.
- Display challenge as a QR payload containing an opaque identifier only.
- Require authenticated user approval on a trusted device.
- Consume challenge atomically and only once.
- Expire and revoke pending challenges.

### Demo
- No registration required.
- Clearly label demo mode.
- Restrict permissions and isolate demo data.
- Apply short session expiry and resettable sample data.
- Never allow demo credentials to access production resources.

### Shared
- User identity and profile.
- Application/client registry.
- Access and refresh session lifecycle.
- Logout and session revocation.
- Audit events.
- Provider configuration.

## 5. Non-functional requirements

- HTTPS in production.
- Secure, HttpOnly, SameSite cookies where browser sessions are used.
- Short-lived access tokens and rotating refresh tokens.
- Store only hashed refresh tokens.
- Structured logs without secrets or raw credentials.
- Database migrations and automated tests.
- Health and readiness endpoints.

## 6. Initial API

- GET /health
- GET /api/v1/auth/providers
- POST /api/v1/auth/demo (development scaffold only)

Planned endpoints are documented in docs/api.md.

## 7. Data model (planned)

- users
- identities
- applications
- application_roles
- sessions
- refresh_tokens
- qr_challenges
- email_verification_tokens
- password_reset_tokens
- audit_events

## 8. Acceptance criteria

- Provider availability is discoverable through the API.
- Each provider can be enabled independently.
- QR challenges cannot be replayed after use or expiry.
- Demo permissions are isolated from production.
- Invalid credentials never create a session.
- Protected application APIs validate session and application scope.

## 9. Delivery phases

1. HTTP service skeleton and API contract.
2. PostgreSQL schema and repository layer.
3. Email registration/login and session management.
4. Google OAuth integration.
5. QR device pairing.
6. Demo isolation and application-scoped authorization.
7. Security review, tests, observability, and deployment guide.

## 10. Current status

The repository currently contains the initial Go/Gin service skeleton and documentation. Provider implementations and production session security are not yet complete.
