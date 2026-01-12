package services

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"leadtrackerpro/internal/models"
	"os"
	"strings"
	"time"
)

const budgetFilePath = "budgets_data.json"

// BudgetService handles budget operations
type BudgetService struct {
	budgets []models.Budget
}

// NewBudgetService creates a new budget service
func NewBudgetService() *BudgetService {
	return &BudgetService{
		budgets: []models.Budget{},
	}
}

// LoadBudgets loads budgets from JSON file
func (s *BudgetService) LoadBudgets() error {
	if _, err := os.Stat(budgetFilePath); os.IsNotExist(err) {
		// Create empty file if it doesn't exist
		emptyData := []models.Budget{}
		data, _ := json.MarshalIndent(emptyData, "", "  ")
		if err := ioutil.WriteFile(budgetFilePath, data, 0644); err != nil {
			return fmt.Errorf("failed to create budgets file: %v", err)
		}
		s.budgets = emptyData
		return nil
	}

	data, err := ioutil.ReadFile(budgetFilePath)
	if err != nil {
		return fmt.Errorf("failed to read budgets file: %v", err)
	}

	if err := json.Unmarshal(data, &s.budgets); err != nil {
		return fmt.Errorf("failed to parse budgets JSON: %v", err)
	}

	fmt.Printf("Loaded %d budgets\n", len(s.budgets))
	return nil
}

// GetAllBudgets returns all budgets
func (s *BudgetService) GetAllBudgets() []models.Budget {
	return s.budgets
}

// GetBudgetsForDateRange returns budgets that overlap with the given date range
func (s *BudgetService) GetBudgetsForDateRange(startDate, endDate string) []models.Budget {
	var filtered []models.Budget

	for _, budget := range s.budgets {
		// Check if budget period overlaps with query period
		if s.dateRangesOverlap(budget.StartDate, budget.EndDate, startDate, endDate) {
			filtered = append(filtered, budget)
		}
	}

	return filtered
}

// dateRangesOverlap checks if two date ranges overlap
func (s *BudgetService) dateRangesOverlap(start1, end1, start2, end2 string) bool {
	// Parse dates
	s1, err1 := time.Parse("2006-01-02", start1)
	e1, err2 := time.Parse("2006-01-02", end1)
	s2, err3 := time.Parse("2006-01-02", start2)
	e2, err4 := time.Parse("2006-01-02", end2)

	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		return false
	}

	// Ranges overlap if: start1 <= end2 AND end1 >= start2
	return !s1.After(e2) && !e1.Before(s2)
}

