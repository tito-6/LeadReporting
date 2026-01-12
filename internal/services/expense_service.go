package services

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"leadtrackerpro/internal/models"
)

type ExpenseService struct {
	expenses []models.Expense
	filePath string
	mutex    sync.RWMutex
}

func NewExpenseService(filePath string) *ExpenseService {
	s := &ExpenseService{
		expenses: make([]models.Expense, 0),
		filePath: filePath,
	}
	if err := s.LoadFromFile(s.filePath); err != nil {
		fmt.Printf("No existing expenses file at %s, starting fresh: %v\n", s.filePath, err)
	} else {
		fmt.Printf("Loaded %d expenses from file %s\n", len(s.expenses), s.filePath)
	}
	return s
}

func (s *ExpenseService) AddExpense(e *models.Expense) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	e.ID = fmt.Sprintf("%d", len(s.expenses)+1)
	e.CreatedAt = time.Now()
	s.expenses = append(s.expenses, *e)
	fmt.Printf("Added expense: ID=%s, Amount=%.2f, Month=%s, Platform=%s, Project=%s. Total expenses: %d\n",
		e.ID, e.AmountTL, e.Month, e.Platform, e.Project, len(s.expenses))
	err := s.saveToFileUnsafe(s.filePath)
	if err != nil {
		fmt.Printf("Error saving expenses to file: %v\n", err)
	}
	return err
}

func (s *ExpenseService) UpdateExpense(id string, updated *models.Expense) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for i, ex := range s.expenses {
		if ex.ID == id {
			updated.ID = id
			updated.CreatedAt = ex.CreatedAt
			s.expenses[i] = *updated
			fmt.Printf("Updated expense: ID=%s, Amount=%.2f, Month=%s, Platform=%s, Project=%s\n",
				updated.ID, updated.AmountTL, updated.Month, updated.Platform, updated.Project)
			return s.saveToFileUnsafe(s.filePath)
		}
	}
	return fmt.Errorf("expense not found")
}

func (s *ExpenseService) DeleteExpense(id string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for i, ex := range s.expenses {
		if ex.ID == id {
			s.expenses = append(s.expenses[:i], s.expenses[i+1:]...)
			fmt.Printf("Deleted expense: ID=%s\n", id)
			return s.saveToFileUnsafe(s.filePath)
		}
	}
	return fmt.Errorf("expense not found")
}

func (s *ExpenseService) GetExpenses(filters map[string]string) ([]models.Expense, float64) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	fmt.Printf("====== GetExpenses called ======\n")
	fmt.Printf("Total expenses in memory: %d\n", len(s.expenses))
	fmt.Printf("Filters: %+v\n", filters)

	var out []models.Expense
	var total float64
	for _, ex := range s.expenses {
		matches := matchesExpenseFilters(ex, filters)
		fmt.Printf("  Expense ID=%s, Month=%s, Platform=%s, Project=%s, Amount=%.2f -> Match=%v\n", 
			ex.ID, ex.Month, ex.Platform, ex.Project, ex.AmountTL, matches)
		if !matches {
			continue
		}
		out = append(out, ex)
		total += ex.AmountTL
	}

	fmt.Printf("====== GetExpenses returning %d expenses, Total: %.2f ======\n", len(out), total)
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, total
}

func (s *ExpenseService) GetSummary(filters map[string]string) models.ExpenseSummary {
	list, total := s.GetExpenses(filters)
	sum := models.ExpenseSummary{
		Total:      total,
		ByMonth:    map[string]float64{},
		ByPlatform: map[string]float64{},
		ByProject:  map[string]float64{},
	}
	if v := filters["month"]; v != "" {
		sum.SelectedMonth = v
	}
	if v := filters["project"]; v != "" {
		sum.SelectedProject = v
	}
	if v := filters["platform"]; v != "" {
		sum.SelectedPlatform = v
	}

	for _, ex := range list {
		sum.ByMonth[ex.Month] += ex.AmountTL
		p := ex.Platform
		if p == "" {
			p = "Belirtilmemiş"
		}
		sum.ByPlatform[p] += ex.AmountTL
		prj := ex.Project
		if prj == "" {
			prj = "Belirtilmemiş"
		}
		sum.ByProject[prj] += ex.AmountTL
	}
	return sum
}

