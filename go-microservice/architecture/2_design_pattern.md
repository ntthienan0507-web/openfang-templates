# bTaskee Micro-Agents — Go Service Layout Template

> Skeleton layout ap dung cho tat ca project Go-based trong bTaskee micro-agents.
> Chi tiet pattern & best practices xem them `3_coding_convention.md`.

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
│   │   │   │   └── {name}.go       # 1 file / 1 domain (vd: coin.go, mission.go)
│   │   │   ├── grpc/               # gRPC server interfaces (optional)
│   │   │   │   └── {name}.go       # 1 file / 1 gRPC service
│   │   │   └── consumer/           # Kafka consumer handler interfaces
│   │   │       ├── base.go         # TaskConsumer interface + TaskCommandHandlers struct
│   │   │       └── {domain}.go     # 1 file / 1 domain (vd: booking.go, accept.go, payment.go)
│   │   └── outbound/
│   │       ├── repository/         # DB repository interfaces
│   │       │   └── {entity}.go     # 1 file / 1 entity (vd: user_coin.go, campaign.go)
│   │       ├── publisher/          # Kafka publisher interfaces
│   │       │   └── {domain}.go     # 1 file / 1 domain (vd: booking.go, gamification.go)
│   │       ├── services/           # External service interfaces (HTTP/gRPC)
│   │       │   └── {service}.go    # 1 file / 1 external service (vd: financial.go, user.go)
│   │       ├── cache/              # Cache interfaces (optional)
│   │       │   └── base.go         # ICacheService interface
│   │       └── lock/               # Distributed lock interfaces (optional)
│   │
│   ├── adapters/                   # Implementations of ports
│   │   ├── inbound/
│   │   │   ├── http/
│   │   │   │   ├── router.go       # Router + route groups + middleware chain
│   │   │   │   ├── middleware.go    # Error handling, correlation, logging
│   │   │   │   ├── request.go      # Parse/validate helpers
│   │   │   │   ├── response.go     # respondSuccess, respondError, writeAppError
│   │   │   │   └── {name}_handler.go  # 1 file / 1 domain (vd: coin_handler.go)
│   │   │   ├── grpc/               # gRPC server implementation (optional)
│   │   │   │   └── {name}_server.go   # 1 file / 1 gRPC service (vd: booking_svc_server.go)
│   │   │   └── kafka/              # Kafka consumers
│   │   │       │   # --- Style 1: CQRS Command (booking-service) ---
│   │   │       ├── base.go         # KafkaConsumer struct, Subscribe{Topic}() methods
│   │   │       ├── wrapper.go      # unified{Topic}HandlerWrapper — route event type -> handler
│   │   │       └── {domain}_command_handler.go  # 1 file / 1 domain (vd: booking_command_handler.go)
│   │   │       │   # --- Style 2: Event Consumer (gamification, community) ---
│   │   │       ├── consumer.go     # {Domain}Consumer struct, StartAll(), subscribeTopic(), route*()
│   │   │       ├── events.go       # Event type constants + payload structs
│   │   │       └── {domain}_consumer.go  # {Domain}EventHandler — Handle{Event}() methods
│   │   └── outbound/
│   │       ├── mongodb/            # MongoDB repository implementations
│   │       │   ├── collections.go  # collection{Entity}(isoCode) functions (multi-tenant)
│   │       │   └── {entity}.go     # 1 file / 1 entity (vd: user_coin.go, mission.go)
│   │       ├── kafka/              # Kafka publishers
│   │       │   └── {domain}_publisher.go  # 1 file / 1 domain (vd: booking_publisher.go)
│   │       ├── grpc/               # gRPC clients (optional)
│   │       │   └── {service}_client.go    # 1 file / 1 external service (vd: financial_service.go)
│   │       ├── httpclient/         # HTTP client wrappers (optional)
│   │       ├── cache/              # Redis client implementation (optional)
│   │       │   └── cache.go        # RedisCacheAdapter — prefix-based namespacing
│   │       └── firebase/           # Firebase, FCM, etc. (optional)
│   │           └── client.go       # firebaseClient struct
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

- **Service folder**: `go-{service-name}` (vi du: `go-community-user-service`).
- **Usecase folder**: `{Verb}{Noun}Usecase` (vi du: `CreatePostUsecase`, `ManageUserUsecase`).
- **Usecase step files**: `<stepNumber>_camelCase.go` (vi du `1_validate.go`, `2_execute.go`).
- **Ports package**:
  - `ports/inbound/http`, `ports/outbound/repository`, ...
