package transaction

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"bengkel-backend/pkg/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/transactions", h.Create)
	mux.HandleFunc("GET /api/transactions", h.List)
	mux.HandleFunc("GET /api/transactions/{id}", h.GetByID)
	mux.HandleFunc("GET /api/transactions/today/count", h.TodayCount)
	mux.HandleFunc("GET /api/transactions/today/income", h.TodayIncome)
	mux.HandleFunc("GET /api/transactions/monthly", h.MonthlyIncome)
	mux.HandleFunc("GET /api/transactions/income-between", h.IncomeBetween)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	result, err := h.svc.CreateTransaction(req)
	if err != nil {
		response.InternalError(w, "Failed to create transaction")
		return
	}

	response.Created(w, result)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	trans, err := h.svc.List()
	if err != nil {
		response.InternalError(w, "Failed to fetch transactions")
		return
	}
	response.OK(w, trans)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "Invalid transaction ID")
		return
	}
	detail, err := h.svc.GetByID(id)
	if err != nil {
		response.NotFound(w, "Transaction not found")
		return
	}
	response.OK(w, detail)
}

func (h *Handler) TodayCount(w http.ResponseWriter, r *http.Request) {
	count, err := h.svc.TodayCount()
	if err != nil {
		response.InternalError(w, "Failed to count transactions")
		return
	}
	response.OK(w, map[string]int{"count": count})
}

func (h *Handler) TodayIncome(w http.ResponseWriter, r *http.Request) {
	total, err := h.svc.TodayIncome()
	if err != nil {
		response.InternalError(w, "Failed to get today income")
		return
	}
	response.OK(w, map[string]float64{"total": total})
}

func (h *Handler) MonthlyIncome(w http.ResponseWriter, r *http.Request) {
	year := time.Now().Year()
	if y := r.URL.Query().Get("year"); y != "" {
		if parsed, err := strconv.Atoi(y); err == nil {
			year = parsed
		}
	}

	data, err := h.svc.MonthlyIncome(year)
	if err != nil {
		response.InternalError(w, "Failed to get monthly income")
		return
	}
	response.OK(w, data)
}

func (h *Handler) IncomeBetween(w http.ResponseWriter, r *http.Request) {
	start := r.URL.Query().Get("start")
	end := r.URL.Query().Get("end")
	if start == "" || end == "" {
		response.BadRequest(w, "start and end query params required")
		return
	}

	total, err := h.svc.IncomeBetween(start, end)
	if err != nil {
		response.InternalError(w, "Failed to get income")
		return
	}
	response.OK(w, map[string]float64{"total": total})
}
