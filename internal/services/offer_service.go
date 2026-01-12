package services

import (
	"encoding/json"
	"fmt"
	"leadtrackerpro/internal/models"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// OfferService handles all offer-related business logic
type OfferService struct {
	offers   []models.Offer
	filePath string
	mutex    sync.RWMutex
}

// NewOfferService creates a new instance of OfferService
func NewOfferService(filePath string) *OfferService {
	service := &OfferService{
		offers:   make([]models.Offer, 0),
		filePath: filePath,
	}
	// Try to load any existing offers from file
	service.LoadFromFile(service.filePath)
	return service
}

// AddOffers adds multiple offers to the service
func (s *OfferService) AddOffers(newOffers []models.Offer) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Simple appends for now, could add deduplication based on ID if available
	s.offers = append(s.offers, newOffers...)

	// Save to file
	return s.saveToFileUnsafe(s.filePath)
}

// GetOffers returns filtered offers
func (s *OfferService) GetOffers(filters map[string]interface{}) ([]models.Offer, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var result []models.Offer

	for _, offer := range s.offers {
		if s.matchesFilters(offer, filters) {
			result = append(result, offer)
		}
	}

	// Sort by date descending
	sort.Slice(result, func(i, j int) bool {
		return result[i].Tarih.After(result[j].Tarih)
	})

	return result, nil
}

func (s *OfferService) matchesFilters(offer models.Offer, filters map[string]interface{}) bool {
	for key, value := range filters {
		switch key {
		case "month":
			// value format: YYYY-MM
			if v, ok := value.(string); ok && v != "" {
				offerMonth := offer.Tarih.Format("2006-01")
				if offerMonth != v {
					return false
				}
			}
		case "project":
			if v, ok := value.(string); ok && v != "" {
				if !strings.EqualFold(offer.Proje, v) {
					return false
				}
			}
		case "personnel":
			if v, ok := value.(string); ok && v != "" {
				if !strings.EqualFold(offer.AtananPersonel, v) {
					return false
				}
			}
		}
	}
	return true
}

// SaveToFile saves offers to a JSON file
func (s *OfferService) SaveToFile(filename string) error {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.saveToFileUnsafe(filename)
}

func (s *OfferService) saveToFileUnsafe(filename string) error {
	data, err := json.MarshalIndent(s.offers, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

// LoadFromFile loads offers from a JSON file
func (s *OfferService) LoadFromFile(filename string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var offers []models.Offer
	if err := json.Unmarshal(data, &offers); err != nil {
		return err
	}

	s.offers = offers
	fmt.Printf("Loaded %d offers from file\n", len(s.offers))
	return nil
}

// GetOffer returns a single offer by ID
func (s *OfferService) GetOffer(id string) (*models.Offer, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	for i := range s.offers {
		if s.offers[i].ID == id {
			return &s.offers[i], nil
		}
	}
	return nil, fmt.Errorf("offer not found")
}

// AddOffer adds a single offer
func (s *OfferService) AddOffer(offer *models.Offer) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Generate ID if not provided
	if offer.ID == "" {
		offer.ID = fmt.Sprintf("offer_%d", time.Now().Unix())
	}
	if offer.OlusturmaTarihi.IsZero() {
		offer.OlusturmaTarihi = time.Now()
	}

	s.offers = append(s.offers, *offer)
	return s.saveToFileUnsafe(s.filePath)
}

// UpdateOffer updates an existing offer
func (s *OfferService) UpdateOffer(id string, updated *models.Offer) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for i := range s.offers {
		if s.offers[i].ID == id {
			updated.ID = id
			updated.OlusturmaTarihi = s.offers[i].OlusturmaTarihi
			s.offers[i] = *updated
			return s.saveToFileUnsafe(s.filePath)
		}
	}
	return fmt.Errorf("offer not found")
}

// DeleteOffer removes an offer by ID
func (s *OfferService) DeleteOffer(id string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for i := range s.offers {
		if s.offers[i].ID == id {
			s.offers = append(s.offers[:i], s.offers[i+1:]...)
			return s.saveToFileUnsafe(s.filePath)
		}
	}
	return fmt.Errorf("offer not found")
}

// GetAllOffers returns all offers without filters
func (s *OfferService) GetAllOffers() []models.Offer {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.offers
}