- **Adapters package**:
  - `adapters/inbound/http`, `adapters/outbound/mongodb`, ...

Chi tiet chuan naming cho variable/struct/interface/event/usecase xem them `3_coding_convention.md`.

---

## 3. Adapters Chi Tiet

> Adapters la lop **chuyen doi giua the gioi ben ngoai va logic nghiep vu ben trong**.
> Moi adapter implement dung 1 port interface tuong ung, dam bao loose coupling.

### 3.1 Inbound Adapters — Nhan traffic vao

#### 3.1.1 HTTP Handler (`adapters/inbound/http/`)

**Nhiem vu**: Nhan HTTP request, parse input, goi usecase, tra response chuan.

**Cau truc file**:

| File | Chuc nang |
|------|-----------|
| `router.go` | Setup Gorilla Mux, group routes, gan middleware chain |
| `middleware.go` | JWT, error handling, correlation ID, trace ID, logging |
| `request.go` | ParseJSON, ParseQuery, ParsePathParam helpers |
| `response.go` | respondSuccess, respondError, writeAppError |
| `{name}_handler.go` | Handler struct + methods cho tung domain |

**Pattern**:

```go
// Struct inject usecase qua interface (port)
type coinHandler struct {
    earnCoinUsecase  earnCoinUsecase.IEarnCoinUsecase
    spendCoinUsecase spendCoinUsecase.ISpendCoinUsecase
    logger           *zap.Logger
}

// Compile-time check: dam bao implement dung port interface
var _ portHttp.ICoinHandler = (*coinHandler)(nil)

func NewCoinHandler(earnUC, spendUC, logger) *coinHandler {
    return &coinHandler{earnCoinUsecase: earnUC, spendCoinUsecase: spendUC, logger: logger}
}

// Handler method: parse -> usecase -> respond
func (h *coinHandler) ProcessEvent(w http.ResponseWriter, r *http.Request) {
    var req earnCoinUsecase.ProcessEventRequest
    if err := ParseJSON(r, &req); err != nil {
        writeAppError(w, domainErrors.ErrInvalidRequestBody)
        return
    }

    result, err := h.earnCoinUsecase.ProcessEvent(r.Context(), req)
    if err != nil {
        writeAppError(w, err)
        return
    }
    respondSuccess(w, result)
}
```

**Router setup**: Middleware chain theo thu tu: JWT -> ErrorHandling -> Correlation -> Trace -> Logging

```go
r := mux.NewRouter()
r.Use(globalMiddleware.HTTPJWTMiddleware)
r.Use(ErrorHandlingMiddleware(logger))
r.Use(CorrelationMiddleware)
r.Use(TraceMiddleware)
r.Use(LoggingMiddleware(logger))

// Public routes
api := r.PathPrefix("/api/v3/gamification-vn").Subrouter()
api.HandleFunc("/process-event", coinHandler.ProcessEvent).Methods("POST")

// Internal admin routes (bao ve bang X-Internal-API-Key)
admin := r.PathPrefix("/internal/v1/gamification").Subrouter()
admin.Use(InternalAPIKeyMiddleware(internalAPIKey))

// Health checks (khong can auth)
r.HandleFunc("/health", handler).Methods("GET")
```

**Response chuan**:

```go
// Success
type successResponse struct {
    Success bool        `json:"success"`
    Data    interface{} `json:"data"`
}

// Error — dung AppErr tu errkit, map sang HTTP status
type errorResponse struct {
    Success bool   `json:"success"`
    Code    string `json:"code"`
    Message string `json:"message"`
}
```

---

#### 3.1.2 gRPC Server (`adapters/inbound/grpc/`)

**Nhiem vu**: Expose service data cho cac service khac goi qua gRPC (inter-service communication).

**Pattern**:

