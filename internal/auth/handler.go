package auth

import (
	"encoding/json"
	"net/http"

	"bengkel-backend/pkg/middleware"
	"bengkel-backend/pkg/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/login", h.Login)
	mux.HandleFunc("GET /api/auth/me", h.Me)
	mux.HandleFunc("GET /api/auth/users", h.ListUsers)
	mux.HandleFunc("POST /api/auth/users", h.CreateUser)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	result, err := h.svc.Login(req)
	if err != nil {
		response.Unauthorized(w, err.Error())
		return
	}

	response.OK(w, result)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		response.Unauthorized(w, "Not authenticated")
		return
	}

	user, err := h.svc.GetUser(userID)
	if err != nil {
		response.NotFound(w, "User not found")
		return
	}

	response.OK(w, user)
}

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.svc.ListUsers()
	if err != nil {
		response.InternalError(w, "Failed to fetch users")
		return
	}

	response.OK(w, users)
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	id, err := h.svc.CreateUser(req)
	if err != nil {
		response.InternalError(w, "Failed to create user")
		return
	}

	response.Created(w, map[string]int64{"id": id})
}
