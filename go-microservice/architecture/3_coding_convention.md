# Coding Convention (Final)

## I. System Architecture

1. **Microservices**
   - Mỗi bounded context triển khai thành một service độc lập.
   - Mỗi service có CI/CD riêng và bộ tài liệu riêng (README, EVENT docs, RUNBOOK).

2. **Event-driven design**
   - Giao tiếp giữa service chủ yếu qua event (Kafka).
   - HTTP/gRPC/WebSocket chỉ dùng cho inbound từ client hoặc các contract đặc biệt.
   - Tracing và correlation bắt đầu từ `BaseEvent` trong event flow.

## II. Project Structure

1. **Hexagonal architecture**
   - `domain`/`usecase` không phụ thuộc vào framework/transport/storage.
   - `ports` nằm trong domain/usecase; adapter implement ports ở layer ngoài cùng.
   - `cmd/server` (hoặc main) làm nhiệm vụ wiring: map adapter <-> ports <-> config.

2. **Strategy pattern**
   - Dùng cho nghiệp vụ có nhiều biến thể/chính sách.
   - Domain chọn strategy qua interface; không phụ thuộc implementation cụ thể.

## III. Variable Types

1. **Time**
   - Luôn dùng `*time.Time` cho kiểu ngày giờ. !(important/ avoid to conflict time format)

2. **Money**
   - Luôn dùng `float64` cho kiểu tiền tệ.

## IV. Coding Convention

### 1. Event (Kafka)

#### a) Topic naming

- Mỗi flow được chia thành 2 loại topic:
  - `*.command.v1`
  - `*.event.v1`
- Prefix theo service/process “nhận và xử lý command”:
  - Các topic của **command được promotion service xử lý** phải đặt là: `promotion.command.v1`.
- Topic name và các mapping tương ứng được define tập trung (shared) để tránh drift giữa các service.

#### b) Event schema & naming

- **command schema**:
  - `{ BaseEvent, Payload: { ... } }`
- **event schema (response)**:
  - `{ BaseResponseEvent, Payload: { ... } }`
- `Payload` struct name theo format:
  - `PromotionValidateRequestData`, `PromotionValidateResponseData`, ...
- Handler được route theo **event type** (không route theo topic).

#### c) Publisher convention (success/failed)

- Publisher method nên được tách theo hướng:
  - `PublishXxxCommand(ctx, payload)` (nếu là command)
  - `PublishXxxEvent(ctx, payload)` (nếu là event success/validated/reserved...)
  - `PublishXxxFailedEvent(ctx, appErr)` (nếu là event thất bại)
- Tránh tự tạo event struct trực tiếp ở nhiều nơi. Quy ước:
  - Adapter lấy `BaseEvent` từ context.
  - Adapter wrap `payload` vào event struct.
  - Event status/success-failed thể hiện qua publish method (tự động bởi publisher), không hardcode trong domain.

#### d) Central definition

- Event schema JSON, event name, event type, topic name phải được define trong thư viện/khung shared (ví dụ `go-micro-kit`) dùng chung cho team.

### 2. Constant

- Không dùng magic constants trực tiếp trong source.
- Constant phải được define ở:
  - project hiện tại, hoặc
  - shared project nếu nhiều nơi dùng chung.
- Các constant đã có sẵn trong `go-services-model-v2/globalConstant`:
  - `USER_TYPE` (ASKER, TASKER)
  - `TASK_STATUS` (POSTED, PENDING_PAYMENT, ...)
  - `TASK_PAYMENT_STATUS` (NEW, PAID, ERROR)
  - `USER_STATUS` (ACTIVE, DISABLED, ...)
  - `PAYMENT_METHOD` (CASH, CARD, CREDIT, ...)

### 3. Naming

- Variable: `camelCase`
- Function: `camelCase`
- Struct: `PascalCase`
- Interface: `IPascalCase`
- File name: `<stepNumber>_camelCase.go`
  - Ví dụ: `1_validateRequest.go`
- Event struct: `PascalCase` tương ứng event type
  - Ví dụ:
    - `PromotionValidateRequestEvent`
    - `PromotionValidatedEvent`
    - `PromotionValidateFailedEvent`
- Usecase name: `Verb + Noun + UseCase`
  - Ví dụ: `CreateOrderUseCase`, `CancelBookingUseCase`, `CalculatePricingUseCase`

### 4. Error Handling

- `error.New` và `fmt.Errorf` chỉ dùng khi không có raw error từ lib/framework/validate.
- Ưu tiên dùng `errkit` (tạo error code chuẩn và metadata).
- Không sử dụng `panic` trong code nghiệp vụ.
- Error codes:
  - phải được tạo trong package/mô-đun `errors`
  - không define inline trong source
  - luôn có prefix theo service (ví dụ `PR0001`, `PM0001`, ...)