```go
type BookingSvcGRPCServer struct {
    taskPricingUsecase taskPricingUsecase.ITaskPricingUsecase
    logger             *zap.Logger
}

var _ grpcPort.IBookingSvcGRPCServer = (*BookingSvcGRPCServer)(nil)

// Register vao gRPC server
func (s *BookingSvcGRPCServer) RegisterWithServer(srv *grpc.Server) {
    pb.RegisterBookingSvcServer(srv, s)
}

// RPC method: validate -> usecase -> response (co full tracing)
func (s *BookingSvcGRPCServer) GetTaskForPricing(ctx context.Context, req *grpcBookingSvc.GetTaskForPricingRequest) (*grpcBookingSvc.GetTaskForPricingResponse, error) {
    ctx, span := tracing.StartSpan(ctx, "grpc.booking_svc.get_task_for_pricing")
    defer span.End()

    tracing.AddSpanAttributes(ctx,
        attribute.String("rpc.system", "grpc"),
        attribute.String("rpc.service", "BookingSvc"),
        attribute.String("rpc.method", "GetTaskForPricing"),
        attribute.String("task.id", req.GetTaskId()),
    )

    if req.GetTaskId() == "" {
        tracing.SetSpanStatus(ctx, otelCodes.Error, "task ID is required")
        return nil, domainErrors.ErrTaskIdRequired.ToGrpcError()
    }

    task, err := s.taskPricingUsecase.GetTaskDataForPricing(ctx, req.GetTaskId())
    if err != nil {
        tracing.RecordError(ctx, err)
        var ae *errkit.AppErr
        if errors.As(err, &ae) {
            return nil, ae.ToGrpcError()
        }
        return nil, status.Error(codes.Internal, err.Error())
    }

    tracing.SetSpanStatus(ctx, otelCodes.Ok, "")
    return &grpcBookingSvc.GetTaskForPricingResponse{Task: task}, nil
}
```

**Quy tac**:
- Moi RPC method phai co OpenTelemetry span
- Error mapping: `AppErr.ToGrpcError()` chuyen business error sang gRPC status code
- Validate input truoc khi goi usecase

---

#### 3.1.3 Kafka Consumer (`adapters/inbound/kafka/`)

**Nhiem vu**: Lang nghe event tu Kafka, parse message, route toi handler tuong ung, delegate cho usecase.

**Cau truc file**:

| File | Chuc nang |
|------|-----------|
| `consumer.go` | Consumer struct, subscribe topics, route by event type |
| `{domain}_consumer.go` | Event handler cu the cho tung domain |

**Pattern — Multi-Topic Router**:

```go
const (
    TopicTaskEvent                 = "task.event.v1"
    TopicCommunityPostEvent        = "community-post.event.v1"
    TopicCommunityInteractionEvent = "community-interaction.event.v1"
)

type GamificationConsumer struct {
    handler *GamificationEventHandler
    brokers []string
    groupId string
    logger  *zap.Logger
}

// Moi topic chay trong goroutine rieng
func (c *GamificationConsumer) StartAll(ctx context.Context) {
    topics := []struct {
        topic        string
        routeHandler func(ctx context.Context, raw []byte, eventType string) error
    }{
        {TopicTaskEvent, c.routeTaskEvent},
        {TopicCommunityPostEvent, c.routeCommunityPostEvent},
    }

    for _, t := range topics {
        go c.subscribeTopic(t.topic, t.routeHandler)
    }
}

// Route theo event type trong topic
func (c *GamificationConsumer) routeTaskEvent(ctx context.Context, raw []byte, eventType string) error {
    switch eventType {
    case EventTypeTaskDone:
        return c.handler.HandleTaskDone(ctx, raw)
    default:
        c.logger.Debug("Ignoring unhandled event type", zap.String("eventType", eventType))
        return nil
    }
}
```

**Pattern — Event Handler (parse -> validate -> build DTO -> usecase)**:

```go
type GamificationEventHandler struct {
    coinUC earnCoinUsecase.IEarnCoinUsecase
    logger *zap.Logger
}

// Parse payload tu event envelope
func (h *GamificationEventHandler) parsePayloadFromRaw(raw []byte, target interface{}) error {
    var envelope eventEnvelope
    if err := json.Unmarshal(raw, &envelope); err != nil {
        return domainErrors.ErrInternalServer.WithError(err)
    }
    payloadBytes, _ := json.Marshal(envelope.Payload)
    return json.Unmarshal(payloadBytes, target)
}

// Handler cu the: parse -> validate -> map sang usecase DTO -> goi usecase
func (h *GamificationEventHandler) HandleTaskDone(ctx context.Context, raw []byte) error {
    var event TaskDoneEvent
    if err := h.parsePayloadFromRaw(raw, &event); err != nil {
        return err
    }
    if event.UserId == "" {
        return fmt.Errorf("task.done event missing userId")
    }

    return h.handleGenericEvent(ctx, raw, earnCoinUsecase.ProcessEventRequest{
        UserId:      event.UserId,
        EventType:   "task_done",
        ReferenceId: event.TaskId,
        ServiceType: event.ServiceType,
    }, EventTypeTaskDone)
}
```

