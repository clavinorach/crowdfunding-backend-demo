# Crowdfunding Backend

**Campaign management and simulated pledges with Go, Gin and SQLite.**

[![Go](https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white)](https://go.dev/) [![CI](https://github.com/clavinorach/crowdfunding-backend-demo/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/clavinorach/crowdfunding-backend-demo/actions/workflows/ci.yml)

A backend-only learning project exploring how authentication, ownership and transaction state fit together in a crowdfunding service. Users register, create campaigns, submit a simulated pledge and inspect campaign progress. This sanitized edition deliberately replaces the historical payment-gateway integration with a local confirmation endpoint. It contains no real donations, original personal data, payment keys or old commit history.

[Architecture](#architecture) · [Run locally](#run-locally) · [API](#api) · [Validation](#validation-23-december-2026)

## Architecture

```mermaid
flowchart LR
  C[HTTP client] --> G[Gin router]
  G --> A[JWT authentication]
  G --> P[Public campaign and auth handlers]
  A --> H[Protected handlers]
  P --> S[User and campaign services]
  H --> S
  H --> T[Transaction service]
  S --> R[GORM repositories]
  T --> R
  R --> D[(SQLite / optional MySQL)]
```

The public API exposes registration, sign-in and campaign browsing. Protected routes resolve the authenticated user before allowing writes. Services enforce ownership and validate domain inputs; repositories perform the database operations.

| Source | Responsibility |
| --- | --- |
| [`main.go`](main.go) | HTTP server, routing, middleware, database initialization |
| [`auth/`](auth/) | Token creation and validation |
| [`handler/`](handler/) | Request binding and API responses |
| [`user/`](user/), [`campaign/`](campaign/) | Account and campaign domains |
| [`transaction/`](transaction/) | Simulated pledge lifecycle and atomic confirmation |
| [`main_test.go`](main_test.go), [`rollback_test.go`](rollback_test.go) | HTTP integration and rollback checks |

### Pledge confirmation

```mermaid
sequenceDiagram
  participant Client
  participant API as Gin API
  participant Service as Transaction service
  participant DB as SQLite
  Client->>API: POST /transactions
  API->>Service: Create pending pledge for authenticated user
  Service->>DB: Insert pending record
  DB-->>Client: Pending pledge via API
  Client->>API: POST /transactions/:id/confirm
  API->>Service: Confirm owned pledge
  Service->>DB: Atomic conditional update and campaign total increment
  alt First successful confirmation
    DB-->>Service: Paid and campaign totals updated
    Service-->>Client: Confirmation response
  else Invalid or already confirmed
    DB-->>Service: No duplicate increment
    Service-->>Client: Conflict or rejection
  end
```

This repository has no frontend, so its interface is the HTTP API rather than a screen-based app. The historical [portfolio case study](https://clavinorach.vercel.app/projects/crowdfunding-platform-backend) describes the original coursework and payment sandbox; the diagrams here describe the sanitized demo specifically.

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
| GET | /users/fetch | Fetch the signed-in user (authenticated) |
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
