package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"leadtrackerpro/internal/models"
	"os"
	"time"
)

// LoadManualSalesFromFile loads manual sales entries from a JSON file
func (s *LeadService) LoadManualSalesFromFile(filename string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	return json.Unmarshal(data, &s.manualSales)
}

// SaveManualSalesToFile saves manual sales entries to a JSON file
func (s *LeadService) SaveManualSalesToFile(filename string) error {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.saveManualSalesToFileUnsafe(filename)
}

func (s *LeadService) saveManualSalesToFileUnsafe(filename string) error {
	data, err := json.MarshalIndent(s.manualSales, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

// GetManualSales returns all manual sales entries
func (s *LeadService) GetManualSales() ([]models.ManualSalesEntry, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	// Return a copy to be safe
	result := make([]models.ManualSalesEntry, len(s.manualSales))
	copy(result, s.manualSales)
	return result, nil
}

// SaveManualSale saves or updates a manual sales entry
func (s *LeadService) SaveManualSale(entry models.ManualSalesEntry) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	now := time.Now().Format("2006-01-02 15:04:05")

	if entry.ID == "" {
		// New Entry
		entry.ID = fmt.Sprintf("%d", time.Now().UnixNano())
		entry.Date = now
		entry.LastUpdated = now
		s.manualSales = append(s.manualSales, entry)
	} else {
		// Update Existing
		found := false
		for i, e := range s.manualSales {
			if e.ID == entry.ID {
				entry.LastUpdated = now
				// Preserve creation date if not provided
				if entry.Date == "" {
					entry.Date = e.Date
				}
				s.manualSales[i] = entry
				found = true
				break
			}
		}
		if !found {
			// ID provided but not found? Treat as new or error?
			// Original code treated as new if not found, let's allow add with ID
			entry.LastUpdated = now
			if entry.Date == "" {
				entry.Date = now
			}
			s.manualSales = append(s.manualSales, entry)
		}
	}

	return s.saveManualSalesToFileUnsafe(s.manualSalesPath)
}

// DeleteManualSale deletes a manual sales entry by ID
func (s *LeadService) DeleteManualSale(id string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for i, entry := range s.manualSales {
		if entry.ID == id {
			s.manualSales = append(s.manualSales[:i], s.manualSales[i+1:]...)
			return s.saveManualSalesToFileUnsafe(s.manualSalesPath)
		}
	}
	return errors.New("entry not found")
}
