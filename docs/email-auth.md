# Email Authentication API

All endpoints are under `/api/v1/auth`.

## Register

`POST /email/register`

```json
{
  "email": "person@example.com",
  "password": "a-long-unique-password",
  "display_name": "Example User"
}
```

Creates an account and stores a bcrypt password hash. Passwords must be at least 12 characters. The current milestone does not send verification email.

## Login

`POST /email/login`

```json
{
  "email": "person@example.com",
  "password": "a-long-unique-password"
}
```

Returns a 15-minute HS256 bearer access token. The signing secret must be at least 32 bytes.

## Configuration

- `DATABASE_URL`: PostgreSQL connection string.
- `JWT_SECRET`: random secret of at least 32 bytes.

## Current limitations

Email verification, password reset, refresh-token rotation, rate limiting, and application-scoped RBAC are not yet implemented. Deploy behind HTTPS and an upstream rate limiter. Do not use this milestone as the sole production security boundary.
