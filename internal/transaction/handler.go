package transaction

import (
	"encoding/json"
	"errors"
	"net/http"

	httputil "github.com/pranay999000/transactions-api/internal/http"
	"github.com/pranay999000/transactions-api/internal/operation_type"
	"github.com/pranay999000/transactions-api/pkg/response"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

type createTransactionRequest struct {
	AccountID       int                            `json:"account_id"`
	OperationTypeID operation_type.OperationTypeID `json:"operation_type_id"`
	Amount          float64                        `json:"amount"`
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	httputil.RegisterHandler(mux, "POST /transactions", h.CreateTransaction)
}

func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var req createTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	tx, err := h.svc.CreateTransaction(req.AccountID, req.OperationTypeID, req.Amount)
	if err != nil {
		switch {
		case errors.Is(err, httputil.ErrInvalidAmount):
			response.Error(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, httputil.ErrAccountNotFound):
			response.Error(w, http.StatusNotFound, err.Error())
		case errors.Is(err, httputil.ErrInvalidOperationType):
			response.Error(w, http.StatusBadRequest, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	response.JSON(w, http.StatusCreated, tx)
}
