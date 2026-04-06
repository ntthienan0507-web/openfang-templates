// router.go implements http package logic for {{SERVICE}} (internal/adapters/inbound/http/router.go).
package http

import (
	nethttp "net/http"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
	"gitlab.com/btaskee/go-services-model-v2/globalMiddleware"
	"go.uber.org/zap"

	// TODO: Import your generated swagger docs
	// _ "{{MODULE}}/docs"
)

// SetupRouter creates and configures the Gorilla Mux router with all routes and middleware.
// Routes use prefixed paths under /api/v1/{{SERVICE}} for Kong gateway integration.
// Middleware order: JWTParse -> ErrorHandling -> Correlation -> Logging -> Handler
//
// TODO: Add your handler parameters to the function signature.
// Example:
//
//	func SetupRouter(
//	    exampleHandler *exampleHandler,
//	    logger *zap.Logger,
//	    internalAPIKey string,
//	) *mux.Router {
func SetupRouter(
	// TODO: Add handler parameters here
	logger *zap.Logger,
	internalAPIKey string,
) *mux.Router {
	r := mux.NewRouter()

	// Apply middleware chain: JWTParse -> ErrorHandling -> Correlation -> Trace -> Logging
	r.Use(globalMiddleware.HTTPJWTMiddleware)
	r.Use(ErrorHandlingMiddleware(logger))
	r.Use(CorrelationMiddleware)
	r.Use(TraceMiddleware)
	r.Use(LoggingMiddleware(logger))

	// ==================== API Routes ====================
	// TODO: Replace with your API prefix and version
	v1 := r.PathPrefix("/api/v1/{{SERVICE}}").Subrouter()

	// TODO: Replace with your domain routes. Examples:
	// v1.HandleFunc("/items", exampleHandler.CreateItem).Methods("POST")
	// v1.HandleFunc("/items/{id}", exampleHandler.GetItem).Methods("GET")
	// v1.HandleFunc("/items/{id}", exampleHandler.UpdateItem).Methods("PUT")
	// v1.HandleFunc("/items/{id}", exampleHandler.DeleteItem).Methods("DELETE")
	// v1.HandleFunc("/items", exampleHandler.ListItems).Methods("GET")
	_ = v1 // Remove when routes are added

	// Swagger
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	// Health (no auth, no prefix)
	r.HandleFunc("/health", func(w nethttp.ResponseWriter, _ *nethttp.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		w.Write([]byte(`{"status":"ok"}`))
	}).Methods("GET")
	r.HandleFunc("/ready", func(w nethttp.ResponseWriter, _ *nethttp.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		w.Write([]byte(`{"status":"ready"}`))
	}).Methods("GET")

	return r
}
