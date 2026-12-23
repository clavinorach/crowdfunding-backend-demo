# Crowdfunding Backend

A Go REST API for an educational crowdfunding web application. Users can create campaigns, record simulated pledges, and see the resulting progress. This is a sanitized public edition of the original learning project. It does not process real donations or contain the original database, user images, API keys or commit history.

## Tech stack

- Go 1.27.5 and Gin for HTTP routing and validation.
- GORM and SQLite (pure-Go driver) for a self-contained demo. MySQL remains an optional configuration; tests use SQLite.
- JWT (HS256 with expiration), bcrypt password hashing, and campaign ownership checks.
- Atomic pledge confirmation with idempotent status transitions and database-side counter increments. No gateway or external payment callback is used.

## Run locally

Install [Go](https://go.dev/dl/), copy .env.example to .env and set JWT_SECRET to a unique random value of at least 32 bytes. The SQLite default creates an empty local database and schema at startup.

```sh
go mod download
go run .
```

The API listens on http://127.0.0.1:8080 by default. Check GET /health.

## API

All routes below have the /api/v1 prefix. Authenticated requests send Authorization: Bearer <token> from registration or login.

| Method | Route | Behavior |
|---|---|---|
| POST | /users | Register a demo user |
| POST | /sessions | Sign in and receive a one-hour token |
| POST | /email_checkers | Check registration availability |
| GET | /campaigns | List campaigns |
| GET | /campaigns/:id | Campaign detail |
| POST | /campaigns | Create campaign (authenticated) |
| PUT | /campaigns/:id | Edit campaign (owner only) |
| GET | /campaigns/:id/transactions | View pledges (owner only) |
| GET | /transactions | View your pledges |
| POST | /transactions | Create a pending demo pledge |
| POST | /transactions/:id/confirm | Simulate confirmation of your pledge, once only |

Example campaign body: `{"name":"Community garden","short_description":"Grow vegetables","description":"A fictional community garden","perks":"Seed packet","goal_amount":1000000}`.

Example pledge: `{"campaign_id":1,"amount":50000}`. Confirmation updates the local demo database. It never moves money.

## Validation (23 December 2026)

```sh
go test ./...
go vet ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 -show verbose ./...
```

Local educational backend, not a production financial product. Real payments, image uploads (disabled to avoid exposure of original media), external callbacks, production deployment, rate limiting, email verification and a frontend are outside this edition. A public deployment would need independent security review, TLS, rate limiting, and appropriate financial compliance. Store runtime credentials in an ignored local environment file.

Verified: Go tests passed, including a five-request concurrent confirmation test and forced rollback; go vet passed; govulncheck found no known vulnerabilities across 39 modules and the Go standard library. A separate built executable also passed real HTTP requests to loopback (registration, campaign creation, pledge, repeated confirmation, and final totals). MySQL runtime has not been tested.