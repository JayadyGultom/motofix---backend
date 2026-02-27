package customer

import (
	"encoding/json"
	"net/http"
	"strconv"

	"bengkel-backend/pkg/response"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	// Customers
	mux.HandleFunc("GET /api/customers", h.ListCustomers)
	mux.HandleFunc("GET /api/customers/{id}", h.GetCustomer)
	mux.HandleFunc("POST /api/customers", h.CreateCustomer)
	mux.HandleFunc("PUT /api/customers/{id}", h.UpdateCustomer)
	mux.HandleFunc("DELETE /api/customers/{id}", h.DeleteCustomer)
	mux.HandleFunc("PATCH /api/customers/{id}/last-service", h.UpdateLastService)

	// Mechanics
	mux.HandleFunc("GET /api/mechanics", h.ListMechanics)
	mux.HandleFunc("GET /api/mechanics/{id}", h.GetMechanic)
	mux.HandleFunc("POST /api/mechanics", h.CreateMechanic)
	mux.HandleFunc("PUT /api/mechanics/{id}", h.UpdateMechanic)
	mux.HandleFunc("DELETE /api/mechanics/{id}", h.DeleteMechanic)
	mux.HandleFunc("PATCH /api/mechanics/{id}/jobs", h.IncrementJobs)
}

// ── Customers ───────────────────────────────────────

func (h *Handler) ListCustomers(w http.ResponseWriter, r *http.Request) {
	customers, err := h.repo.ListCustomers()
	if err != nil {
		response.InternalError(w, "Failed to fetch customers")
		return
	}
	response.OK(w, customers)
}

func (h *Handler) GetCustomer(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "Invalid customer ID")
		return
	}
	c, err := h.repo.GetCustomer(id)
	if err != nil {
		response.NotFound(w, "Customer not found")
		return
	}
	response.OK(w, c)
}

func (h *Handler) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	var req CreateCustomerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	id, err := h.repo.CreateCustomer(req)
	if err != nil {
		response.InternalError(w, "Failed to create customer")
		return
	}
	response.Created(w, map[string]int64{"id": id})
}

func (h *Handler) UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "Invalid customer ID")
		return
	}
	var req CreateCustomerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	if err := h.repo.UpdateCustomer(id, req); err != nil {
		response.InternalError(w, "Failed to update customer")
		return
	}
	response.OK(w, map[string]bool{"success": true})
}

func (h *Handler) DeleteCustomer(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "Invalid customer ID")
		return
	}
	if err := h.repo.DeleteCustomer(id); err != nil {
		response.InternalError(w, "Failed to delete customer")
		return
	}
	response.OK(w, map[string]bool{"success": true})
}

func (h *Handler) UpdateLastService(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "Invalid customer ID")
		return
	}
	if err := h.repo.UpdateLastService(id); err != nil {
		response.InternalError(w, "Failed to update last service")
		return
	}
	response.OK(w, map[string]bool{"success": true})
}

// ── Mechanics ───────────────────────────────────────

func (h *Handler) ListMechanics(w http.ResponseWriter, r *http.Request) {
	mechanics, err := h.repo.ListMechanics()
	if err != nil {
		response.InternalError(w, "Failed to fetch mechanics")
		return
	}
	response.OK(w, mechanics)
}

func (h *Handler) GetMechanic(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "Invalid mechanic ID")
		return
	}
	m, err := h.repo.GetMechanic(id)
	if err != nil {
		response.NotFound(w, "Mechanic not found")
		return
	}
	response.OK(w, m)
}

func (h *Handler) CreateMechanic(w http.ResponseWriter, r *http.Request) {
	var req CreateMechanicRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	id, err := h.repo.CreateMechanic(req)
	if err != nil {
		response.InternalError(w, "Failed to create mechanic")
		return
	}
	response.Created(w, map[string]int64{"id": id})
}

func (h *Handler) UpdateMechanic(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "Invalid mechanic ID")
		return
	}
	var req CreateMechanicRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	if err := h.repo.UpdateMechanic(id, req); err != nil {
		response.InternalError(w, "Failed to update mechanic")
		return
	}
	response.OK(w, map[string]bool{"success": true})
}

func (h *Handler) DeleteMechanic(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "Invalid mechanic ID")
		return
	}
	if err := h.repo.DeleteMechanic(id); err != nil {
		response.InternalError(w, "Failed to delete mechanic")
		return
	}
	response.OK(w, map[string]bool{"success": true})
}

func (h *Handler) IncrementJobs(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "Invalid mechanic ID")
		return
	}
	if err := h.repo.IncrementJobs(id); err != nil {
		response.InternalError(w, "Failed to increment jobs")
		return
	}
	response.OK(w, map[string]bool{"success": true})
}
