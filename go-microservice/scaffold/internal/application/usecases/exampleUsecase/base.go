// base.go implements exampleUsecase package logic for {{SERVICE}}.
// TODO: Rename this package to match your domain (e.g., orderUsecase, paymentUsecase)
package exampleUsecase

import (
	// TODO: Import your outbound port interfaces
	// "{{MODULE}}/internal/ports/outbound/cache"
	// "{{MODULE}}/internal/ports/outbound/repository"
	// "{{MODULE}}/internal/ports/outbound/services"
	"go.uber.org/zap"
)

// IExampleUsecase defines the use case interface (inbound port).
// TODO: Replace with your domain entity and methods.
type IExampleUsecase interface {
	// CreateItem(ctx context.Context, req CreateItemRequest) (*CreateItemResponse, error)
	// GetItem(ctx context.Context, req GetItemRequest) (*GetItemResponse, error)
}

// exampleUsecase implements IExampleUsecase.
type exampleUsecase struct {
	// TODO: Replace with your repository and service dependencies (outbound ports)
	// itemRepo    repository.IItemRepository
	// cacheService cache.ICacheService
	// externalSvc  services.IExternalServiceClient
	logger *zap.Logger
}

// NewExampleUsecase creates a new use case with required dependencies and optional functional options.
func NewExampleUsecase(
	// TODO: Add your required dependencies here
	// itemRepo repository.IItemRepository,
	logger *zap.Logger,
	opts ...ExampleUsecaseOption,
) IExampleUsecase {
	uc := &exampleUsecase{
		// itemRepo: itemRepo,
		logger: logger,
	}
	for _, opt := range opts {
		opt(uc)
	}
	return uc
}

// ExampleUsecaseOption is a functional option for exampleUsecase.
// Use this pattern for optional dependencies (e.g., services that may not be configured).
type ExampleUsecaseOption func(*exampleUsecase)

// Example functional option:
// WithExternalService sets an optional external service client.
// func WithExternalService(svc services.IExternalServiceClient) ExampleUsecaseOption {
//     return func(u *exampleUsecase) {
//         u.externalSvc = svc
//     }
// }

// Ensure interface compliance at compile time
var _ IExampleUsecase = (*exampleUsecase)(nil)

// TODO: Implement your use case methods in separate files (e.g., create_item.go, get_item.go)
// func (uc *exampleUsecase) CreateItem(ctx context.Context, req CreateItemRequest) (*CreateItemResponse, error) {
//     // 1. Validate request
//     // 2. Call repository (outbound port)
//     // 3. Return response DTO
// }
