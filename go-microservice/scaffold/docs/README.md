# {{SLUG}}

## Overview
(Mô tả service)

## Tech Stack
- Go 1.21+
- MongoDB 7
- Redis 7
- Kafka (optional)
- Hexagonal Architecture

## Run locally

```bash
# Start infra
docker compose up -d

# Check infra
go run scripts/check_infra.go

# Run service
go run cmd/server/main.go
```

## API Endpoints
(List endpoints)

## Events
Xem `EVENTS.md`
