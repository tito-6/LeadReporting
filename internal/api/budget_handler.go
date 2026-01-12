package api

import (
	"encoding/json"
	"leadtrackerpro/internal/models"
	"leadtrackerpro/internal/services"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// BudgetHandler handles budget-related HTTP requests
type BudgetHandler struct {
	budgetService  *services.BudgetService
	expenseService *services.ExpenseService
}

// NewBudgetHandler creates a new budget handler
func NewBudgetHandler(budgetService *services.BudgetService, expenseService *services.ExpenseService) *BudgetHandler {
	return &BudgetHandler{
		budgetService:  budgetService,
		expenseService: expenseService,
	}
}

// GetAllBudgets returns all budgets
func (h *BudgetHandler) GetAllBudgets(w http.ResponseWriter, r *http.Request) {
	budgets := h.budgetService.GetAllBudgets()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(budgets)
}

// GetBudgetStats returns budget vs actual comparison
func (h *BudgetHandler) GetBudgetStats(w http.ResponseWriter, r *http.Request) {
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")

	if startDate == "" || endDate == "" {
		http.Error(w, "start_date and end_date are required", http.StatusBadRequest)
		return
	}

	stats := h.budgetService.CalculateBudgetStats(startDate, endDate, h.expenseService)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// AddBudget adds a new budget
func (h *BudgetHandler) AddBudget(w http.ResponseWriter, r *http.Request) {
	var budget models.Budget
	if err := json.NewDecoder(r.Body).Decode(&budget); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.budgetService.AddBudget(budget); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(budget)
}

// UpdateBudget updates an existing budget
func (h *BudgetHandler) UpdateBudget(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var budget models.Budget
	if err := json.NewDecoder(r.Body).Decode(&budget); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.budgetService.UpdateBudget(id, budget); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(budget)
}

// DeleteBudget deletes a budget
func (h *BudgetHandler) DeleteBudget(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.budgetService.DeleteBudget(id); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
