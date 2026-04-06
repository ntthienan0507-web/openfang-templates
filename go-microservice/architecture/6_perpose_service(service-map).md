# Service Map Layout — Template (bTaskee Micro-Agents)

> Template cấu trúc cho mọi tài liệu service map trong hệ micro-agents.  
> Mục tiêu: giúp dev nắm nhanh **toàn cảnh hệ thống, luồng chính, topic Kafka, cổng HTTP/gRPC, dependency** chỉ trong 1 file.

---

## 1. Header

```markdown
# {System / Domain} — Service Map Document

> **Source:** Nguồn xác thực (code scan, config, topics, infra, …).
> **Date:** YYYY-MM-DD
> **Scope:** Liệt kê các service + flow nằm trong map này.
```

Gợi ý:
- `Source`: nêu rõ lấy từ `config/{env}/config.yaml`, `cmd/*/main.go`, `internal/adapters/*`, `go-services-model-v2/globalConstant/topics/*.go`, …
- `Scope`: ví dụ “10 microservices booking stack”, “community services only”, …

---

## 2. System Overview

Mô tả ngắn gọn:

- Kiểu kiến trúc: microservices + event-driven (Kafka KRaft, HTTP/gRPC ngoại lệ nào đó).
- Nguyên tắc giao tiếp:
  - Có/không có HTTP call trực tiếp giữa services (nêu rõ ngoại lệ).
  - Kafka là bus chính, chủ yếu `.command.v1` / `.event.v1`.
- 1–2 câu tóm lược flow chính (ví dụ “Booking flow bắt đầu từ HTTP booking → orchestrator Saga → pricing → promotion → payment → websocket notify”).

Ví dụ skeleton:

```markdown
## System Overview

- {system} gồm {N} microservices, giao tiếp bất đồng bộ qua **Apache Kafka (KRaft)**.
- HTTP call trực tiếp giữa services: {không / chỉ ngoại lệ A→B}.
- Luồng chính: {one-liner tóm tắt từ entrypoint đến kết quả}.
```

---

## 3. Primary Business Flow (Sequence Diagram)

Mô tả **1 flow quan trọng nhất** bằng Mermaid `sequenceDiagram`.

```markdown
## {Main Flow Name} — Toàn bộ hành trình từ HTTP/gRPC request

```mermaid
sequenceDiagram
    participant Client
    participant SVC1 as {service-1}<br/>{protocol/port}
    participant KAFKA as Apache Kafka
    participant SVC2 as {service-2}<br/>{note}
    participant EXT as External System<br/>(nếu có)

    Client->>SVC1: {HTTP/gRPC} {endpoint}
    SVC1->>KAFKA: publish {topic}\n[{event.type}]
    SVC1-->>Client: {status} {note}

    KAFKA->>SVC2: consume {topic}\n[{event.type}]
    SVC2->>...: ...
    ... tiếp tục cho tới kết quả cuối ...
```
```

Nguyên tắc:
- Luôn show:
  - Client entrypoint (HTTP/gRPC/WebSocket).
  - Chủ đề Kafka chính trong flow.
  - Các gRPC/HTTP external quan trọng (payment gateway, wallet, v.v.).

---

## 4. Full System Map Diagram (Flowchart)

Dùng Mermaid `flowchart` để mô tả **tất cả service + infra** và kết nối của chúng.

```markdown
## Full System Map Diagram

```mermaid
flowchart LR
    %% Infrastructure
    KAFKA[("Apache Kafka\nKRaft mode")]
    MONGO[("MongoDB\nReplica Set")]
    REDIS[("Redis")]
    PG_DB[("PostgreSQL\nSaga State")]
    EXT["External Systems\n(Payment Gateway, 3rd-party APIs, ...)"]

    %% Service A
    subgraph svc-a ["go-{service-a}"]
        A_HTTP["HTTP Server\n:PORT"]
        A_GRPC["gRPC Server\n:PORT (nếu có)"]
        A_KAFKA_IN["Kafka Consumer\n{topics.in}"]
        A_KAFKA_OUT["Kafka Publisher\n{topics.out}"]
        A_DB["MongoDB\n{db_name}"]
    end

    %% Service B
    subgraph svc-b ["go-{service-b}"]
        ...
    end

    %% Wiring ví dụ
    A_HTTP --> KAFKA
    KAFKA --> A_KAFKA_IN
    A_KAFKA_OUT --> KAFKA
    A_DB --- MONGO
    ...
```
```

Nguyên tắc:
- Mỗi service trong 1 `subgraph` với:
  - HTTP / gRPC / WebSocket server (nếu có).
  - Kafka consumer/publisher chính.
  - Database (Mongo/Postgres/Redis).
