// Package httpx contains shared HTTP helpers: JSON encoding, consistent error
// responses, request decoding/validation and pagination.
package httpx

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/JUNAID-KT/mtums/internal/platform/apperror"
)

// ErrorBody is the consistent error envelope returned by every endpoint.
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail describes an error.
type ErrorDetail struct {
	Code    string            `json:"code" example:"not_found"`
	Message string            `json:"message" example:"user not found"`
	Details map[string]string `json:"details,omitempty"`
}

// JSON writes v as JSON with the given status.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

// NoContent writes a 204 response.
func NoContent(w http.ResponseWriter) { w.WriteHeader(http.StatusNoContent) }

// Error writes err using the consistent error envelope. Internal errors are
// logged and their details hidden from the client.
func Error(w http.ResponseWriter, r *http.Request, err error) {
	ae := apperror.From(err)
	if ae.Kind == apperror.KindInternal {
		slog.ErrorContext(r.Context(), "internal error",
			"err", err, "method", r.Method, "path", r.URL.Path)
	}
	JSON(w, ae.Status(), ErrorBody{Error: ErrorDetail{
		Code:    string(ae.Kind),
		Message: ae.Message,
		Details: ae.Details,
	}})
}
