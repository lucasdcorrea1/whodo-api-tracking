# whodo-api-tracking

[![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Docker](https://img.shields.io/badge/Docker-ready-2496ED?logo=docker&logoColor=white)](https://www.docker.com/)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

Whodo Tracking API — Go microservice for activity tracking and time-on-task aggregation.

> Part of the [Whodo](https://whodo.com.br/) microservices suite.

## Architecture

Clean Architecture layout under `internal/`:

```
.
â”œâ”€â”€ cmd/                # Service entry point
â”œâ”€â”€ internal/
â”‚   â”œâ”€â”€ app/            # Composition root
â”‚   â”œâ”€â”€ domain/         # Domain entities and contracts
â”‚   â”œâ”€â”€ interfaces/     # Inbound adapters (HTTP, MQ)
â”‚   â””â”€â”€ presentation/   # Request/response shaping
â”œâ”€â”€ scripts/            # Operational helpers
â”œâ”€â”€ shared/             # Cross-cutting helpers
â”œâ”€â”€ Dockerfile          # Container build
â”œâ”€â”€ Procfile            # Process definition
â””â”€â”€ .gitlab-ci.yml      # GitLab CI pipeline
```

> The exact subfolders under `internal/` may vary â€” check the repository for the authoritative layout.

## Requirements

- [Go](https://go.dev/dl/) **1.22+**
- A running Postgres instance (or the database your service uses)

## Getting started

```bash
git clone https://github.com/lucasdcorrea1/whodo-api-tracking.git
cd whodo-api-tracking
cp .env.example .env  # if available
go run ./cmd
```

## Environment variables

The service is configured via `.env`. Check the startup code under `internal/` for the authoritative list of variables â€” typical values include:

```env
DB_DSN=host=localhost user=postgres password=postgres dbname=whodo port=5432 sslmode=disable
HTTP_PORT=8080
AUTH_API_URL=https://api.example.com/auth
```

## Docker

```bash
docker build \
  --build-arg GITLAB_USERNAME=$GITLAB_USERNAME \
  --build-arg GITLAB_TOKEN=$GITLAB_TOKEN \
  -t whodo-api-tracking .

docker run -p 8080:8080 --env-file .env whodo-api-tracking
```

## Author

**Lucas Damas Correa**
- GitHub: [@lucasdcorrea1](https://github.com/lucasdcorrea1)
- LinkedIn: [lucas-damas](https://www.linkedin.com/in/lucas-damas/)
