# Felino Auth Architecture

## Goal

Provide one identity and session service that Felino applications can integrate through a stable API. Each consuming application remains responsible for its own resource-level authorization and role mapping.

## Provider boundaries

1. Google OAuth 2.0: server-side authorization-code flow, state validation, nonce where applicable, and verified identity claims.
2. Email: registration, verification, login, password reset, and secure password hashing.
3. QR: device pairing challenge with expiry, polling or push notification, explicit user approval, and one-time completion.
4. Demo: isolated sample identity and data, restricted permissions, and short session lifetime.

## Planned components

- Provider adapters
- Identity resolver and account-linking policy
- Session service with access/refresh token rotation
- PostgreSQL repository
- Application/client registry
- RBAC and permission claims
- Audit and security event logging

## Trust boundaries

Provider credentials and signing keys remain server-side. Client applications receive only scoped session credentials. Never trust role or identity fields supplied by a client. Validate tokens and authorization on every protected server request.

## QR pairing lifecycle

Create challenge -> display QR -> user authenticates -> user explicitly approves device -> challenge is atomically consumed -> device receives session. Expired, rejected, or consumed challenges cannot be reused.
