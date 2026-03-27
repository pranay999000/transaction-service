package account

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	httputil "github.com/pranay999000/transactions-api/internal/http"
	"github.com/pranay999000/transactions-api/pkg/response"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

type createAccountRequest struct {
	DocumentNumber string `json:"document_number"`
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	httputil.RegisterHandler(mux, "POST /accounts", h.CreateAccount)
	httputil.RegisterHandler(mux, "GET /accounts/{accountId}", h.GetAccount)
}

func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var req createAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	acc, err := h.svc.CreateAccount(req.DocumentNumber)
	if err != nil {
		switch {
		case errors.Is(err, httputil.ErrEmptyDocumentNumber):
			response.Error(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, httputil.ErrAccountAlreadyExists):
			response.Error(w, http.StatusConflict, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	response.JSON(w, http.StatusCreated, acc)
}

func (h *Handler) GetAccount(w http.ResponseWriter, r *http.Request) {
	accountID, err := strconv.Atoi(r.PathValue("accountId"))
	if err != nil || accountID <= 0 {
		response.Error(w, http.StatusBadRequest, "invalid account id")
		return
	}

	acc, err := h.svc.GetAccount(accountID)
	if err != nil {
		if errors.Is(err, httputil.ErrAccountNotFound) {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, acc)
}