// CalculateBudgetStats compares budgets with actual expenses for a date range
// Budgets are calculated proportionally based on the overlapping days
func (s *BudgetService) CalculateBudgetStats(startDate, endDate string, expenseService *ExpenseService) []models.BudgetStats {
	budgets := s.GetBudgetsForDateRange(startDate, endDate)
	var stats []models.BudgetStats

	// Parse query date range
	queryStart, err1 := time.Parse("2006-01-02", startDate)
	queryEnd, err2 := time.Parse("2006-01-02", endDate)
	if err1 != nil || err2 != nil {
		fmt.Printf("Error parsing query dates: %v, %v\n", err1, err2)
		return stats
	}

	// Get all expenses for the date range
	expenses := expenseService.GetExpensesForDateRange(startDate, endDate)

	// Group expenses by project and platform
	expenseMap := make(map[string]float64)
	for _, expense := range expenses {
		// Map "Other" platform to "Sahibinden" for budget comparison
		platform := expense.Platform
		if strings.ToLower(platform) == "other" {
			platform = "Sahibinden"
		}
		key := s.makeBudgetKey(expense.Project, platform)
		expenseMap[key] += expense.AmountTL
	}

	// Calculate proportional budgets and stats
	budgetMap := make(map[string]*models.BudgetStats)
	
	// Group budgets by project-platform to find the most specific one
	budgetsByKey := make(map[string][]models.Budget)
	for _, budget := range budgets {
		key := s.makeBudgetKey(budget.Project, budget.Platform)
		budgetsByKey[key] = append(budgetsByKey[key], budget)
	}
	
	// For each project-platform, find the most specific budget (smallest date range that covers query)
	bestBudgets := make(map[string]models.Budget)
	for key, budgetList := range budgetsByKey {
		var bestBudget *models.Budget
		var bestScore int
		
		for i := range budgetList {
			b := &budgetList[i]
			budgetStart, _ := time.Parse("2006-01-02", b.StartDate)
			budgetEnd, _ := time.Parse("2006-01-02", b.EndDate)
			
			// Check if this budget overlaps with query range
			overlapStart := maxTime(queryStart, budgetStart)
			overlapEnd := minTime(queryEnd, budgetEnd)
			if overlapStart.After(overlapEnd) {
				continue // No overlap
			}
			
			// Score based on how well this budget matches the query:
			// Higher score = better match
			score := 0
			
			// Perfect match: budget exactly equals query range
			if budgetStart.Equal(queryStart) && budgetEnd.Equal(queryEnd) {
				score = 1000
			} else if (budgetStart.Equal(queryStart) || budgetStart.Before(queryStart)) &&
				(budgetEnd.Equal(queryEnd) || budgetEnd.After(queryEnd)) {
				// Budget completely contains query range
				// Prefer budgets that are closer to query size
				budgetDays := budgetEnd.Sub(budgetStart).Hours() / 24
				queryDays := queryEnd.Sub(queryStart).Hours() / 24
				// Lower difference = higher score
				score = 500 - int(budgetDays-queryDays)
			} else {
				// Partial overlap - least preferred
				overlapDays := overlapEnd.Sub(overlapStart).Hours() / 24
				score = int(overlapDays)
			}
			
			// Select the budget with highest score
			if bestBudget == nil || score > bestScore {
				bestBudget = b
				bestScore = score
			}
		}
		
		if bestBudget != nil {
			bestBudgets[key] = *bestBudget
		}
	}
	
	// Now calculate stats using only the best (most specific) budget for each key
	for key, budget := range bestBudgets {
		// Parse budget date range
		budgetStart, err1 := time.Parse("2006-01-02", budget.StartDate)
		budgetEnd, err2 := time.Parse("2006-01-02", budget.EndDate)
		if err1 != nil || err2 != nil {
			fmt.Printf("Error parsing budget dates: %v, %v\n", err1, err2)
			continue
		}

		// Calculate overlap
		overlapStart := maxTime(queryStart, budgetStart)
		overlapEnd := minTime(queryEnd, budgetEnd)

		// Calculate days
		totalBudgetDays := budgetEnd.Sub(budgetStart).Hours()/24 + 1
		overlapDays := overlapEnd.Sub(overlapStart).Hours()/24 + 1
		
		// Calculate proportional budget
		proportionalBudget := budget.Amount * (overlapDays / totalBudgetDays)
		
		fmt.Printf("Budget %s-%s: Total=%d days, Overlap=%d days, Budget=%.2f, Proportional=%.2f\n",
			budget.Project, budget.Platform, int(totalBudgetDays), int(overlapDays), budget.Amount, proportionalBudget)

		actual := expenseMap[key]
		budgetMap[key] = &models.BudgetStats{
			Project:    budget.Project,
			Platform:   budget.Platform,
			Budget:     proportionalBudget,
			Actual:     actual,
			StartDate:  budget.StartDate,
			EndDate:    budget.EndDate,
		}
	}

	// Convert map to slice and calculate difference/utilization
	for _, stat := range budgetMap {
		stat.Difference = stat.Budget - stat.Actual
		if stat.Budget > 0 {
			stat.UtilizationPct = (stat.Actual / stat.Budget) * 100
		}
		stats = append(stats, *stat)
	}

	return stats
}

// Helper functions for time comparison
func maxTime(t1, t2 time.Time) time.Time {
	if t1.After(t2) {
		return t1
	}
	return t2
}

func minTime(t1, t2 time.Time) time.Time {
	if t1.Before(t2) {
		return t1
	}
	return t2
}

// makeBudgetKey creates a unique key for project-platform combination
func (s *BudgetService) makeBudgetKey(project, platform string) string {
	return strings.ToLower(project) + "||" + strings.ToLower(platform)
}

// AddBudget adds a new budget
func (s *BudgetService) AddBudget(budget models.Budget) error {
	// Generate ID
	budget.ID = fmt.Sprintf("%d", len(s.budgets)+1)
	budget.CreatedAt = time.Now()

	s.budgets = append(s.budgets, budget)

	return s.saveBudgets()
}

// UpdateBudget updates an existing budget
func (s *BudgetService) UpdateBudget(id string, updatedBudget models.Budget) error {
	for i, budget := range s.budgets {
		if budget.ID == id {
			updatedBudget.ID = id
			updatedBudget.CreatedAt = budget.CreatedAt
			s.budgets[i] = updatedBudget
			return s.saveBudgets()
		}
	}
	return fmt.Errorf("budget not found")
}

// DeleteBudget deletes a budget
func (s *BudgetService) DeleteBudget(id string) error {
	for i, budget := range s.budgets {
		if budget.ID == id {
			s.budgets = append(s.budgets[:i], s.budgets[i+1:]...)
			return s.saveBudgets()
		}
	}
	return fmt.Errorf("budget not found")
}

// saveBudgets saves budgets to JSON file
func (s *BudgetService) saveBudgets() error {
	data, err := json.MarshalIndent(s.budgets, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal budgets: %v", err)
	}

	if err := ioutil.WriteFile(budgetFilePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write budgets file: %v", err)
	}

	return nil
}