- Infrastructure (Kafka, DB, Redis, external) đặt ngoài.

---

## 5. Per-Service Summary Table

Bảng tóm tắt tất cả service trong scope.

```markdown
## Service List & Responsibilities

| Service | Ports | Kafka (consume) | Kafka (publish) | DB / Cache | Main Responsibilities |
|--------|-------|-----------------|-----------------|------------|-----------------------|
| go-booking-service | HTTP :8087, gRPC :50051 | task.command.v1 | task.event.v1, ui_payment_action.event.v1 | Mongo `booking_db` | Receive booking, manage tasks, expose booking info for pricing |
| go-booking-orchestrator | - | task.event.v1, pricing.event.v1, promotion.event.v1, payment.event.v1 | pricing.command.v1, task.command.v1, promotion.command.v1, payment.command.v1 | Postgres (Saga+Outbox) | Orchestrate booking saga steps |
| ... | ... | ... | ... | ... | ... |
```

Tuỳ hệ thống có thể thêm cột:
- `gRPC (clients)` (calls to other services).
- `External deps` (3rd-party).

---

## 6. Kafka Topics & Events Matrix

### 6.1. Topics Overview

```markdown
## Kafka Topics Overview

| Topic | Type | Producer(s) | Consumer(s) | Description |
|-------|------|-------------|-------------|-------------|
| task.command.v1 | command | booking-orchestrator | go-booking-service | Commands to mutate task state |
| task.event.v1   | event   | go-booking-service | booking-orchestrator, websocket-service | Task state changes for saga + UI |
| pricing.command.v1 | command | booking-orchestrator | go-pricing-service | Request price calculation |
| ... | ... | ... | ... | ... |
```

### 6.2. Event Types per Topic

```markdown
### Events per Topic

#### task.command.v1
- `task.update.price.request`
- `task.post.request`
- ...

#### task.event.v1
- `task.price.updated`
- `task.posted`
- ...
```

Tất cả phải align với `3_coding_convention.md` (`*.command.v1` / `*.event.v1`).

---

## 7. Sync Calls (HTTP/gRPC) Map

```markdown
## Synchronous Calls Map (HTTP/gRPC)

| Caller Service | Protocol | Target | Endpoint / Method | Purpose |
|----------------|----------|--------|-------------------|---------|
| go-pricing-service | gRPC | go-booking-service | GetBookingInfo | Lấy dữ liệu booking để tính giá |
| go-pricing-service | gRPC | go-promotion-service | GetPromotion | Lấy thông tin promotion áp dụng |
| ... | ... | ... | ... | ... |
```

Ghi rõ:
- Những nơi **phá vỡ** nguyên tắc “chỉ dùng Kafka” (ví dụ gRPC nội bộ).
- Những nơi call ra **external** (payment gateway, SMS/email providers,…).

---

## 8. Deployment / Infra Notes (Optional)

```markdown
## Deployment & Infrastructure Notes

- Kafka cluster: {version, mode KRaft/zk, số broker}.
- Mongo clusters: {per environment}.
- Postgres: dùng cho {Saga State, Outbox, ...}.
- Redis: dùng cho {cache, rate limit, locking, ...}.
```

Mục này chỉ cần high-level; chi tiết infra nên nằm trong tài liệu DevOps riêng.

---

## 9. References

Cuối mỗi service map, trỏ tới các tài liệu liên quan:

```markdown
## References

 - `1_technical_architechture.md` — Kiến trúc tổng thể hệ micro-agents.
 - `2_design_pattern.md` — Service design pattern & layout chi tiết.
 - `3_coding_convention.md` — Topic naming, event schema, coding rules.
 - `5_kafka_usecase_layout.md` — Layout cho Kafka usecase (consumer + publisher).
- `{service}/docs/` — README, EVENTS, RUNBOOK từng service.
```

---

## 10. Checklist Khi Tạo/Cập Nhật Service Map

- [ ] Cập nhật **System Overview** (mô tả chính xác entrypoints + nguyên tắc giao tiếp).
- [ ] Bổ sung/điều chỉnh **Primary Business Flow** (sequence diagram) cho luồng chính.
- [ ] Update **Full System Map Diagram** nếu thêm/bớt service hoặc infra.
- [ ] Đồng bộ **Service List & Responsibilities** với thực tế code/config.
- [ ] Cập nhật **Kafka Topics & Events Matrix** khi thêm topic/event mới.
- [ ] Cập nhật bản đồ **Sync Calls (HTTP/gRPC)** khi thêm bớt integration.
- [ ] Kiểm tra lại **References** trỏ đúng file kiến trúc, pattern, convention mới nhất.

