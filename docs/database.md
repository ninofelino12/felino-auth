# Felino Auth Database

The initial PostgreSQL schema is in `migrations/001_init_auth.sql`.

## Tables

- `users`: canonical user profile and password hash.
- `identities`: provider identities, allowing email and Google to resolve to one user.
- `applications`: registered Felino applications.
- `application_roles`: roles defined by each consuming application.
- `sessions`: session and refresh-token lifecycle records.
- `email_verification_tokens`: one-time email verification token hashes.
- `password_reset_tokens`: one-time password reset token hashes.
- `qr_challenges`: short-lived device pairing challenges.
- `audit_events`: security and account event history.

## Apply migration

Run the SQL using your PostgreSQL migration workflow, for example Neon SQL Editor, before starting email endpoints.

## Important

The first email-auth milestone stores bcrypt password hashes and issues short-lived HS256 access tokens. Email ownership verification, refresh-token rotation, application-scoped authorization, and delivery integration are follow-up work. Do not treat this milestone as a complete production identity platform.
