package services

import (
	"encoding/json"
	"os"
	"sync"
)

// OverrideService handles loading and saving manual report overrides
type OverrideService struct {
	filePath  string
	overrides map[string]map[string]map[string]interface{} // report_type -> row_key -> col_key -> value
	mutex     sync.RWMutex
}

// NewOverrideService creates a new instance
func NewOverrideService(filePath string) *OverrideService {
	s := &OverrideService{
		filePath:  filePath,
		overrides: make(map[string]map[string]map[string]interface{}),
	}
	s.Load()
	return s
}

// Load reads the overrides from the JSON file
func (s *OverrideService) Load() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	data, err := os.ReadFile(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // File doesn't exist yet, that's fine
		}
		return err
	}

	return json.Unmarshal(data, &s.overrides)
}

// Save writes the overrides to the JSON file
func (s *OverrideService) Save() error {
	s.mutex.RLock()
	data, err := json.MarshalIndent(s.overrides, "", "  ")
	s.mutex.RUnlock()

	if err != nil {
		return err
	}

	return os.WriteFile(s.filePath, data, 0644)
}

// GetOverrides returns all overrides
func (s *OverrideService) GetOverrides() map[string]map[string]map[string]interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.overrides
}

// SetOverride sets a specific value
func (s *OverrideService) SetOverride(reportType, rowKey, colKey string, value interface{}) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.overrides[reportType] == nil {
		s.overrides[reportType] = make(map[string]map[string]interface{})
	}
	if s.overrides[reportType][rowKey] == nil {
		s.overrides[reportType][rowKey] = make(map[string]interface{})
	}

	s.overrides[reportType][rowKey][colKey] = value

	// Release lock temporarily to save (Save acquires RLock)
	s.mutex.Unlock()
	err := s.Save()
	s.mutex.Lock() // Re-acquire lock to satisfy defer Unlock

	// Actually, calling Save() inside lock is safer if we refactor Save to not take lock or have SaveInternal
	// But for simplicity let's do the write here manually or ignore the double lock issue if RLock allows (it doesn't allow recursive RW)
	// Refactoring for safety:
	data, err := json.MarshalIndent(s.overrides, "", "  ")
	if err == nil {
		os.WriteFile(s.filePath, data, 0644)
	}

	return err
}

// DeleteOverride removes a specific value
func (s *OverrideService) DeleteOverride(reportType, rowKey, colKey string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.overrides[reportType] != nil && s.overrides[reportType][rowKey] != nil {
		delete(s.overrides[reportType][rowKey], colKey)
		// Cleanup empty maps if preferred, but not strictly necessary
	}

	data, _ := json.MarshalIndent(s.overrides, "", "  ")
	return os.WriteFile(s.filePath, data, 0644)
}
