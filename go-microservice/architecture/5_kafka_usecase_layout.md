# Kafka Usecase Layout — Base Guide

> Layout & wiring pattern chung cho Kafka usecase (consumer + usecase + publisher) trong các service Go.  
> Ví dụ chi tiết xem thêm `2_design_pattern.md`, `1_technical_architechture.md`.

---

## 1. High-level Pattern

- **Usecase**:
  - Chỉ xử lý business logic.
  - Không publish Kafka.
  - Signature chuẩn:  
    `HandleXxxCommand(ctx context.Context, payload *RequestType) (*ResponseType, error)`
- **Inbound Kafka handler (consumer adapter)**:
  - Parse message → gọi usecase → publish success/failed event.
- **Publisher (outbound adapter)**:
  - Build event theo schema chuẩn `{ BaseEvent/BaseResponseEvent, Payload }`.
  - Publish lên topic `*.command.v1` hoặc `*.event.v1` theo `3_coding_convention.md`.

---

## 2. Folder Layout (per service)

```text
go-{service-name}/
├── cmd/
│   └── server/main.go                        # Wiring: usecases + kafka consumer + publisher
│
├── internal/
│   ├── application/
│   │   └── usecases/
│   │       └── {Domain}Usecase/
│   │           ├── base.go                   # I{Domain}Usecase interface + struct + ctor
│   │           ├── dto.go                    # Request/Response types cho command/event
│   │           └── N_handleXxx.go            # Các step / method cụ thể
│   │
│   ├── ports/
│   │   ├── inbound/
│   │   │   └── consumer/
│   │   │       └── {domain}_command_handler.go  # Interfaces cho Kafka command handler
│   │   └── outbound/
│   │       └── publisher/
│   │           └── {domain}_publisher.go     # Interfaces cho Kafka publisher
│   │
│   ├── adapters/
│   │   ├── inbound/
│   │   │   └── kafka/
│   │   │       ├── base.go                   # Subscribe + unified wrapper
│   │   │       ├── wrapper.go                # Route eventType → handler method
│   │   │       └── {domain}_command_handler.go  # Implement handler: parse → usecase → publish
│   │   └── outbound/
│   │       └── kafka/
│   │           └── {domain}_publisher.go     # Implement publisher methods
│   │
│   └── bootstrap/
│       └── event/
│           └── handler.go                    # Gom handlers + subscribe topics
│
└── docs/
    └── KAFKA_USECASE_GUIDE.md                # Guide chi tiết per service/domain
```

---

## 3. Usecase Layout (Command Handling)

### 3.1. Interface

- **File**: `internal/application/usecases/{Domain}Usecase/base.go`
- **Rule**:
  - Method name: `Handle{Xxx}Command`
  - Signature:

```go
type I{Domain}Usecase interface {
    HandleXxxCommand(ctx context.Context, payload *RequestType) (*ResponseType, error)
}
```

### 3.2. Implementation

- **Folder**: `internal/application/usecases/{Domain}Usecase/`
- **Files**:
  - `N_handleXxx.go` (theo layout usecase chung trong `DESIGN_PATTERN_LAYOUT.md`).

Checklist:

- Validate payload (nil, required fields, business rules cơ bản).
- Gọi repository / external services qua **outbound ports**.
- Return `(result, error)`:
  - `result` là DTO/struct mô tả dữ liệu nghiệp vụ.
  - `error` là `AppError` (xem `4_error_handling.md`).
- **Không publish** Kafka trong usecase.

---

## 4. Inbound Kafka Consumer Layout

### 4.1. Inbound Port (Handler Interface)

- **File**: `internal/ports/inbound/consumer/{domain}_command_handler.go`
- Mục đích: cho phép bootstrap & consumer gọi mà không phụ thuộc implementation.

Ví dụ pattern:

```go
type I{Domain}CommandHandler interface {
    HandleXxxCommand(ctx context.Context, event *events.Event) error
}
```

### 4.2. Handler Implementation (Adapter)

- **File**: `internal/adapters/inbound/kafka/{domain}_command_handler.go`
- Pattern:

```go
func (h *{domain}CommandHandler) HandleXxxCommand(ctx context.Context, event *events.Event) error {
    payload, err := parseXxxPayload(event.Value)
    if err != nil {
        return h.publisher.PublishXxxFailedEvent(ctx, event, err)
    }

    result, err := h.usecase.HandleXxxCommand(ctx, payload)
    if err != nil {
        return h.publisher.PublishXxxFailedEvent(ctx, event, err)
    }

    return h.publisher.PublishXxxSuccessEvent(ctx, event, result)
}
```

### 4.3. Wrapper Routing

