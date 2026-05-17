# Chirpy

> Project for [Boot.dev](https://boot.dev)'s **Learn HTTP Servers** course.

A JSON REST API server built in Go, backed by PostgreSQL. Chirpy lets users post short messages ("chirps"), manage accounts, and supports a premium membership tier via webhook integration.

## Features

- User registration, login, and JWT-based authentication (access + refresh tokens)
- Create, list, filter, sort, and delete chirps
- Profanity filtering on chirp content
- Chirpy Red premium membership via Polka webhook
- File server for static assets
- Admin metrics endpoint

## Requirements

- Go 1.26+
- PostgreSQL 15+
- [goose](https://github.com/pressly/goose) for migrations
- [sqlc](https://sqlc.dev) for query generation (optional, generated code is included)

## Setup

1. Copy `.env.example` to `.env` and fill in the values:

```env
DB_URL=postgres://user:password@localhost:5432/chirpy?sslmode=disable
PLATFORM=dev
SECRET=your-jwt-secret
POLKA_KEY=your-polka-api-key
```

2. Run database migrations:

```sh
goose -dir sql/schema postgres "$DB_URL" up
```

3. Start the server:

```sh
go run .
```

The server listens on `:8080`.

## API

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/healthz` | Health check |
| POST | `/api/users` | Create user |
| PUT | `/api/users` | Update user (auth required) |
| POST | `/api/login` | Login, returns JWT |
| POST | `/api/refresh` | Refresh access token |
| POST | `/api/revoke` | Revoke refresh token |
| GET | `/api/chirps` | List chirps (supports `?author_id=` and `?sort=asc\|desc`) |
| GET | `/api/chirps/{chirpID}` | Get a chirp |
| POST | `/api/chirps` | Create a chirp (auth required) |
| DELETE | `/api/chirps/{chirpID}` | Delete a chirp (auth required, owner only) |
| POST | `/api/polka/webhooks` | Polka webhook receiver |
| GET | `/admin/metrics` | Request count metrics |
| POST | `/admin/reset` | Reset metrics and users (dev only) |