func matchesExpenseFilters(ex models.Expense, f map[string]string) bool {
	// month range supports either month_from/month_to (YYYY-MM) or date_from/date_to (YYYY-MM or YYYY-MM-DD)
	if v := strings.TrimSpace(f["project"]); v != "" && !strings.EqualFold(ex.Project, v) {
		return false
	}
	if v := strings.TrimSpace(f["platform"]); v != "" && !strings.EqualFold(ex.Platform, v) {
		return false
	}
	// exact month filter
	if v := strings.TrimSpace(f["month"]); v != "" && ex.Month != v {
		return false
	}
	// from/to filters
	parseMonth := func(s string) (time.Time, bool) {
		s = strings.TrimSpace(s)
		if s == "" {
			return time.Time{}, false
		}
		// try YYYY-MM first
		if t, err := time.Parse("2006-01", s); err == nil {
			return t, true
		}
		// fallback YYYY-MM-DD to month start
		if t, err := time.Parse("2006-01-02", s); err == nil {
			return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), true
		}
		return time.Time{}, false
	}
	exMonthTime, ok := parseMonth(ex.Month)
	if !ok {
		// if expense month invalid, exclude when range filters supplied
		if f["date_from"] != "" || f["date_to"] != "" || f["month_from"] != "" || f["month_to"] != "" {
			return false
		}
	} else {
		if v := f["date_from"]; v != "" {
			if from, ok := parseMonth(v); ok && exMonthTime.Before(from) {
				return false
			}
		}
		if v := f["date_to"]; v != "" {
			// Add one month to "to" date to make it inclusive
			if to, ok := parseMonth(v); ok {
				toInclusive := to.AddDate(0, 1, 0)
				if !exMonthTime.Before(toInclusive) {
					return false
				}
			}
		}
		if v := f["month_from"]; v != "" {
			if from, ok := parseMonth(v); ok && exMonthTime.Before(from) {
				return false
			}
		}
		if v := f["month_to"]; v != "" {
			// Add one month to "to" date to make it inclusive
			if to, ok := parseMonth(v); ok {
				toInclusive := to.AddDate(0, 1, 0)
				if !exMonthTime.Before(toInclusive) {
					return false
				}
			}
		}
	}
	return true
}

// GetExpensesForDateRange returns expenses within a specific date range with proportional amounts
// This aggregates all expenses whose date range overlaps with the query range
func (s *ExpenseService) GetExpensesForDateRange(startDate, endDate string) []models.Expense {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var result []models.Expense
	
	queryStart, err1 := time.Parse("2006-01-02", startDate)
	queryEnd, err2 := time.Parse("2006-01-02", endDate)
	
	if err1 != nil || err2 != nil {
		fmt.Printf("Error parsing dates: start=%v, end=%v\n", err1, err2)
		return result
	}
	
	for _, expense := range s.expenses {
		var expenseStart, expenseEnd time.Time
		var err error
		
		// Try to use start_date and end_date first
		if expense.StartDate != "" && expense.EndDate != "" {
			expenseStart, err = time.Parse("2006-01-02", expense.StartDate)
			if err != nil {
				continue
			}
			expenseEnd, err = time.Parse("2006-01-02", expense.EndDate)
			if err != nil {
				continue
			}
		} else if expense.Month != "" {
			// Fallback to month-based date range
			expenseStart, err = time.Parse("2006-01", expense.Month)
			if err != nil {
				continue
			}
			// End of month
			expenseEnd = time.Date(expenseStart.Year(), expenseStart.Month()+1, 0, 0, 0, 0, 0, time.UTC)
			expenseStart = time.Date(expenseStart.Year(), expenseStart.Month(), 1, 0, 0, 0, 0, time.UTC)
		} else {
			continue
		}
		
		// Calculate overlap
		overlapStart := maxTime(queryStart, expenseStart)
		overlapEnd := minTime(queryEnd, expenseEnd)
		
		if overlapStart.After(overlapEnd) {
			// No overlap
			continue
		}
		
		// Calculate proportional amount based on overlap
		totalDays := expenseEnd.Sub(expenseStart).Hours()/24 + 1
		overlapDays := overlapEnd.Sub(overlapStart).Hours()/24 + 1
		proportionalAmount := expense.AmountTL * (overlapDays / totalDays)
		
		// Create a copy with proportional amount
		expenseCopy := expense
		expenseCopy.AmountTL = proportionalAmount
		
		result = append(result, expenseCopy)
	}
	
	return result
}

func (s *ExpenseService) SaveToFile(filename string) error {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.saveToFileUnsafe(filename)
}

func (s *ExpenseService) saveToFileUnsafe(filename string) error {
	data, err := json.Marshal(s.expenses)
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func (s *ExpenseService) LoadFromFile(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return json.Unmarshal(data, &s.expenses)
}