**Pattern — Command Handler (CQRS style trong booking-service)**:

```go
func (h *bookingCommandHandler) HandleTaskBookingValidateCommand(ctx context.Context, kafkaEvent *kafka.KafkaEvent) error {
    // Parse event
    var eventPayload *modelTask.Task
    err := lib.ParseData(kafkaEvent.Value, &eventPayload)
    if err != nil {
        return h.publisher.PublishTaskBookingValidateFailedEvent(ctx, kafkaEvent.Key, err)
    }

    // Goi usecase
    task, err := h.uc.HandleTaskBookingValidateCommand(ctx, eventPayload)
    if err != nil {
        return h.publisher.PublishTaskBookingValidateFailedEvent(ctx, kafkaEvent.Key, err)
    }

    // Publish result event
    return h.publisher.PublishTaskBookingValidatedEvent(ctx, kafkaEvent.Key, task)
}
```

**Bootstrap wiring (event/handler.go)**:

```go
func SetupEventHandlers(coinUC earnCoinUsecase.IEarnCoinUsecase, brokers []string, consumerGroup string, logger *zap.Logger) {
    if len(brokers) == 0 || brokers[0] == "infrastructure-address:9092" {
        logger.Info("Kafka consumer skipped (no real broker configured)")
        return
    }

    eventHandler := kafkaConsumer.NewGamificationEventHandler(coinUC, logger)
    consumer := kafkaConsumer.NewGamificationConsumer(eventHandler, brokers, consumerGroup, logger)
    consumer.StartAll(context.Background())
}
```

---

### 3.2 Outbound Adapters — Goi ra ben ngoai

#### 3.2.1 MongoDB Repository (`adapters/outbound/mongodb/`)

**Nhiem vu**: Implement repository port interface, truy van MongoDB.

**Cau truc file**:

| File | Chuc nang |
|------|-----------|
| `collections.go` | Function-based collection naming theo ISO code (multi-tenant) |
| `{entity}.go` | Repository struct + CRUD methods cho tung entity |

**Pattern — Collection naming (multi-tenant)**:

```go
// collections.go — ten collection theo ISO code
func collectionCampaign(isoCode string) string   { return strings.ToLower(isoCode) + "_gamification_campaign" }
func collectionUserCoin(isoCode string) string    { return strings.ToLower(isoCode) + "_gamification_user_coin" }
func collectionTransaction(isoCode string) string { return strings.ToLower(isoCode) + "_gamification_transaction" }
```

**Pattern — Repository struct**:

```go
type MongoDBUserCoinRepository struct {
    client  *database.MongoDBClient
    isoCode string
    logger  *zap.Logger
}

// Factory function tra ve interface (dependency injection)
func NewMongoDBUserCoinRepository(client *database.MongoDBClient, isoCode string, logger *zap.Logger) repositoryPort.IUserCoinRepository {
    return &MongoDBUserCoinRepository{client: client, isoCode: isoCode, logger: logger}
}

func (r *MongoDBUserCoinRepository) getCollectionName() string {
    return collectionUserCoin(r.isoCode)
}

// CRUD operations — wrap error bang domainErrors
func (r *MongoDBUserCoinRepository) Create(ctx context.Context, userCoin *entities.UserCoin) error {
    err := r.client.InsertOne(r.getCollectionName(), userCoin)
    if err != nil {
        r.logger.Error("Failed to create user coin", zap.Error(err))
        return domainErrors.ErrInternalServer.WithError(err)
    }
    return nil
}

func (r *MongoDBUserCoinRepository) GetByUserAndPhase(ctx context.Context, userId, campaignId, phaseId string) (*entities.UserCoin, error) {
    query := bson.M{"userId": userId, "campaignId": campaignId, "phaseId": phaseId}
    var result entities.UserCoin
    err := r.client.GetOneByQuery(r.getCollectionName(), query, bson.M{}, &result)
    if err != nil {
        return nil, domainErrors.ErrInternalServer.WithError(err)
    }
    return &result, nil
}

// Aggregation pipeline cho complex queries
func (r *MongoDBUserCoinRepository) GetLeaderboard(ctx context.Context, campaignId, phaseId string, limit int) ([]*entities.UserCoin, error) {
    pipeline := []bson.M{
        {"$match": bson.M{"campaignId": campaignId, "phaseId": phaseId}},
        {"$sort": bson.M{"totalEarned": -1, "updatedAt": 1}},
        {"$limit": limit},
    }
    var results []*entities.UserCoin
    if err := r.client.Aggregate(r.getCollectionName(), pipeline, &results); err != nil {
        return nil, domainErrors.ErrInternalServer.WithError(err)
    }
    return results, nil
}
```

