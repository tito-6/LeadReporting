package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/render"

	"leadtrackerpro/internal/models"
	"leadtrackerpro/internal/services"
)

type ExpenseHandler struct {
	service *services.ExpenseService
}

func NewExpenseHandler(s *services.ExpenseService) *ExpenseHandler {
	return &ExpenseHandler{service: s}
}

// CreateExpense handles POST /api/v1/expenses
func (h *ExpenseHandler) CreateExpense(w http.ResponseWriter, r *http.Request) {
	var req models.Expense
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.APIResponse{Success: false, Error: "Invalid JSON: " + err.Error()})
		return
	}
	if req.AmountTL <= 0 || req.Month == "" || req.Platform == "" || req.Project == "" {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.APIResponse{Success: false, Error: "amount_tl, month, platform and project are required"})
		return
	}
	if err := h.service.AddExpense(&req); err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.APIResponse{Success: false, Error: "Failed to save expense: " + err.Error()})
		return
	}
	render.JSON(w, r, models.APIResponse{Success: true, Data: req})
}

// GetExpenses handles GET /api/v1/expenses
func (h *ExpenseHandler) GetExpenses(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filters := map[string]string{
		"project":    q.Get("project"),
		"platform":   q.Get("platform"),
		"month":      q.Get("month"),
		"date_from":  q.Get("date_from"),
		"date_to":    q.Get("date_to"),
		"month_from": q.Get("month_from"),
		"month_to":   q.Get("month_to"),
	}
	list, total := h.service.GetExpenses(filters)
	render.JSON(w, r, models.APIResponse{Success: true, Data: map[string]interface{}{
		"expenses": list,
		"total":    total,
	}})
}

// GetSummary handles GET /api/v1/expenses/summary
func (h *ExpenseHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filters := map[string]string{
		"project":    q.Get("project"),
		"platform":   q.Get("platform"),
		"month":      q.Get("month"),
		"date_from":  q.Get("date_from"),
		"date_to":    q.Get("date_to"),
		"month_from": q.Get("month_from"),
		"month_to":   q.Get("month_to"),
	}
	summary := h.service.GetSummary(filters)
	render.JSON(w, r, models.APIResponse{Success: true, Data: summary})
}

// UpdateExpense handles PUT /api/v1/expenses/:id
func (h *ExpenseHandler) UpdateExpense(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.APIResponse{Success: false, Error: "ID is required"})
		return
	}

	var req models.Expense
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.APIResponse{Success: false, Error: "Invalid JSON: " + err.Error()})
		return
	}

	if req.AmountTL <= 0 || req.Month == "" || req.Platform == "" || req.Project == "" {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.APIResponse{Success: false, Error: "amount_tl, month, platform and project are required"})
		return
	}

	if err := h.service.UpdateExpense(id, &req); err != nil {
		render.Status(r, http.StatusNotFound)
		render.JSON(w, r, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	render.JSON(w, r, models.APIResponse{Success: true, Data: req})
}

// DeleteExpense handles DELETE /api/v1/expenses/:id
func (h *ExpenseHandler) DeleteExpense(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.APIResponse{Success: false, Error: "ID is required"})
		return
	}

	if err := h.service.DeleteExpense(id); err != nil {
		render.Status(r, http.StatusNotFound)
		render.JSON(w, r, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	render.JSON(w, r, models.APIResponse{Success: true, Data: map[string]string{"message": "Expense deleted"}})
}
