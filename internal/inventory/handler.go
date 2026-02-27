package inventory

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
	// Categories
	mux.HandleFunc("GET /api/categories", h.ListCategories)
	mux.HandleFunc("POST /api/categories", h.CreateCategory)

	// Products
	mux.HandleFunc("GET /api/products", h.ListProducts)
	mux.HandleFunc("GET /api/products/low-stock", h.LowStockProducts)
	mux.HandleFunc("GET /api/products/low-stock/count", h.LowStockCount)
	mux.HandleFunc("GET /api/products/{id}", h.GetProduct)
	mux.HandleFunc("POST /api/products", h.CreateProduct)
	mux.HandleFunc("PUT /api/products/{id}", h.UpdateProduct)
	mux.HandleFunc("DELETE /api/products/{id}", h.DeleteProduct)
	mux.HandleFunc("PATCH /api/products/{id}/stock", h.AdjustStock)

	// Services
	mux.HandleFunc("GET /api/services", h.ListServices)
	mux.HandleFunc("POST /api/services", h.CreateService)
	mux.HandleFunc("PUT /api/services/{id}", h.UpdateService)
	mux.HandleFunc("DELETE /api/services/{id}", h.DeleteService)
}

// ── Categories ──────────────────────────────────────

func (h *Handler) ListCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := h.repo.ListCategories()
	if err != nil {
		response.InternalError(w, "Failed to fetch categories")
		return
	}
	response.OK(w, cats)
}

func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var req struct{ Name string `json:"name"` }
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	id, err := h.repo.CreateCategory(req.Name)
	if err != nil {
		response.InternalError(w, "Failed to create category")
		return
	}
	response.Created(w, map[string]int64{"id": id})
}

// ── Products ────────────────────────────────────────

func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.repo.ListProducts()
	if err != nil {
		response.InternalError(w, "Failed to fetch products")
		return
	}
	response.OK(w, products)
}

func (h *Handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "Invalid product ID")
		return
	}
	product, err := h.repo.GetProduct(id)
	if err != nil {
		response.NotFound(w, "Product not found")
		return
	}
	response.OK(w, product)
}

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	id, err := h.repo.CreateProduct(req)
	if err != nil {
		response.InternalError(w, "Failed to create product")
		return
	}
	response.Created(w, map[string]int64{"id": id})
}

func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "Invalid product ID")
		return
	}
	var req CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	if err := h.repo.UpdateProduct(id, req); err != nil {
		response.InternalError(w, "Failed to update product")
		return
	}
	response.OK(w, map[string]bool{"success": true})
}

func (h *Handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "Invalid product ID")
		return
	}
	if err := h.repo.DeleteProduct(id); err != nil {
		response.InternalError(w, "Failed to delete product")
		return
	}
	response.OK(w, map[string]bool{"success": true})
}

func (h *Handler) AdjustStock(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "Invalid product ID")
		return
	}
	var req StockAdjustRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	if err := h.repo.AdjustStock(id, req.Quantity); err != nil {
		response.InternalError(w, "Failed to adjust stock")
		return
	}
	response.OK(w, map[string]bool{"success": true})
}

func (h *Handler) LowStockProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.repo.LowStockProducts()
	if err != nil {
		response.InternalError(w, "Failed to fetch low stock products")
		return
	}
	response.OK(w, products)
}

func (h *Handler) LowStockCount(w http.ResponseWriter, r *http.Request) {
	count, err := h.repo.LowStockCount()
	if err != nil {
		response.InternalError(w, "Failed to count low stock")
		return
	}
	response.OK(w, map[string]int{"count": count})
}

// ── Services ────────────────────────────────────────

func (h *Handler) ListServices(w http.ResponseWriter, r *http.Request) {
	svcs, err := h.repo.ListServices()
	if err != nil {
		response.InternalError(w, "Failed to fetch services")
		return
	}
	response.OK(w, svcs)
}

func (h *Handler) CreateService(w http.ResponseWriter, r *http.Request) {
	var req CreateServiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	id, err := h.repo.CreateService(req)
	if err != nil {
		response.InternalError(w, "Failed to create service")
		return
	}
	response.Created(w, map[string]int64{"id": id})
}

func (h *Handler) UpdateService(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "Invalid service ID")
		return
	}
	var req CreateServiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	if err := h.repo.UpdateService(id, req); err != nil {
		response.InternalError(w, "Failed to update service")
		return
	}
	response.OK(w, map[string]bool{"success": true})
}

func (h *Handler) DeleteService(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.BadRequest(w, "Invalid service ID")
		return
	}
	if err := h.repo.DeleteService(id); err != nil {
		response.InternalError(w, "Failed to delete service")
		return
	}
	response.OK(w, map[string]bool{"success": true})
}