- Retryability & HTTP mapping:
  - Lỗi do user -> 400 -> `Retryable = false`
  - Lỗi do hệ thống -> 500 -> `Retryable = true`
  - Lỗi network, Kafka,... -> 503 -> `Retryable = true`

### 5. Logging

- Bắt buộc structured logging.
- Không dùng `log.Println`, `fmt.Println`, ...
- Logger nên log các field chính:
  - `stepName`
  - `errorCode`
  - `rawError`
  - `input`/`payload`

### 6. Tracing & Params

1. **TracingKey trong context**
   - Luôn là `BaseEvent{}`.
   - Không dùng bất kỳ tracing key tùy ý nào khác.

2. **BaseEvent fields**
   - Trong `BaseEvent` có: `TraceID`, `CorrelationID`, `CausationID` (và các field trace cần thiết).

3. **Propagation qua Kafka**
   - Khi consumer nhận event:
     - adapter extract `BaseEvent` và đưa vào context
     - truyền xuống domain/usecase chỉ là `payload` (không truyền nguyên event)
   - Trong domain/usecase, nếu cần trace id để log:
     - lấy bằng `ctx.Value(BaseEvent{})`

4. **Propagation qua publisher**
   - Publisher trích xuất `BaseEvent` từ context trước khi publish.
   - Domain không tạo/không dùng bất kỳ thứ gì liên quan `BaseEvent`.

### 7. Collection & Repository

1. Mỗi “collection”:
   - implement đủ port + adapter cho repository.
   - usecase chỉ gọi port; main/cmd mapping adapter vào port.

2. Naming collection:
   - Tên collection phải dùng từ `go-services-model-v2/globalCollection` nếu đã có.
   - Nếu cần tạo mới: dùng format `<lowerCaseIsoCode>_collectionName`.

### 8. Websocket Response

- Response trả user qua WebSocket phải dùng cùng pattern với event response:
  - `BaseResponseEvent` + `Payload`

### 9. Testing

1. **Unit tests**
   - Coverage tối thiểu: `>= 80%` cho từng package.
   - Mock tất cả external dependencies (ports).

2. **Trace preservation**
   - Unit test phải xác nhận rằng mọi event publish sau xử lý vẫn giữ thông tin trace:
     - `traceID`, `correlationID`, `causationID`, ...
   - Đảm bảo trace không bị mất khi adapter wrap/publish.

### 10. Documentation

1. **README (per service)**
   - Purpose (mục tiêu service)
   - Inbound API (REST/gRPC/WebSocket)
   - Outbound events (events publish/consume)
   - Dependencies (Mongo/Redis/Kafka topics)
   - Local run instruction

2. **API Documentation**
   - Contract inbound: OpenAPI/Proto
   - Ví dụ request/response
   - Error codes và mapping

3. **Event Documentation (per service)**
   - JSON schema event
   - Example payload
   - Idempotency key (nếu có)
   - `correlationId`, `traceId`
   - Retry/DLQ policy

4. **Use Case Documentation**
   - Flow chart/sequence diagram cho từng usecase
   - Fallback (nếu có), fallback tiếng Việt nếu không override

5. **Data Model Documentation**
   - JSON schema + example payload
   - Idempotency key, `correlationId`, retry/DLQ policy nếu áp dụng

6. **Error Handling & Logging Spec**
   - Danh sách error codes (errkit)
   - Mapping sang HTTP status
   - Structured logging fields

7. **Deployment Guide (Service-level)**
   - Dockerfile
   - Config env
   - Helm values (nếu dùng)
   - Health/readiness endpoints

8. **Runbook (Service-specific)**
   - Cách debug/logs
   - Cách replay DLQ riêng
   - Common failure patterns và cách xử lý

### 11. CI/CD

- Dùng GitLab CI/CD.
- Auto deploy khi merge vào:
  - `main`
  - `staging`

---

## 12. References

- `1_technical_architechture.md` — Kiến trúc tổng thể hệ micro-agents.
- `2_design_pattern.md` — Service design pattern & layout chi tiết.
- `3_coding_convention.md` — Topic naming, event schema, coding rules.
- `4_error_handling.md` — Error handling layout & mapping spec.
- `5_kafka_usecase_layout.md` — Layout cho Kafka usecase (consumer + publisher).
- `6_perpose_service(service-map).md` — Template & checklist cho service map.

---

## Summary of changes (this final version)

- Hợp nhất chuẩn trong `docs/CODING_CONVENTION.md` với review `docs/COMMUNITY_CODING_CONVENTION_REVIEW.md`.
- Chuẩn hóa lại cấu trúc tài liệu theo các phần: kiến trúc, event, naming, error/logging, tracing, testing, documentation, CI/CD.
- Loại bỏ các tham chiếu path tuyệt đối; giữ quy ước kỹ thuật cốt lõi (topic naming, schema wrap `{BaseEvent/BaseResponseEvent, Payload}`, errkit, structured logging, trace propagation, collection naming, test >= 80%).