**Quy tac**:
- Factory function luon tra ve **interface type**, khong tra ve concrete struct
- Error luon wrap bang `domainErrors.ErrXxx.WithError(err)` — khong return raw error
- Collection name lay tu function, khong hardcode

---

#### 3.2.2 Kafka Publisher (`adapters/outbound/kafka/`)

**Nhiem vu**: Publish event ra Kafka voi event context va tracing.

**Pattern**:

```go
type KafkaGamificationPublisher struct {
    publisher *kafkaLib.Publisher
    topic     string
    logger    *zap.Logger
}

func NewKafkaGamificationPublisher(publisher *kafkaLib.Publisher, topic string, logger *zap.Logger) publisherPort.IGamificationEventPublisher {
    return &KafkaGamificationPublisher{publisher: publisher, topic: topic, logger: logger}
}

// Generic publish: build event context (tracing) -> wrap payload -> publish
func (p *KafkaGamificationPublisher) publishEvent(ctx context.Context, eventType events.EventType, key string, payload interface{}) error {
    if p.publisher == nil {
        p.logger.Warn("Kafka publisher not initialized, skipping publish")
        return nil  // Graceful degradation
    }

    // Build event context cho tracing
    eventContext, _ := bTracing.GetEventContext(ctx)
    eventContext = eventContext.Next().
        WithEventType(string(eventType)).
        WithSource(constant.EVENT_SOURCE).
        WithVersion(string(events.EventVersionV1)).
        WithEventStatus(string(events.StatusSuccess))
    ctx = bTracing.AddEventContext(ctx, eventContext)

    event := &events.Event{
        BaseResponseEvent: eventContext.BuildResponseEvent(),
        Payload:           payload,
    }

    if err := p.publisher.Publish(ctx, p.topic, key, event); err != nil {
        return domainErrors.ErrInternalServer.WithError(err)
    }
    return nil
}

// Domain-specific methods delegate cho publishEvent
func (p *KafkaGamificationPublisher) PublishCoinEarned(ctx context.Context, userId string, amount int, eventType string) error {
    payload := map[string]interface{}{"userId": userId, "amount": amount, "eventType": eventType}
    return p.publishEvent(ctx, "gamification.coin.earned", userId, payload)
}
```

**Quy tac**:
- Nil-safe: neu publisher chua init thi skip, khong panic
- Event luon co tracing context (event context chain)
- Key = userId hoac entity ID de dam bao partition ordering

---

#### 3.2.3 gRPC Client (`adapters/outbound/grpc/`)

**Nhiem vu**: Goi service khac qua gRPC (inter-service communication phia outbound).

**Pattern — Simple client (stub, chua co proto)**:

```go
type UserServiceClient struct {
    address string
    conn    *grpc.ClientConn
    logger  *zap.Logger
}

func NewUserServiceClient(address string, logger *zap.Logger) services.IUserServiceClient {
    conn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        logger.Warn("Failed to connect to UserService gRPC", zap.String("address", address))
    }
    return &UserServiceClient{address: address, conn: conn, logger: logger}
}

func (c *UserServiceClient) GetUserInfo(ctx context.Context, userId string) (*services.UserInfo, error) {
    if c.conn == nil {
        return &services.UserInfo{UserId: userId, Name: "Unknown User"}, nil  // Graceful degradation
    }
    // resp, err := pb.NewCommunityUserServiceClient(c.conn).GetUserInfo(ctx, &pb.GetUserInfoRequest{UserId: userId})
    return &services.UserInfo{UserId: userId, Name: "Unknown User"}, nil
}
```

