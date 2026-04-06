// request.go implements http package logic for {{SERVICE}} (internal/adapters/inbound/http/request.go).
package http

import (
	"encoding/json"
	"net/http"
)

// ParseJSON decodes the JSON body of an HTTP request into the target struct.
func ParseJSON(r *http.Request, target interface{}) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}
