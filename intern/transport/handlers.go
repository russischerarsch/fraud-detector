package transport

import (
	"context"
	"encoding/json"
	"errors"
	"fraud-detector/intern/domain"
	"fraud-detector/intern/transport/dto"
	"log"
	"net/http"
)

type Service interface {
	CreateTransaction(ctx context.Context, userID, amount int64,
		transType, merchant, currency, country string) (int64, error)
}

type handlers struct {
	svc Service
}

func NewService(svc Service) *handlers {
	return &handlers{svc: svc}
}

func (h *handlers) CreateTransactions(w http.ResponseWriter, r *http.Request) {
	t := domain.Transaction{}
	err := json.NewDecoder(r.Body).Decode(&t)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "failed to decode")
		log.Printf("decode: %v", err)
		return
	}
	id := dto.ResponseID{}
	id.ID, err = h.svc.CreateTransaction(r.Context(), t.UserID, t.Amount, t.Type, t.Merchant, t.Currency, t.Country)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrEmptyCurrency):
			writeJSONError(w, http.StatusBadRequest, "currency required")
			return
		case errors.Is(err, domain.ErrEmptyType):
			writeJSONError(w, http.StatusBadRequest, "type required")
			return
		case errors.Is(err, domain.ErrNegativeAmount):
			writeJSONError(w, http.StatusBadRequest, "pass positive number for amount")
			return
		case errors.Is(err, domain.ErrNegativeUserID):
			writeJSONError(w, http.StatusBadRequest, "pass positive number for user id")
			return
		default:
			writeJSONError(w, http.StatusInternalServerError, "server error")
			log.Printf("create transaction: %v", err)
			return
		}

		writeJSONError(w, http.StatusInternalServerError, "server error")
		log.Printf("create transaction: %v", err)
		return
	}
	writeJSON(w, http.StatusCreated, id)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, dto.ErrResponse{Error: msg})
}