- **File**: `internal/adapters/inbound/kafka/wrapper.go`
- Thêm case mới:

```go
switch events.EventType(ev.Type) {
case events.EventTypeXxxCommand:
    return h.{domain}CommandHandler.HandleXxxCommand(ctx, ev)
// ...
}
```

Lưu ý:

- Nếu route thêm case mà bootstrap chưa wire handler (nil), dễ gây panic/lỗi logic.

### 4.4. Subscribe & Bootstrap

- **File**: `internal/bootstrap/event/handler.go`
  - Gom các handler vào struct (ví dụ `TaskCommandHandlers{...}`).
  - Gọi hàm `SubscribeTaskCommands(...)` hoặc method subscribe tương ứng.
- **File**: `internal/adapters/inbound/kafka/base.go`
  - Thực hiện subscribe Kafka topic (VD `topics.TopicTaskCommand`) với unified handler/wrapper.

---

## 5. Outbound Kafka Publisher Layout

### 5.1. Outbound Port Interface

- **File**: `internal/ports/outbound/publisher/{domain}_publisher.go`
- Method tách rõ success/failed:

```go
type I{Domain}Publisher interface {
    PublishXxxSuccessEvent(ctx context.Context, base *events.BaseEvent, result *ResponseType) error
    PublishXxxFailedEvent(ctx context.Context, base *events.BaseEvent, appErr error) error
}
```

### 5.2. Publisher Implementation

- **File**: `internal/adapters/outbound/kafka/{domain}_publisher.go`
- Nhiệm vụ:
  - Lấy `BaseEvent` từ context (hoặc từ event gốc).
  - Build `{ BaseResponseEvent, Payload }` theo schema chuẩn.
  - Gửi lên đúng topic `*.event.v1` với `event.Type` phù hợp.

Pseudo:

```go
func (p *Publisher) PublishXxxSuccessEvent(ctx context.Context, base *events.BaseEvent, result *ResponseType) error {
    ev := &events.Event{
        BaseResponseEvent: events.BaseResponseEvent{
            BaseEvent: *base,
            Status:    events.StatusSuccess,
        },
        Payload: result,
    }
    return p.producer.Publish(ctx, topics.TopicXxxEvent, ev)
}
```

---

## 6. Wiring in `cmd/server/main.go`

Layout chung:

```go
func main() {
    // 1. Init infra: Mongo, Redis, Kafka producer/consumer, logger, config

    // 2. Init usecases
    bookingUC := bookingUsecase.NewBookingUseCase(...ports...)

    // 3. Init Kafka publisher
    bookingPublisher := kafkaPublisher.NewBookingPublisher(producer, logger)

    // 4. Init Kafka command handlers
    bookingCommandHandler := kafkaConsumer.NewBookingCommandHandler(
        bookingUC,
        bookingPublisher,
        consumer,
        logger,
    )

    // 5. Bootstrap handlers & subscribe
    taskEventHandler := bootstrapEventHandler.NewTaskEventHandler(
        nil,
        bookingCommandHandler,
        // ...
        consumer,
        logger,
    )
    _ = taskEventHandler.SetupTaskEventHandlers(ctx)

    // 6. Start consumer loop
    _ = consumer.Start(ctx)
}
```

---

## 7. Checklist Khi Thêm 1 Kafka Usecase Mới

- [ ] Thêm method `HandleXxxCommand` vào `I{Domain}Usecase` + implement trong folder usecase.
- [ ] Thêm inbound port handler trong `ports/inbound/consumer/{domain}_command_handler.go` (nếu chưa có).
- [ ] Implement handler method trong `adapters/inbound/kafka/{domain}_command_handler.go`.
- [ ] Route event type trong `adapters/inbound/kafka/wrapper.go`.
- [ ] Thêm/enable handler trong `internal/bootstrap/event/handler.go`.
- [ ] Đảm bảo wiring trong `cmd/server/main.go` khởi tạo handler và bootstrap.
- [ ] Thêm publisher methods (success/failed) trong `ports/outbound/publisher/{domain}_publisher.go` + implementation.
- [ ] Cập nhật `docs/KAFKA_USECASE_GUIDE.md` của service với flow & event mới.

---

## 8. References

 - `1_technical_architechture.md` — Kiến trúc tổng thể hệ micro-agents.
 - `2_design_pattern.md` — Service design pattern & layout chi tiết.
 - `3_coding_convention.md` — Topic naming, event schema, coding rules.
 - `4_error_handling.md` — Error handling layout & mapping spec.
 - `5_kafka_usecase_layout.md` — Layout cho Kafka usecase (consumer + publisher).
 - `6_perpose_service(service-map).md` — Template & checklist cho service map.

