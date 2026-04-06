// response.go implements http package logic for {{SERVICE}} (internal/adapters/inbound/http/response.go).
package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"gitlab.com/btaskee/go-services-model-v2/globalModel/errkit"
)

// SuccessResponse represents a successful API response.
type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
}

// ErrorResponse represents an error API response.
type ErrorResponse struct {
	Success bool   `json:"success"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// unexported aliases for internal use
type successResponse = SuccessResponse
type errorResponse = ErrorResponse

// RespondJSON writes a JSON response with the given status code.
func RespondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	RespondJSON(w, status, data)
}

// RespondError writes an error JSON response.
func RespondError(w http.ResponseWriter, status int, code string, message string) {
	RespondJSON(w, status, ErrorResponse{
		Success: false,
		Code:    code,
		Message: message,
	})
}

func respondError(w http.ResponseWriter, status int, code string, message string) {
	RespondError(w, status, code, message)
}

// RespondSuccess writes a 200 success JSON response.
func RespondSuccess(w http.ResponseWriter, data interface{}) {
	RespondJSON(w, http.StatusOK, SuccessResponse{
		Success: true,
		Data:    data,
	})
}

func respondSuccess(w http.ResponseWriter, data interface{}) {
	RespondSuccess(w, data)
}

// WriteAppError writes an error response from an errkit.AppErr or a generic error.
func WriteAppError(w http.ResponseWriter, err error) {
	var ae *errkit.AppErr
	if errors.As(err, &ae) {
		statusCode := http.StatusBadRequest
		if ae.HTTPStatus != 0 {
			statusCode = ae.HTTPStatus
		}
		code := ""
		if ae.Code != "" {
			code = ae.Code
		}
		message := ""
		if ae.Message != "" {
			message = ae.Message
		}
		RespondError(w, statusCode, code, message)
		return
	}
	RespondError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Internal server error")
}

func writeAppError(w http.ResponseWriter, err error) {
	WriteAppError(w, err)
}
