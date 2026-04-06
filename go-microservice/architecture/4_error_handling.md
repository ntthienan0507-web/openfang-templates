# Error Handling Layout — Base Guide

> Layout & convention chung cho toàn bộ services (ví dụ được minh hoạ bằng booking service trong `ERROR_HANDLING.md`).  
> Chi tiết error codes per service nên được document riêng trong `{service}/docs/internal_error_handling.md`.

---

## 1. Folder & File Layout

Trong mỗi service Go (`go-{service-name}`), error handling tối thiểu gồm:

```text
go-{service-name}/
└── internal/
    └── domain/
        └── errors/
            ├── base.go        # System-level & common errors
            ├── {domain}.go    # Errors cho từng domain chính (booking, pricing, user, ...)
            └── mapping.go     # (optional) Mapping error → HTTP/event if not in shared kit
```

- Không define error inline trong usecase/handler.
- Mỗi domain file (`booking.go`, `pricing.go`, `user.go`, ...) group error theo **category** + **range code**.

---

## 2. Error Code Convention (Per Service)

- Prefix theo service, ví dụ:
  - Booking: `BK`
  - Community: `CM`
  - Promotion: `PR`
- Format chung:

```text
{SVC}{Category}{XXX}
```

- Gợi ý:
  - `{Category}`: 2–3 digits cho nhóm lỗi (VD: parsing = `00`, validation = `02`, repository = `10`, system = `11`, ...).
  - `{XXX}`: 3 digits tăng dần trong 1 category.

Ví dụ (booking):

```text
BK0001XXX  # Data parsing errors
BK0002XXX  # Booking request validation
BK0003XXX  # User validation
BK0004XXX  # Service validation
BK0005XXX  # Task validation
BK0006XXX  # Task creation
BK0007XXX  # Payment processing
BK0008XXX  # Event handling
BK0009XXX  # Cache & storage
BK0010XXX  # Repository
BK0011XXX  # System
BK0013XXX  # Pricing request
BK0014XXX  # Pricing calculation
```

---

## 3. Error Constant Definition Pattern

- Mỗi error constant:
  - Có **code** (string).
  - Có **service message** (multi-language nếu cần).
  - Có **HTTP status** / default mapping.
  - Có **retryable flag** (true/false).
  - Hỗ trợ `.WithError(err)` để wrap raw error.

Ví dụ pattern Go (pseudo):

```go
type AppError struct {
    Code       string
    Message    string
    HttpStatus int
    Retryable  bool
    Err        error
}

func (e *AppError) Error() string { ... }

func (e *AppError) WithError(err error) *AppError {
    clone := *e
    clone.Err = err
    return &clone
}
```

Trong file `{service}/internal/domain/errors/{domain}.go`, define constants:

```go
var (
    ERROR_BOOKING_REQUEST_NIL = &AppError{
        Code:       "BK0002001",
        Message:    "Booking request cannot be nil",
        HttpStatus: http.StatusBadRequest,
        Retryable:  false,
    }
    // ...
)
```

---

## 4. Usage Pattern (Usecase / Domain / Adapter)

### 4.1. In Domain / Usecase

- Chỉ return `*AppError` (hoặc interface tương đương) từ `internal/domain/errors`.
- Không gán trực tiếp HTTP status tại domain; status nằm trong error constant.

Ví dụ:

```go
func validateBooking(request *BookingRequest) error {
    if request == nil {
        return bookingErrors.ERROR_BOOKING_REQUEST_NIL
    }
    // ...
    return nil
}
```

Với wrapping:

```go
func parseBookingData(data []byte) (*BookingRequest, error) {
    var req BookingRequest
    if err := json.Unmarshal(data, &req); err != nil {
        return nil, bookingErrors.ERROR_JSON_UNMARSHAL.WithError(err)
    }
    return &req, nil
}
```

### 4.2. In HTTP / gRPC Handlers

- Không tự quyết code lỗi; dùng helper (`writeAppError`, `respondError`) map `AppError` → HTTP.
- Nếu nhận `error` thường (không phải `AppError`), wrap sang 1 `ERROR_INTERNAL_ERROR` của service.

Pseudo:

```go
func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
    if err := h.usecase.Do(ctx, req); err != nil {
        writeAppError(w, err) // mapping theo 4_error_handling.md
        return
    }
    respondSuccess(w, resp)
}
```

### 4.3. In Kafka Consumers / Publishers

- Consumer:
  - Nếu usecase trả `AppError`, map sang event error payload theo cùng convention (code, message, retryable).
- Publisher:
  - Nếu publish failed, wrap error với 1 error constant liên quan (VD `ERROR_EVENT_PUBLISH_FAILED`).

---

## 5. Mapping Error → HTTP / Event

- Mapping chi tiết nên nằm trong:
  - HTTP adapter: `adapters/inbound/http/response.go`
  - Event adapter: `adapters/outbound/kafka/...` hoặc shared kit

Nguyên tắc:

1. **HTTP**
   - Dùng `HttpStatus` từ `AppError` làm status code.
   - Body:
     - `code` (string)
     - `message` (string, localized nếu cần)
     - `retryable` (bool)
     - `traceId` / `correlationId` (từ context)

2. **Event**
   - Event response payload phải có:
     - `code`
     - `message`
     - `retryable`
   - Theo schema chuẩn `{ BaseResponseEvent, Payload }` trong `3_coding_convention.md`.

---

## 6. Checklist Khi Tạo Service / Module Mới

- [ ] Tạo folder `internal/domain/errors/`.
- [ ] Tạo `base.go` + `{domain}.go` theo layout trên.
- [ ] Đặt prefix code đúng service (BK/CM/PR/...).
- [ ] Group lỗi theo category + range (0001XXX, 0002XXX, ...).
- [ ] Implement `.WithError(err)` để wrap raw error.
- [ ] Cập nhật adapter HTTP/Kafka để map `AppError` → HTTP response / event payload.
- [ ] Viết `docs/internal_error_handling.md` riêng cho service, liệt kê đầy đủ error codes quan trọng.

---

## 7. References

- `1_technical_architechture.md` — Kiến trúc tổng thể hệ micro-agents.
- `2_design_pattern.md` — Service design pattern & layout chi tiết.
- `3_coding_convention.md` — Topic naming, event schema, coding rules.
- `4_error_handling.md` — Error handling layout & mapping spec.
- `5_kafka_usecase_layout.md` — Layout cho Kafka usecase (consumer + publisher).
- `6_perpose_service(service-map).md` — Template & checklist cho service map.

