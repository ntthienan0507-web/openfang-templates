# bTaskee Micro-Agents — Technical Architecture

> High-level technical overview for micro-agents.  
> Chi tiết triển khai xem thêm ở: `2_design_pattern.md`, `3_coding_convention.md`, `4_error_handling.md`, `5_kafka_usecase_layout.md`.

---

## 1. Overall Architecture

- **Style**: Microservices + Event-driven.
- **Bounded Context**: Mỗi domain chính (user, post, interaction, notification, social, booking, promotion, …) là **một service độc lập**.
- **Communication**:
  - Internal giữa services: **Kafka events** (ưu tiên).
  - External / client: **HTTP/gRPC/WebSocket** qua API Gateway (Kong).
- **Architecture per service**: **Hexagonal (Ports & Adapters)** theo template trong `2_design_pattern.md`.

---

## 2. Service Layering (Per Service)

Mỗi service Go (`go-{service-name}`) tuân thủ layering sau (chi tiết thư mục xem `2_design_pattern.md`):

- **Entry / Transport Layer**
  - HTTP handlers, gRPC server, WebSocket handlers.
  - Kafka consumers (inbound events).
  - Nhiệm vụ:
    - Parse & validate input (request/event).
    - Map sang DTO / domain model.
    - Chuyển error từ usecase → HTTP status / event error.

- **Application Layer (Usecases)**
  - Các `*UseCase` theo chuẩn `Verb + Noun + UseCase`.
  - Orchestrate business flow, gọi các **ports**:
    - repository
    - publisher
    - external services
    - cache / lock
  - Không phụ thuộc Mongo, Kafka, HTTP cụ thể.

- **Domain Layer**
  - `entities`, `value objects`, `domain services`, business rules thuần Go.
  - Không import framework, không biết gì về DB, Kafka, HTTP.
  - Error codes & business constants theo chuẩn `3_coding_convention.md` + `4_error_handling.md`.

- **Infrastructure / Adapters Layer**
  - Inbound adapters: HTTP, gRPC, Kafka (implement inbound ports).
  - Outbound adapters: Mongo repository, Redis cache, Kafka publisher, HTTP/gRPC clients, …
  - Thực thi interfaces được define trong `internal/ports`.
  - Wiring được thực hiện thủ công trong `cmd/server/main.go` (xem `2_design_pattern.md`).

---

## 3. Data & Storage

- **Primary datastore**: MongoDB
  - Mỗi service có schema riêng.
  - Tên collection:
    - Ưu tiên dùng từ `go-services-model-v2/globalCollection`.
    - Nếu tạo mới: format `<lowerCaseIsoCode>_collectionName` (ví dụ `vn_community_posts`).
  - Repository pattern:
    - Ports dùng typed entities (không dùng `bson.M` trong domain/usecase).
    - Implement chi tiết xem trong `2_design_pattern.md` (Typed Repository Pattern).

- **Caching**
  - Redis được dùng cho:
    - Hot data (profile, feed summary, feature flags).
    - Idempotency keys, rate limiting, distributed locks.
  - Tất cả access qua outbound ports (`cache`, `lock`) để giữ hexagonal.

---

## 4. Messaging & Events

Chi tiết naming & payload xem `3_coding_convention.md` + `5_kafka_usecase_layout.md`. Tóm tắt:

- **Broker**: Kafka.
- **Topic naming**:
  - Mỗi flow có 2 loại topic:
    - `*.command.v1` (command vào service).
    - `*.event.v1` (event phản hồi/kết quả).
  - Ví dụ: mọi command xử lý bởi promotion service → `promotion.command.v1`.

- **Event schema**:
  - Command:
    - `{ BaseEvent, Payload: { ... } }`
  - Event (response):
    - `{ BaseResponseEvent, Payload: { ... } }`
  - `Payload` struct name theo format:
    - `PromotionValidateRequestData`, `PromotionValidateResponseData`, …

- **Handlers & publishers**:
  - Handler route theo **event type**, không theo topic.
  - Publisher tách rõ:
    - `PublishXxxCommand(ctx, payload)`
    - `PublishXxxEvent(ctx, payload)`
    - `PublishXxxFailedEvent(ctx, appErr)`
  - Adapter:
    - Lấy `BaseEvent` từ context.
    - Wrap `payload` vào event struct.
    - Set status dựa trên loại publisher (success/failed).

