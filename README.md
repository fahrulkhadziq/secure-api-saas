# Secure API SaaS (Go + GraphQL + Echo + GORM + PostgreSQL + Redis + Docker)

## Overview

This sample app is a clean architecture SaaS API using:

- Go + Echo framework
- GraphQL via `graphql-go`
- Database ORM via `gorm`
- PostgreSQL for persistent storage
- Redis for caching/session
- JWT auth (secure endpoints)
- Docker and docker-compose for local dev

## Quick start

1. Copy `.env.example` to `.env` and adjust.
2. Build and run locally:

```bash
cd "D:/Learn/Node JS/secure-api-saas"
go mod tidy
go run main.go
```

3. Or with Docker Compose:

```bash
docker compose up --build
```

4. Open GraphQL playground:

- `http://localhost:3000/graphql`

## GraphQL sample

### Register

```graphql
mutation {
  register(email: "user@x.com", name: "User", password: "secret") {
    id
    email
    name
  }
}
```

### Login

```graphql
mutation {
  login(email: "user@x.com", password: "secret") {
    token
  }
}
```

### Me

Add header `Authorization: Bearer <token>` then query:

```graphql
query {
  me {
    id
    email
    name
  }
}
```

## Clean code structure

- `internal/config`
- `internal/db`
- `internal/model`
- `internal/repository`
- `internal/service`
- `internal/graphql`
- `internal/routes`

## Notes

- Implement additional validations (email, password strength, etc.) in production.
- Add logging and metrics as needed.