**Pattern — Full client (co proto + tracing)**:

```go
var _ services.FinancialService = (*GRPCFinancialService)(nil)

type GRPCFinancialService struct {
    client grpcWalletProto.WalletVNClient
    conn   *grpc.ClientConn
    logger *zap.Logger
}

func NewGRPCFinancialService(endpoint string, logger *zap.Logger) (services.FinancialService, error) {
    client, conn, err := grpcWalletConnect.ConnectGRPCWalletVN(endpoint)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to wallet service: %w", err)
    }
    return &GRPCFinancialService{client: client, conn: conn, logger: logger}, nil
}

func (s *GRPCFinancialService) GetFinancialAccount(ctx context.Context, userId string) (*services.FinancialAccount, error) {
    ctx, span := tracing.StartSpan(ctx, "grpc.wallet.get_financial_account")
    defer span.End()

    tracing.AddSpanAttributes(ctx,
        attribute.String("service.name", "wallet-service"),
        attribute.String("rpc.method", "GetFinancialAccount"),
        attribute.String("user.id", userId),
    )

    resp, err := s.client.GetFinancialAccount(ctx, &grpcWalletProto.GetFinancialAccountRequest{UserId: userId})
    if err != nil {
        ae := errkit.NewFromGrpcError(err)
        tracing.RecordError(ctx, err)
        return nil, ae
    }

    tracing.SetSpanStatus(ctx, codes.Ok, "")
    return &services.FinancialAccount{
        UserID:       resp.UserId,
        MainAccount:  resp.FMainAccount,
        Promotion:    resp.Promotion,
        TotalBalance: resp.FMainAccount + resp.Promotion,
    }, nil
}

func (s *GRPCFinancialService) Close() error {
    if s.conn != nil { return s.conn.Close() }
    return nil
}
```

**Quy tac**:
- Luon co OpenTelemetry span cho external call
- Error mapping: `errkit.NewFromGrpcError(err)` chuyen gRPC error ve AppErr
- Graceful degradation khi connection chua san sang
- Phai co `Close()` method de clean up connection

---

#### 3.2.4 Redis Cache (`adapters/outbound/cache/`)

**Nhiem vu**: Implement cache port interface, su dung Redis voi prefix-based namespacing.

**Pattern**:

```go
type RedisCacheAdapter struct {
    client *redisCache.RedisCache
    prefix string
    logger *zap.Logger
}

func NewRedisCacheAdapter(client *redisCache.RedisCache, prefix string, logger *zap.Logger) cachePort.ICacheService {
    return &RedisCacheAdapter{client: client, prefix: prefix, logger: logger}
}

// Namespace key: "{prefix}:{key}"
func (r *RedisCacheAdapter) buildKey(key string) string {
    return fmt.Sprintf("%s:%s", r.prefix, key)
}

func (r *RedisCacheAdapter) Get(ctx context.Context, key string) (string, error) {
    if r.client == nil {
        return "", domainErrors.ErrInternalServer.WithError(fmt.Errorf("redis not connected"))
    }
    return r.client.GetValueByKey(ctx, r.buildKey(key)).Result()
}

func (r *RedisCacheAdapter) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
    if r.client == nil { return nil }  // Graceful degradation
    data, _ := json.Marshal(value)
    return r.client.SetValueByKey(ctx, r.buildKey(key), string(data), ttl)
}

func (r *RedisCacheAdapter) Delete(ctx context.Context, key string) error {
    if r.client == nil { return nil }
    return r.client.DelValueByKey(ctx, r.buildKey(key)).Err()
}

func (r *RedisCacheAdapter) Exists(ctx context.Context, key string) (bool, error) {
    if r.client == nil { return false, nil }
    val, err := r.client.GetValueByKey(ctx, r.buildKey(key)).Result()
    if err != nil { return false, nil }
    return val != "", nil
}
```

**Quy tac**:
- Prefix namespacing: moi service co prefix rieng (vd `"gamification"`, `"community-post"`)
- Nil-safe: Set/Delete tra nil khi client chua init (khong fail)
- Get tra error khi client nil (caller can biet cache miss vs cache unavailable)
- Value luon marshal sang JSON string truoc khi luu

---

#### 3.2.5 Firebase Client (`adapters/outbound/firebase/`)

