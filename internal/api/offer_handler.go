package api

import (
	"bytes"
	"fmt"
	"io"
	"leadtrackerpro/internal/models"
	"leadtrackerpro/internal/parsers"
	"leadtrackerpro/internal/services"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/go-chi/render"
)

type OfferHandler struct {
	offerService *services.OfferService
}

func NewOfferHandler(offerService *services.OfferService) *OfferHandler {
	return &OfferHandler{
		offerService: offerService,
	}
}

func (h *OfferHandler) ImportOffers(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(32 << 20)
	if err != nil {
		render.JSON(w, r, models.APIResponse{Success: false, Error: "Unable to parse form"})
		return
	}

	file, handler, err := r.FormFile("file")
	if err != nil {
		render.JSON(w, r, models.APIResponse{Success: false, Error: "Unable to get file"})
		return
	}
	defer file.Close()

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		render.JSON(w, r, models.APIResponse{Success: false, Error: "Error reading file"})
		return
	}
	fileReader := bytes.NewReader(fileBytes)

	ext := strings.ToLower(filepath.Ext(handler.Filename))
	var offers []models.Offer

	// Strategy:
	// 1. If .xlsx, try standard XML parser.
	// 2. If failure or not .xlsx, try Legacy XLS parser.
	// 3. If failure, try HTML parser (common for fake .xls).

	if ext == ".xlsx" {
		offers, err = parsers.ParseOfferExcelFile(fileReader)
	} else {
		// Set error to force fallback for non-xlsx
		err = fmt.Errorf("not an xlsx file")
	}

	// Fallback 1: Binary XLS (Legacy)
	if err != nil {
		fileReader.Seek(0, 0)
		offers, err = parsers.ParseOfferLegacyExcelFile(fileReader)
		if err != nil {
			fmt.Printf("Legacy XLS parser failed: %v\n", err)
		}
	}

	// Fallback 2: HTML Table (Fake XLS)
	if err != nil {
		fileReader.Seek(0, 0)
		offers, err = parsers.ParseOfferHTMLTableFile(fileReader)
		if err != nil {
			fmt.Printf("HTML parser failed: %v\n", err)
		}
	}

	if err != nil {
		render.JSON(w, r, models.APIResponse{Success: false, Error: "Parser Error: " + err.Error()})
		return
	}

	if err := h.offerService.AddOffers(offers); err != nil {
		render.JSON(w, r, models.APIResponse{Success: false, Error: "Save Error: " + err.Error()})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"imported_count": len(offers),
			"message":        "Offers imported successfully",
		},
	})
}

func (h *OfferHandler) GetOffers(w http.ResponseWriter, r *http.Request) {
	filters := make(map[string]interface{})

	if month := r.URL.Query().Get("month"); month != "" {
		filters["month"] = month // YYYY-MM
	}
	if project := r.URL.Query().Get("project"); project != "" {
		filters["project"] = project
	}

	offers, err := h.offerService.GetOffers(filters)
	if err != nil {
		render.JSON(w, r, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    offers,
	})
}

// GetAllOffers returns all offers without filters
func (h *OfferHandler) GetAllOffers(w http.ResponseWriter, r *http.Request) {
	offers := h.offerService.GetAllOffers()
	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    offers,
	})
}

// GetOffer returns a single offer by ID
func (h *OfferHandler) GetOffer(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.APIResponse{Success: false, Error: "ID is required"})
		return
	}

	offer, err := h.offerService.GetOffer(id)
	if err != nil {
		render.Status(r, http.StatusNotFound)
		render.JSON(w, r, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	render.JSON(w, r, models.APIResponse{Success: true, Data: offer})
}

// AddOffer creates a new offer
func (h *OfferHandler) AddOffer(w http.ResponseWriter, r *http.Request) {
	var offer models.Offer
	if err := render.DecodeJSON(r.Body, &offer); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.APIResponse{Success: false, Error: "Invalid JSON: " + err.Error()})
		return
	}

	if err := h.offerService.AddOffer(&offer); err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	render.Status(r, http.StatusCreated)
	render.JSON(w, r, models.APIResponse{Success: true, Data: offer})
}

// UpdateOffer updates an existing offer
func (h *OfferHandler) UpdateOffer(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.APIResponse{Success: false, Error: "ID is required"})
		return
	}

	var offer models.Offer
	if err := render.DecodeJSON(r.Body, &offer); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.APIResponse{Success: false, Error: "Invalid JSON: " + err.Error()})
		return
	}

	if err := h.offerService.UpdateOffer(id, &offer); err != nil {
		render.Status(r, http.StatusNotFound)
		render.JSON(w, r, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	render.JSON(w, r, models.APIResponse{Success: true, Data: offer})
}

// DeleteOffer deletes an offer
func (h *OfferHandler) DeleteOffer(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.APIResponse{Success: false, Error: "ID is required"})
		return
	}

	if err := h.offerService.DeleteOffer(id); err != nil {
		render.Status(r, http.StatusNotFound)
		render.JSON(w, r, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	render.Status(r, http.StatusNoContent)
	w.WriteHeader(http.StatusOK)
}
