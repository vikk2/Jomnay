# Jomnay 💸

A personal expense tracker for Cambodia: track spending in **US dollars and Khmer riel**, see monthly summaries by category, and convert between USD and KHR. Available in English, Khmer and Chinese.

![API CI](https://github.com/vikk2/Jomnay/actions/workflows/api.yml/badge.svg)

> **Status:** the Go API is done. The Flutter app is in progress.

## Features
- Register and log in with JWT authentication
- Categories: 7 defaults created at signup (in the user's language), plus custom ones
- Expenses in USD or KHR, filtered by month and category, with cursor pagination for infinite scroll
- Monthly summary per currency and per category
- USD ↔ KHR exchange rates, cached in Redis, with a fallback when the rate provider is down
- Every response translated into English, Khmer or Chinese (`Accept-Language`)

## Tech stack
| | |
|---|---|
| API | Go, Fiber v3, sqlx |
| Database | PostgreSQL 17 (golang-migrate migrations) |
| Cache | Redis 7 |
| Auth | JWT (HS256), bcrypt |
| CI | GitHub Actions: format, vet, tests with the race detector, build |
| App | Flutter *(in progress)* |

## Design decisions
- **Money is stored as integers** in the smallest unit (cents, riel), never floats, so totals are always exact.
- **Months follow Phnom Penh time**, so an expense at 1 a.m. on January 1 counts in January, not December.
- **Cursor (keyset) pagination** instead of `OFFSET`: no duplicates while scrolling, and it stays fast on large lists.
- **Every query is scoped to the logged-in user** (`AND user_id = $n`), so one user can never read or change another user's data.
- **Signup is one transaction**: the user and their default categories are saved together, or not at all.
- **Rates are cached for 6 hours**, and the last known rate is kept as a fallback (marked `stale`) if the provider goes down.

## Run it locally
Requirements: Go, Docker, and [golang-migrate](https://github.com/golang-migrate/migrate).

```bash
cd jomnay_api
cp .env.example .env          # then set JWT_SECRET_KEY (openssl rand -hex 32)
docker compose up -d          # Postgres on :5433, Redis on :6379
make migrate-up
go run .                      # http://localhost:8080
```

Run the checks:
```bash
go vet ./... && go test ./...
```

## API
All routes are under `/api/v1`. Everything except register and login needs `Authorization: Bearer <token>`.

| Method | Path | |
|---|---|---|
| POST | `/auth/register` | Create an account |
| POST | `/auth/login` | Get a token |
| GET | `/auth/me` | Current user |
| GET, POST | `/categories` | List / create categories |
| PUT, DELETE | `/categories/:id` | Update / delete a category |
| GET, POST | `/expenses` | List (`month`, `category_id`, `cursor`, `limit`) / create |
| GET, PUT, DELETE | `/expenses/:id` | Get / update / delete an expense |
| GET | `/summary?month=2026-12` | Monthly totals |
| GET | `/rates?from=USD&to=KHR` | Exchange rate |

Amounts are in the smallest unit: `"amount": 1250, "currency": "USD"` means $12.50.

## Project structure
```
jomnay_api/
├── main.go            # starts the server
├── configs/           # app, database and Redis setup
├── migrations/        # SQL migrations
├── handler/           # registers every module's routes
├── internal/          # one folder per feature: route → handler → service → repository
│   ├── auth/  category/  expense/  summary/  rate/
└── pkg/               # shared code: middleware, i18n, responses, cursor, period…
```

Exchange rates by [ExchangeRate-API](https://www.exchangerate-api.com).