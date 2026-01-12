package services

import (
	"encoding/json"
	"leadtrackerpro/internal/models"
	"leadtrackerpro/internal/parsers"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// VisitService handles office visit data
type VisitService struct {
	visits         []models.Visit
	visitsFilePath string
	mutex          sync.RWMutex
}

// NewVisitService creates a new VisitService instance
func NewVisitService(filePath string) *VisitService {
	s := &VisitService{
		visitsFilePath: filePath,
		visits:         []models.Visit{},
	}
	s.LoadVisits()
	return s
}

// LoadVisits loads visits from JSON or CSV file
func (s *VisitService) LoadVisits() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Check file extension
	ext := strings.ToLower(filepath.Ext(s.visitsFilePath))

	if ext == ".csv" {
		// Load from CSV
		f, err := os.Open(s.visitsFilePath)
		if err != nil {
			if os.IsNotExist(err) {
				println("CSV file not found:", s.visitsFilePath)
				s.visits = []models.Visit{}
				return nil
			}
			return err
		}
		defer f.Close()

		visits, err := parsers.ParseVisitsCSVFile(f)
		if err != nil {
			println("Error parsing CSV:", err.Error())
			return err
		}
		s.visits = visits
		println("Loaded", len(visits), "visits from CSV file", s.visitsFilePath)
		return nil
	}

	// Default: Load from JSON
	data, err := os.ReadFile(s.visitsFilePath)
	if err != nil {
		if os.IsNotExist(err) {
			s.visits = []models.Visit{}
			return nil
		}
		return err
	}

	return json.Unmarshal(data, &s.visits)
}

// SaveVisits saves visits to JSON file
func (s *VisitService) SaveVisits() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	data, err := json.Marshal(s.visits)
	if err != nil {
		return err
	}

	return os.WriteFile(s.visitsFilePath, data, 0644)
}

// GetAllVisits returns all visits
func (s *VisitService) GetAllVisits() []models.Visit {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.visits
}

// AddVisits adds multiple visits
func (s *VisitService) AddVisits(visits []models.Visit) error {
	s.mutex.Lock()
	s.visits = append(s.visits, visits...)
	s.mutex.Unlock()
	return s.SaveVisits()
}

// GetVisitCounts returns visit counts by personnel and project for a date range
func (s *VisitService) GetVisitCounts(dateFrom, dateTo string, projectFilter string) map[string]int {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	counts := make(map[string]int)

	println("===== GetVisitCounts START =====")
	println("dateFrom:", dateFrom)
	println("dateTo:", dateTo)
	println("projectFilter:", projectFilter)
	println("Total visits:", len(s.visits))

	var startDate, endDate *time.Time
	if dateFrom != "" {
		if d, err := time.Parse("2006-01-02", dateFrom); err == nil {
			startDate = &d
		}
	}
	if dateTo != "" {
		if d, err := time.Parse("2006-01-02", dateTo); err == nil {
			endDate = &d
		}
	}

	matchedCount := 0
	for _, visit := range s.visits {
		// Filter by date
		if visit.VisitDate != "" && (startDate != nil || endDate != nil) {
			// Try parsing Turkish date format DD.MM.YYYY
			if parsed, err := time.Parse("02.01.2006", visit.VisitDate); err == nil {
				if startDate != nil && parsed.Before(*startDate) {
					continue
				}
				if endDate != nil && parsed.After(*endDate) {
					continue
				}
			} else if parsed, err := time.Parse("2006-01-02", visit.VisitDate); err == nil {
				if startDate != nil && parsed.Before(*startDate) {
					continue
				}
				if endDate != nil && parsed.After(*endDate) {
					continue
				}
			} else {
				println("Failed to parse date:", visit.VisitDate)
				continue
			}
		}

		// Filter by project if specified
		if projectFilter != "" {
			projectLower := strings.ToLower(strings.TrimSpace(visit.ProjectName))
			filterLower := strings.ToLower(strings.TrimSpace(projectFilter))
			
			println("Comparing visit:", projectLower, "vs filter:", filterLower)
			
			// Exact matching logic:
			// Filter "model sanayi merkezi" should match any project with "sanayi" but NOT "kuyum"
			// Filter "model kuyum merkezi" should match any project with "kuyum" but NOT "sanayi" 
			matched := false
			
			containsSanayi := strings.Contains(projectLower, "sanayi")
			containsKuyum := strings.Contains(projectLower, "kuyum")
			filterIsSanayi := strings.Contains(filterLower, "sanayi")
			filterIsKuyum := strings.Contains(filterLower, "kuyum")
			
			if filterIsSanayi && containsSanayi && !containsKuyum {
				// Sanayi filter: match sanayi projects only (not kuyum)
				matched = true
			} else if filterIsKuyum && containsKuyum && !containsSanayi {
				// Kuyum filter: match kuyum projects only (not sanayi)
				matched = true
			} else if projectLower == filterLower {
				// Exact match fallback
				matched = true
			}
			
			if !matched {
				println("  -> NO MATCH, skipping")
				continue
			}
			println("  -> MATCHED!")
		}

		personnel := visit.Personnel
		if personnel == "" {
			personnel = "Atanmamış"
		}

		counts[personnel]++
		matchedCount++
	}

	println("Matched visits:", matchedCount)
	
	for p, c := range counts {
		println("  ", p, ":", c)
	}

	return counts
}