**Nhiem vu**: Tuong tac voi Firebase (Firestore, FCM push notification).

**Pattern**:

```go
type firebaseClient struct {
    projectID string
    logger    *zap.Logger
}

func NewFirebaseClient(projectID string, logger *zap.Logger) services.IFirebaseService {
    return &firebaseClient{projectID: projectID, logger: logger}
}

func (c *firebaseClient) GetSensitiveKeywords(ctx context.Context) ([]string, error) {
    if c.projectID == "" {
        c.logger.Warn("Firebase project ID not configured, returning empty keywords")
        return []string{}, nil
    }
    // client, _ := firestore.NewClient(ctx, c.projectID)
    // doc, _ := client.Collection("settings").Doc("sensitive_keywords").Get(ctx)
    return []string{}, nil
}
```

---

## 4. Port Interfaces Chi Tiet

> Ports la **interface contracts** — dinh nghia adapter can implement cai gi.
> Nam trong `internal/ports/inbound/` va `internal/ports/outbound/`.

### 4.1 Inbound Ports

```go
// ports/inbound/http/coin.go
type ICoinHandler interface {
    ProcessEvent(w http.ResponseWriter, r *http.Request)
    GetBalance(w http.ResponseWriter, r *http.Request)
    GetTransactions(w http.ResponseWriter, r *http.Request)
    SpendCoins(w http.ResponseWriter, r *http.Request)
}

// ports/inbound/http/mission.go
type IMissionHandler interface {
    GetMissions(w http.ResponseWriter, r *http.Request)
    GetMissionProgress(w http.ResponseWriter, r *http.Request)
}
```

### 4.2 Outbound Ports

```go
// ports/outbound/repository/user_coin.go
type IUserCoinRepository interface {
    Create(ctx context.Context, userCoin *entities.UserCoin) error
    GetByUserAndPhase(ctx context.Context, userId, campaignId, phaseId string) (*entities.UserCoin, error)
    UpdateByID(ctx context.Context, id string, update bson.M) error
    GetLeaderboard(ctx context.Context, campaignId, phaseId string, limit int) ([]*entities.UserCoin, error)
}

// ports/outbound/publisher/gamification.go
type IGamificationEventPublisher interface {
    PublishCoinEarned(ctx context.Context, userId string, amount int, eventType string) error
    PublishCoinSpent(ctx context.Context, userId string, amount int, activityType string) error
    PublishMilestoneReached(ctx context.Context, userId, milestoneId string, coinsRequired int, rewardName string) error
    PublishPrizeWon(ctx context.Context, userId, prizeId, prizeName string) error
}

// ports/outbound/cache/base.go
type ICacheService interface {
    Get(ctx context.Context, key string) (string, error)
    Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
    Delete(ctx context.Context, key string) error
    Exists(ctx context.Context, key string) (bool, error)
}

// ports/outbound/services/financial.go
type FinancialService interface {
    GetFinancialAccount(ctx context.Context, userId string) (*FinancialAccount, error)
    Close() error
}
```

---

## 5. Dependency Injection & Wiring (`cmd/server/main.go`)

Tat ca adapter duoc wire trong `main.go` theo thu tu:

```text
1. Infrastructure (MongoDB, Redis, Kafka clients)
       |
2. Outbound Adapters (Repositories, Publishers, Cache, gRPC clients)
       |
3. Usecases (inject outbound adapters qua port interfaces)
       |
4. Inbound Adapters (HTTP handlers, gRPC servers, inject usecases)
       |
5. Router & Servers (HTTP + gRPC, graceful shutdown)
       |
6. Kafka Consumers (bootstrap/event setup, inject usecases)
```

**Vi du rut gon**:

