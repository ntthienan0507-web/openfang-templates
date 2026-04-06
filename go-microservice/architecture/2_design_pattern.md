# bTaskee Micro-Agents — Go Service Layout Template

> Skeleton layout áp dụng cho tất cả project Go-based trong bTaskee micro-agents.  
> Chi tiết pattern & best practices xem thêm `2_design_pattern.md`.

---

## 1. Repository Layout (per service)

```text
go-{service-name}/
├── cmd/
│   └── server/
│       └── main.go                 # Entry point, DI wiring, servers, graceful shutdown
│
├── config/
│   └── {env}/
│       └── config.yaml             # Env config (local, dev, staging, prod)
│
├── local/
│   └── base.go                     # ISO code, timezone constants, country-specific flags
│
├── internal/
│   ├── config/
│   │   └── config.go               # Load & validate config (viper, env)
│   │
│   ├── domain/                     # Pure business logic, NO framework imports
│   │   ├── entities/               # Domain models (structs with json/bson tags)
│   │   ├── errors/                 # Error codes + service text (i18n if needed)
│   │   ├── constant/               # Business constants, limits, enums
│   │   ├── services/               # Domain services (validation, calculation)
│   │   ├── strategy/               # Strategy pattern (optional)
│   │   └── builder/                # Builder pattern (optional)
│   │
│   ├── application/
│   │   └── usecases/
│   │       ├── dto/                # Shared DTOs (optional)
│   │       ├── {TaskName}Usecase/  # 1 folder / 1 business task
│   │       │   ├── base.go         # Interface + struct + constructor + orchestrator
│   │       │   ├── dto.go          # Request/Response types for this usecase
│   │       │   ├── 1_validate.go   # Step 1: validate input
│   │       │   ├── 2_execute.go    # Step 2: main logic
│   │       │   └── N_xxx.go        # Step N: extra steps, 1 file/step
│   │       └── {Facade}Usecase/    # Optional facade for grouped tasks
│   │           └── base.go
│   │
│   ├── ports/                      # Hexagonal ports (interfaces)
│   │   ├── inbound/
│   │   │   ├── http/               # HTTP handler interfaces
│   │   │   ├── grpc/               # gRPC server interfaces (optional)
│   │   │   └── consumer/           # Kafka consumer handler interfaces
│   │   └── outbound/
│   │       ├── repository/         # DB repository interfaces
│   │       ├── publisher/          # Kafka publisher interfaces
│   │       ├── services/           # External service interfaces (HTTP/gRPC)
│   │       ├── cache/              # Cache interfaces (optional)
│   │       └── lock/               # Distributed lock interfaces (optional)
│   │
│   ├── adapters/                   # Implementations of ports
│   │   ├── inbound/
│   │   │   ├── http/
│   │   │   │   ├── router.go       # Router + route groups + middleware chain
│   │   │   │   ├── middleware.go   # Error handling, correlation, logging
│   │   │   │   ├── request.go      # Parse/validate helpers
│   │   │   │   ├── response.go     # respondSuccess, respondError, writeAppError
│   │   │   │   └── {name}_handler.go
│   │   │   ├── grpc/               # gRPC server implementation (optional)
│   │   │   └── kafka/              # Kafka consumers
│   │   └── outbound/
│   │       ├── mongodb/            # MongoDB repository implementations
│   │       ├── kafka/              # Kafka publishers
│   │       ├── grpc/               # gRPC clients (optional)
│   │       ├── httpclient/         # HTTP client wrappers (optional)
│   │       ├── cache/              # Redis client implementation (optional)
│   │       └── firebase/           # Firebase, FCM, etc. (optional)
│   │
│   └── bootstrap/                  # Wiring helpers (optional)
│       └── event/
│           └── handler.go          # Register Kafka handlers, etc.
│
├── docs/
│   ├── README.md                   # Service overview, APIs, events, local run
│   ├── EVENTS.md                   # Event schemas & flows
│   ├── RUNBOOK.md                  # Operations guide
│   └── DESIGN.md                   # Service-specific design notes (optional)
│
└── testing/
    ├── mocks/                      # Mock implementations for ports
    ├── usecases/                   # Unit tests for usecases
    ├── handlers/                   # HTTP/Kafka handler tests
    ├── kafka/                      # Integration-style tests around Kafka (optional)
    └── integration/                # Integration tests (Mongo, Redis, ...)
```

---

## 2. Naming Rules (Layout-level)

- **Service folder**: `go-{service-name}` (ví dụ: `go-community-user-service`).
- **Usecase folder**: `{Verb}{Noun}Usecase` (ví dụ: `CreatePostUsecase`, `ManageUserUsecase`).
- **Usecase step files**: `<stepNumber>_camelCase.go` (ví dụ `1_validate.go`, `2_execute.go`).
- **Ports package**:
  - `ports/inbound/http`, `ports/outbound/repository`, …
- **Adapters package**:
  - `adapters/inbound/http`, `adapters/outbound/mongodb`, …

Chi tiết chuẩn naming cho variable/struct/interface/event/usecase xem thêm `3_coding_convention.md`.

---

## 3. How to Use This Layout

1. **Tạo service mới**
   - Copy skeleton từ service gần nhất (ví dụ `go-community-user-service`).
   - Đảm bảo giữ đúng cấu trúc thư mục như trên.
2. **Thêm usecase mới**
   - Tạo folder `internal/application/usecases/{Verb}{Noun}Usecase/`.
   - Tạo `base.go`, `dto.go`, và các file step `1_*.go`, `2_*.go`, ...
3. **Thêm adapter mới**
   - Thêm interface vào `ports/outbound/...`.
   - Implement trong `adapters/outbound/...`.
   - Wire trong `cmd/server/main.go`.

---

## 4. References

- `1_technical_architechture.md` — Kiến trúc tổng thể hệ micro-agents.
- `2_design_pattern.md` — Service design pattern & layout chi tiết.
- `3_coding_convention.md` — Topic naming, event schema, coding rules.
- `4_error_handling.md` — Error handling layout & mapping spec.
- `5_kafka_usecase_layout.md` — Layout cho Kafka usecase (consumer + publisher).
- `6_perpose_service(service-map).md` — Template & checklist cho service map.