- **Central definition**:
  - Event schema, event name, event type, topic name → define tập trung tại shared libs (ví dụ `go-micro-kit`).

---

## 5. Tracing, Correlation & Context

- **BaseEvent**:
  - Chứa `traceId`, `correlationId`, `causationId` (chi tiết trong `3_coding_convention.md`).
  - Là key chính để trace toàn flow event-driven.

- **correlationId**:
  - ID của toàn bộ 1 business flow (từ request đầu đến response cuối cùng).
  - Mọi event trong flow (kể cả compensate) phải forward nguyên `correlationId`.

- **traceId**:
  - ID trong phạm vi 1 service.
  - Khi service nhận request (HTTP/gRPC/Kafka):
    - Tạo `traceId` mới (hoặc lấy từ upstream nếu có).
    - Dùng xuyên suốt logs trong service đó.

- **Context propagation**:
  - Consumer:
    - Extract `BaseEvent` → put vào context bằng key `BaseEvent{}`.
    - Truyền xuống usecase/domain chỉ là **payload**, không full event.
  - Domain/usecase:
    - Nếu cần trace: `ctx.Value(BaseEvent{})`.
  - Publisher:
    - Lấy `BaseEvent` từ context.
    - Wrap vào event trước khi publish.

---

## 6. Observability & Reliability

- **Logging**:
  - Structured logging (zap hoặc tương đương).
  - Quy tắc xem thêm `3_coding_convention.md` + `4_error_handling.md`.
  - Log các field:
    - `traceId`, `correlationId`
    - `errorCode`
    - `stepName`
    - input/payload liên quan (đã mask PII nếu cần).

- **Metrics & Tracing**:
  - Dùng Prometheus / OpenTelemetry (tuỳ môi trường).
  - Mục tiêu:
    - Latency, throughput, error rate cho mỗi endpoint/usecase.
    - Distributed trace theo `correlationId` qua nhiều service.

- **Reliability**:
  - Kafka:
    - Retry, DLQ per topic (chi tiết use-case trong `5_kafka_usecase_layout.md`).
    - Idempotent consumer cho các flow quan trọng.
  - HTTP/gRPC outbound:
    - Timeout, circuit breaker, retry (nếu idempotent).
  - Runbook:
    - Mỗi service có `docs/RUNBOOK.md` hướng dẫn debug, replay DLQ, xử lý các lỗi thường gặp.

---

## 7. Security & API Gateway

- **API Gateway**: Kong (xem `infrastructure/kong/kong.yml`).
  - Authentication / Authorization.
  - Rate limiting, throttling.
  - Routing tới các community services.

- **Service boundary**:
  - Service không trust toàn bộ input từ gateway.
  - Luôn re-validate data tại adapter layer.
  - Không log raw PII; nếu cần, phải mask/hash.

---

## 8. CI/CD & Environments

- **CI/CD**:
  - GitLab CI/CD cho tất cả service (chi tiết convention trong `3_coding_convention.md`).
  - Pipeline:
    - Build + unit test (coverage ≥ 80%).
    - Optional: integration test (Mongo/Kafka thật).
    - Auto deploy khi merge vào:
      - `staging`
      - `main`

- **Environments**:
  - Cấu hình qua `config/{env}/config.yaml` (xem `2_design_pattern.md`).
  - Mỗi môi trường có:
    - Kafka cluster riêng hoặc namespace riêng.
    - Mongo cluster/DB riêng.

---

## 9. References

- `1_technical_architechture.md` — Kiến trúc tổng thể hệ micro-agents.
- `2_design_pattern.md` — Service design pattern & layout chi tiết.
- `3_coding_convention.md` — Topic naming, event schema, coding rules.
- `4_error_handling.md` — Error handling layout & mapping spec.
- `5_kafka_usecase_layout.md` — Layout cho Kafka usecase (consumer + publisher).
- `6_perpose_service(service-map).md` — Template & checklist cho service map.