```go
func main() {
    cfg, _ := config.LoadConfig()
    logger, _ := initLogger()

    // 1. Infrastructure
    dbClient, _ := database.NewMongoDBClient(&cfg.Database.MongoDB, logger)
    dbClient.Connect(ctx)
    defer dbClient.Disconnect(ctx)
    redisClient := redisCache.NewRedisCache(redisConfigMap)

    // 2. Outbound adapters (tra ve interface type)
    isoCode := local.GetISOCode()
    var campaignRepo repository.ICampaignRepository = mongodb.NewMongoDBCampaignRepository(dbClient, isoCode, logger)
    var userCoinRepo repository.IUserCoinRepository = mongodb.NewMongoDBUserCoinRepository(dbClient, isoCode, logger)
    gamificationPublisher := kafkaAdapter.NewKafkaGamificationPublisher(nil, "gamification.event.v1", logger)

    // 3. Usecases (inject outbound ports)
    earnCoinUC := earnCoinUsecase.NewEarnCoinUsecase(campaignRepo, missionRepo, userCoinRepo, transactionRepo, ..., gamificationPublisher, logger)

    // 4. Inbound adapters (inject usecases)
    coinHTTPHandler := httpAdapter.NewCoinHandler(earnCoinUC, spendCoinUC, logger)
    router := httpAdapter.SetupRouter(coinHTTPHandler, missionHTTPHandler, ..., logger, cfg.Server.InternalAPIKey)

    // 5. Start servers
    httpServer := &http.Server{Addr: ":" + cfg.Server.Port, Handler: router}
    go httpServer.ListenAndServe()

    grpcServer := grpc.NewServer()
    go grpcServer.Serve(lis)

    // 6. Kafka consumers
    event.SetupEventHandlers(earnCoinUC, cfg.EventBus.Brokers, cfg.EventBus.ConsumerGroup, logger)

    // Graceful shutdown
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    httpServer.Shutdown(shutdownCtx)
    grpcServer.GracefulStop()
}
```

---

## 6. Luong Data Tong Quat

```text
                     +-----------+
                     |  Client   |
                     +-----+-----+
                           |
              HTTP / gRPC / Kafka Event
                           |
                 +---------v----------+
                 | Inbound Adapter    |  <-- parse, validate format
                 | (http/grpc/kafka)  |
                 +---------+----------+
                           |
                   Port Interface (inbound)
                           |
                 +---------v----------+
                 | Usecase            |  <-- orchestrate business logic
                 | (application)     |
                 +---------+----------+
                           |
                   Port Interface (outbound)
                           |
          +--------+-------+-------+--------+
          |        |               |        |
     +----v---+ +--v----+   +-----v--+ +---v----+
     |MongoDB | |Kafka  |   |Redis   | |gRPC    |
     |Repo    | |Pub    |   |Cache   | |Client  |
     +--------+ +-------+   +--------+ +--------+
```

---

## 7. Bang Tong Hop Adapter Theo Service

| Service | Inbound | Outbound |
|---------|---------|----------|
| `go-gamification-service` | HTTP + Kafka | MongoDB + Kafka + Redis |
| `go-booking-service` | HTTP + gRPC + Kafka | MongoDB + Kafka + gRPC + Elasticsearch |
| `go-community-user-service` | HTTP + gRPC | MongoDB + Kafka + Redis |
| `go-community-post-service` | HTTP + Kafka | MongoDB + Kafka + Redis + gRPC |
| `go-community-notification-service` | HTTP + Kafka | Firebase + gRPC + MongoDB + Slack |

---

## 8. How to Use This Layout

1. **Tao service moi**
   - Copy skeleton tu service gan nhat (vi du `go-community-user-service`).
   - Dam bao giu dung cau truc thu muc nhu tren.
2. **Them usecase moi**
   - Tao folder `internal/application/usecases/{Verb}{Noun}Usecase/`.
   - Tao `base.go`, `dto.go`, va cac file step `1_*.go`, `2_*.go`, ...
3. **Them adapter moi**
   - Them interface vao `ports/outbound/...`.
   - Implement trong `adapters/outbound/...`.
   - Wire trong `cmd/server/main.go`.
4. **Them inbound endpoint moi**
   - Them interface vao `ports/inbound/...`.
   - Implement handler trong `adapters/inbound/...`.
   - Dang ky route trong `router.go` hoac `RegisterWithServer`.
5. **Dam bao compile-time check**
   - Moi adapter file phai co: `var _ PortInterface = (*ConcreteStruct)(nil)`

---

## 9. References

- `1_technical_architechture.md` — Kien truc tong the he micro-agents.
- `2_design_pattern.md` — Service design pattern & layout chi tiet (file nay).
- `3_coding_convention.md` — Topic naming, event schema, coding rules.
- `4_error_handling.md` — Error handling layout & mapping spec.
- `5_kafka_usecase_layout.md` — Layout cho Kafka usecase (consumer + publisher).
- `6_perpose_service(service-map).md` — Template & checklist cho service map.
