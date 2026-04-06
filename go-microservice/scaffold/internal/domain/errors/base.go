// base.go implements errors package logic for {{SERVICE}} (internal/domain/errors/base.go).
package errors

import (
	"net/http"

	"gitlab.com/btaskee/go-services-model-v2/globalModel/errkit"
	"gitlab.com/btaskee/go-services-model-v2/grpcmodel/service"
)

// Domain error codes follow the pattern: {PREFIX}{CATEGORY}{SEQUENCE}
// TODO: Replace "SVC" prefix with your service prefix (e.g., "ORD" for orders, "PAY" for payments)
//
// Categories:
//   001 = System errors
//   002 = Validation errors
//   003 = Business logic errors
//
// Example: SVC0010001 = System / Internal server error

// System Errors (SVC001XXXX)
var (
	ErrInternalServer = errkit.New(http.StatusInternalServerError, "SVC0010001", "Internal server error", nil, true)

	ErrInvalidRequestBody = errkit.New(http.StatusBadRequest, "SVC0010002", "Invalid request body", &service.ServiceText{
		Vi: "Du lieu yeu cau khong hop le",
		En: "Invalid request body",
	}, false)

	ErrUnauthorized = errkit.New(http.StatusUnauthorized, "SVC0010003", "Unauthorized", &service.ServiceText{
		Vi: "Khong co quyen truy cap",
		En: "Unauthorized",
	}, false)

	ErrUserIdRequired = errkit.New(http.StatusBadRequest, "SVC0010004", "User ID is required", &service.ServiceText{
		Vi: "Ma nguoi dung la bat buoc",
		En: "User ID is required",
	}, false)
)

// Validation Errors (SVC002XXXX)
// TODO: Add your domain-specific validation errors
// var (
//     ErrItemIdRequired = errkit.New(http.StatusBadRequest, "SVC0020001", "Item ID is required", &service.ServiceText{
//         Vi: "...",
//         En: "Item ID is required",
//     }, false)
// )

// Business Logic Errors (SVC003XXXX)
// TODO: Add your domain-specific business errors
// var (
//     ErrItemNotFound = errkit.New(http.StatusNotFound, "SVC0030001", "Item not found", &service.ServiceText{
//         Vi: "...",
//         En: "Item not found",
//     }, false)
// )
