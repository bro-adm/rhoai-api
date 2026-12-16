package queryintent

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/opendatahub/tenancy-api/internal/intent"
	"github.com/opendatahub/tenancy-api/internal/parsers"
	"github.com/opendatahub/tenancy-api/internal/token"
)

const QueryParam = "query"

type Handler struct {
	intent *intent.CompositeIntent[parsers.Term]
	logger *slog.Logger
}

func NewHandler(i *intent.CompositeIntent[parsers.Term], logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{intent: i, logger: logger}
}

func (h *Handler) Register(r chi.Router) {
	r.Get("/api/v1/query/intent", h.queryIntent)
}

type errorResponse struct {
	Error            string `json:"error"`
	ExceptionCode    string `json:"exceptionCode"`
	ErrorDescription string `json:"error_description"`
}

func writeError(w http.ResponseWriter, status int, e errorResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(e)
}

func (h *Handler) queryIntent(w http.ResponseWriter, r *http.Request) {
	user := token.UserFromContext(r.Context())
	if user == nil {
		h.logger.Warn("Rejected query-intent request without user context")
		writeError(w, http.StatusUnauthorized, errorResponse{
			Error:            "unauthorized",
			ExceptionCode:    "AUTH_FAILURE",
			ErrorDescription: "authentication is required",
		})
		return
	}

	classified, err := h.intent.Classify(r.Context(), r.URL.Query().Get(QueryParam))
	if err != nil {
		if errors.Is(err, intent.ErrInvalidQuery) {
			h.logger.Warn("Rejected query-intent request with invalid query", "error", err)
			writeError(w, http.StatusBadRequest, errorResponse{
				Error:            "invalid query",
				ExceptionCode:    "INVALID_QUERY",
				ErrorDescription: "the query parameter is not a valid LogQL expression",
			})
			return
		}
		h.logger.Error("Failed to evaluate query intent", "error", err)
		writeError(w, http.StatusInternalServerError, errorResponse{
			Error:            "internal error",
			ExceptionCode:    "INTERNAL_ERROR",
			ErrorDescription: "failed to evaluate query intent",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(classified)
}
