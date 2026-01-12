package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	"leadtrackerpro/internal/models"
	"leadtrackerpro/internal/parsers"
	"leadtrackerpro/internal/services"

	"github.com/go-pdf/fpdf"
	"github.com/xuri/excelize/v2"
)

// ...existing code...

// GetNegativeReasonReport returns analytics for Dönüş Olumsuzluk Nedeni
func (h *LeadHandler) GetNegativeReasonReport(w http.ResponseWriter, r *http.Request) {
	filters := h.extractFilters(r)
	report, err := h.leadService.GetNegativeReasonReport(filters)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{"error": "Negatif neden raporu alınırken hata oluştu"})
		return
	}
	render.JSON(w, r, report)
}

// ImportVisits handles visit data import (supports both CSV and HTML/XLS formats)
func (h *LeadHandler) ImportVisits(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(32 << 20)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Unable to parse form: " + err.Error(),
		})
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Unable to get file from form: " + err.Error(),
		})
		return
	}
	defer file.Close()

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Error reading file: " + err.Error(),
		})
		return
	}
	fileReader := bytes.NewReader(fileBytes)

	var visits []models.Visit
	filename := strings.ToLower(header.Filename)

	// Try CSV first if it's a .csv file
	if strings.HasSuffix(filename, ".csv") {
		fmt.Printf("Attempting to parse as CSV: %s\n", header.Filename)
		visits, err = parsers.ParseVisitsCSVFile(fileReader)
		if err != nil {
			fmt.Printf("CSV parse error: %v\n", err)
			render.JSON(w, r, models.APIResponse{
				Success: false,
				Error:   "Failed to parse CSV file: " + err.Error(),
			})
			return
		}
	} else {
		// Try parsing as HTML/XML (common for .xls files)
		fmt.Printf("Attempting to parse as HTML/XLS: %s\n", header.Filename)
		visits, err = parsers.ParseVisitsHTMLFile(fileReader)
		if err != nil {
			fmt.Printf("HTML parse error: %v\n", err)
			render.JSON(w, r, models.APIResponse{
				Success: false,
				Error:   "Failed to parse visits file: " + err.Error(),
			})
			return
		}
	}
	
	if len(visits) == 0 {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "No visits found in file",
		})
		return
	}

	fmt.Printf("Parsed %d visits from %s\n", len(visits), header.Filename)

	if err := h.visitService.AddVisits(visits); err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Failed to save visits: " + err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"imported_count": len(visits),
			"message":        fmt.Sprintf("Successfully imported %d visits from %s", len(visits), header.Filename),
		},
	})
}

// LeadHandler handles HTTP requests for lead operations
type LeadHandler struct {
	leadService     *services.LeadService
	expenseService  *services.ExpenseService
	offerService    *services.OfferService
	overrideService *services.OverrideService
	visitService    *services.VisitService
}

// NewLeadHandler creates a new instance of LeadHandler
func NewLeadHandler(leadService *services.LeadService, expenseService *services.ExpenseService, offerService *services.OfferService, overrideService *services.OverrideService, visitService *services.VisitService) *LeadHandler {
	return &LeadHandler{
		leadService:     leadService,
		expenseService:  expenseService,
		offerService:    offerService,
		overrideService: overrideService,
		visitService:    visitService,
	}
}

// ... existing extractFilters ...

// GetOverrides returns all report overrides
func (h *LeadHandler) GetOverrides(w http.ResponseWriter, r *http.Request) {
	if h.overrideService == nil {
		render.JSON(w, r, models.APIResponse{Success: false, Error: "Override service not configured"})
		return
	}
	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    h.overrideService.GetOverrides(),
	})
}

// SaveOverride saves a manual override
func (h *LeadHandler) SaveOverride(w http.ResponseWriter, r *http.Request) {
	if h.overrideService == nil {
		render.JSON(w, r, models.APIResponse{Success: false, Error: "Override service not configured"})
		return
	}

	var payload struct {
		ReportType string      `json:"report_type"`
		RowKey     string      `json:"row_key"`
		ColKey     string      `json:"col_key"`
		Value      interface{} `json:"value"`
	}

	if err := render.DecodeJSON(r.Body, &payload); err != nil {
		render.JSON(w, r, models.APIResponse{Success: false, Error: "Invalid JSON: " + err.Error()})
		return
	}

	err := h.overrideService.SetOverride(payload.ReportType, payload.RowKey, payload.ColKey, payload.Value)
	if err != nil {
		render.JSON(w, r, models.APIResponse{Success: false, Error: "Failed to save: " + err.Error()})
		return
	}

	render.JSON(w, r, models.APIResponse{Success: true})
}
func (h *LeadHandler) extractFilters(r *http.Request) map[string]interface{} {
	filters := make(map[string]interface{})
	query := r.URL.Query()

	// Helper to join multiple values
	joinValues := func(key string) string {
		if values, ok := query[key]; ok && len(values) > 0 {
			return strings.Join(values, ",")
		}
		return ""
	}

	// Extract filter parameters
	if audience := query.Get("audience"); audience != "" {
		filters["audience"] = audience
	}
	if status := query.Get("status"); status != "" {
		filters["status"] = status
	}
	if project := joinValues("project"); project != "" {
		filters["project"] = project
	}
	if personnel := joinValues("personnel"); personnel != "" {
		filters["personnel"] = personnel
	}
	if platform := query.Get("platform"); platform != "" {
		filters["platform"] = platform
	}
	if source := joinValues("source"); source != "" {
		filters["source"] = source
	}
	if leadType := joinValues("lead_type"); leadType != "" {
		filters["lead_type"] = leadType
	}
	if dateFrom := query.Get("date_from"); dateFrom != "" {
		filters["date_from"] = dateFrom
	}
	if dateTo := query.Get("date_to"); dateTo != "" {
		filters["date_to"] = dateTo
	}
	if negativeReason := query.Get("negative_reason"); negativeReason != "" {
		filters["negative_reason"] = negativeReason
	}

	return filters
}

// ImportData handles CSV/Excel file import
func (h *LeadHandler) ImportData(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form (32MB max)
	err := r.ParseMultipartForm(32 << 20)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Unable to parse form: " + err.Error(),
		})
		return
	}

	file, handler, err := r.FormFile("file")
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Unable to get file from form: " + err.Error(),
		})
		return
	}
	defer file.Close()

	// Read file content into memory
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Error reading file: " + err.Error(),
		})
		return
	}
	fileReader := bytes.NewReader(fileBytes)

	// Parse file based on extension and content type
	var leads []models.Lead
	contentType := handler.Header.Get("Content-Type")
	ext := strings.ToLower(filepath.Ext(handler.Filename))

	switch {
	case contentType == "text/csv" || contentType == "application/csv" || ext == ".csv":
		leads, err = parsers.ParseCSVFile(fileReader)
	case contentType == "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" ||
		ext == ".xlsx":
		leads, err = parsers.ParseExcelFile(fileReader) // Standard XLSX

		// Fallback for "Fake" XLSX (HTML or Legacy XLS masquerading as .xlsx)
		if err != nil {
			fmt.Printf("Standard XLSX parsing failed for %s. Error: %v. Attempting fallbacks...\n", handler.Filename, err)
			fileReader.Seek(0, 0)

			// Try 1: HTML/XML Parser (Leads)
			if leadsHTML, errHTML := parsers.ParseHTMLTableFile(fileReader); errHTML == nil && len(leadsHTML) > 0 {
				leads = leadsHTML
				err = nil
				fmt.Printf("Successfully parsed as HTML/XML Lead file.\n")
			} else {
				// Try 2: Legacy XLS Parser (Leads)
				fileReader.Seek(0, 0)
				if leadsLegacy, errLegacy := parsers.ParseLegacyExcelFile(fileReader); errLegacy == nil && len(leadsLegacy) > 0 {
					leads = leadsLegacy
					err = nil
					fmt.Printf("Successfully parsed as Legacy XLS Lead file.\n")
				}
			}
		}

		// Fallback for "Offer" file (if it's not a Lead file but an Offer file)
		if err != nil {
			fileReader.Seek(0, 0)
			offers, errOffer := parsers.ParseOfferExcelFile(fileReader)
			if errOffer == nil && len(offers) > 0 {
				if h.offerService != nil {
					if errSave := h.offerService.AddOffers(offers); errSave == nil {
						render.JSON(w, r, models.APIResponse{
							Success: true,
							Data: map[string]interface{}{
								"imported_count": len(offers),
								"message":        fmt.Sprintf("Successfully imported %d offers (TEKLIF)", len(offers)),
							},
						})
						return
					}
				}
			}
		}

	case contentType == "application/vnd.ms-excel" ||
		ext == ".xls":
		// Try Legacy XLS first (Binary)
		leads, err = parsers.ParseLegacyExcelFile(fileReader)
		if err != nil {
			fmt.Printf("Legacy XLS parsing failed for %s. Error: %v. Attempting HTML fallback...\n", handler.Filename, err)

			// Try HTML/XML Parser (Common for 'fake' .xls)
			fileReader.Seek(0, 0)
			leadsHTML, errHTML := parsers.ParseHTMLTableFile(fileReader)
			if errHTML == nil && len(leadsHTML) > 0 {
				leads = leadsHTML
				err = nil
				fmt.Printf("Successfully parsed as HTML/XML Lead file.\n")
			} else {
				fmt.Printf("HTML parser also failed: %v\n", errHTML)

				// Optional: Try Offer Legacy/HTML parsing here if you want .xls to support Offers too
				// But user specifically asked for Offer logic on .xlsx fail previously.
				// We can add it here too for completeness.
				fileReader.Seek(0, 0)
				offers, errOffer := parsers.ParseOfferHTMLTableFile(fileReader)
				if errOffer == nil && len(offers) > 0 {
					if h.offerService != nil {
						if errSave := h.offerService.AddOffers(offers); errSave == nil {
							render.JSON(w, r, models.APIResponse{
								Success: true,
								Data: map[string]interface{}{
									"imported_count": len(offers),
									"message":        fmt.Sprintf("Successfully imported %d offers (TEKLIF) from .xls", len(offers)),
								},
							})
							return
						}
					}
				}
			}
		}
	default:
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   fmt.Sprintf("Unsupported file type: %s (%s)", contentType, ext),
		})
		return
	}

	// Import leads
	err = h.leadService.AddLeads(leads)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Error importing leads: " + err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Error:   "",
		Data: map[string]interface{}{
			"imported_count": len(leads),
			"message":        fmt.Sprintf("Successfully imported %d leads", len(leads)),
		},
	})
}

// GetAdvancedAudienceAnalysis returns comprehensive audience analysis with detailed breakdowns
func (h *LeadHandler) GetAdvancedAudienceAnalysis(w http.ResponseWriter, r *http.Request) {
	filters := h.extractFilters(r)

	analysis, err := h.leadService.GetAdvancedAudienceAnalysis(filters)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{"error": "İleri seviye hedef kitle analizi alınırken hata oluştu"})
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "İleri seviye hedef kitle analizi başarıyla alındı",
		"data":    analysis,
	}

	render.JSON(w, r, response)
}

// GetComprehensiveReport returns a complete analysis report
func (h *LeadHandler) GetComprehensiveReport(w http.ResponseWriter, r *http.Request) {
	filters := h.extractFilters(r)

	report, err := h.leadService.GetComprehensiveReport(filters)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{"error": "Kapsamlı rapor alınırken hata oluştu"})
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Kapsamlı rapor başarıyla alındı",
		"data":    report,
	}

	render.JSON(w, r, response)
}

// GetLeads returns paginated leads with optional filtering
func (h *LeadHandler) GetLeads(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// Parse filters
	filters := make(map[string]interface{})
	if project := r.URL.Query().Get("project"); project != "" {
		filters["project"] = project
	}
	if personnel := r.URL.Query().Get("personnel"); personnel != "" {
		filters["personnel"] = personnel
	}
	if source := r.URL.Query().Get("source"); source != "" {
		filters["source"] = source
	}
	if city := r.URL.Query().Get("city"); city != "" {
		filters["city"] = city
	}
	if dateFrom := r.URL.Query().Get("date_from"); dateFrom != "" {
		filters["date_from"] = dateFrom
	}
	if dateTo := r.URL.Query().Get("date_to"); dateTo != "" {
		filters["date_to"] = dateTo
	}

	leads, pagination, err := h.leadService.GetLeads(page, pageSize, filters)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    leads,
		Meta:    pagination,
	})
}

// GetLead returns a single lead by ID
func (h *LeadHandler) GetLead(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Invalid lead ID",
		})
		return
	}

	lead, err := h.leadService.GetLead(id)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    lead,
	})
}

// UpdateLead updates a lead
func (h *LeadHandler) UpdateLead(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Invalid lead ID",
		})
		return
	}

	var lead models.Lead
	if err := render.DecodeJSON(r.Body, &lead); err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Invalid JSON data: " + err.Error(),
		})
		return
	}

	err := h.leadService.UpdateLead(id, lead)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    map[string]string{"message": "Lead updated successfully"},
	})
}

// DeleteLead deletes a lead
func (h *LeadHandler) DeleteLead(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Invalid lead ID",
		})
		return
	}

	err := h.leadService.DeleteLead(id)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    map[string]string{"message": "Lead deleted successfully"},
	})
}

// DeleteAllLeads deletes all leads
func (h *LeadHandler) DeleteAllLeads(w http.ResponseWriter, r *http.Request) {
	err := h.leadService.DeleteAllLeads()
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    map[string]string{"message": "All leads deleted successfully"},
	})
}

// GetKPIStats returns KPI statistics
func (h *LeadHandler) GetKPIStats(w http.ResponseWriter, r *http.Request) {
	filters := h.parseFiltersFromQuery(r)

	stats, err := h.leadService.GetKPIStats(filters)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    stats,
	})
}

// GetTimeSeriesData returns time series data for charts
func (h *LeadHandler) GetTimeSeriesData(w http.ResponseWriter, r *http.Request) {
	// This would require more complex aggregation logic
	// For now, return a placeholder response
	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    []models.TimeSeriesData{},
	})
}

// GetStatusAnalysis returns status breakdown analysis
func (h *LeadHandler) GetStatusAnalysis(w http.ResponseWriter, r *http.Request) {
	filters := h.parseFiltersFromQuery(r)

	analysis, err := h.leadService.GetStatusAnalysis(filters)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    analysis,
	})
}

// GetAudienceAnalysis returns audience analysis grouped by InfoFormGelisYeri2
func (h *LeadHandler) GetAudienceAnalysis(w http.ResponseWriter, r *http.Request) {
	filters := h.parseFiltersFromQuery(r)

	analysis, err := h.leadService.GetAudienceAnalysis(filters)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    analysis,
	})
}

// GetPersonnelAnalysis returns personnel performance analysis
func (h *LeadHandler) GetPersonnelAnalysis(w http.ResponseWriter, r *http.Request) {
	filters := h.parseFiltersFromQuery(r)

	analysis, err := h.leadService.GetPersonnelAnalysis(filters)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    analysis,
	})
}

// GetSalesPersonReport returns detailed sales person performance report
func (h *LeadHandler) GetSalesPersonReport(w http.ResponseWriter, r *http.Request) {
	filters := h.parseFiltersFromQuery(r)

	reports, err := h.leadService.GetSalesPersonReport(filters)
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    reports,
	})
}

// GetFilterOptions returns available filter options
func (h *LeadHandler) GetFilterOptions(w http.ResponseWriter, r *http.Request) {
	options, err := h.leadService.GetFilterOptions()
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    options,
	})
}

// ExportToExcel exports data to Excel format using excelize
func (h *LeadHandler) ExportToExcel(w http.ResponseWriter, r *http.Request) {
	filters := h.parseFiltersFromQuery(r)

	// 1. Get Summary Data (Personnel Report)
	personnelReports, err := h.leadService.GetSalesPersonReport(filters)
	if err != nil {
		render.JSON(w, r, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	// 2. Get Raw Leads
	leads, _, err := h.leadService.GetLeads(1, 100000, filters)
	if err != nil {
		render.JSON(w, r, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	f := excelize.NewFile()

	// --- SHEET 1: SUMMARY ---
	summarySheet := "Summary"
	index, _ := f.NewSheet(summarySheet)
	f.SetActiveSheet(index)
	f.DeleteSheet("Sheet1") // Remove default sheet

	// Collect all unique statuses for dynamic columns
	statusSet := make(map[string]bool)
	for _, p := range personnelReports {
		for s := range p.StatusBreakdown {
			statusSet[s] = true
		}
	}
	var statuses []string
	for s := range statusSet {
		if s != "" {
			statuses = append(statuses, s)
		}
	}
	sort.Strings(statuses)

	// Summary Headers
	sumHeaders := []string{"Personel", "Toplam Lead"}
	sumHeaders = append(sumHeaders, statuses...)

	// Style for summary headers
	sumStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "#FFFFFF", Family: "Arial", Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#4F81BD"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    []excelize.Border{{Type: "left", Color: "000000", Style: 1}, {Type: "top", Color: "000000", Style: 1}, {Type: "bottom", Color: "000000", Style: 1}, {Type: "right", Color: "000000", Style: 1}},
	})

	for i, header := range sumHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(summarySheet, cell, header)
		f.SetCellStyle(summarySheet, cell, cell, sumStyle)
	}

	// Write Summary Data
	for i, p := range personnelReports {
		row := i + 2
		f.SetCellValue(summarySheet, fmt.Sprintf("A%d", row), p.PersonelAdi)
		f.SetCellValue(summarySheet, fmt.Sprintf("B%d", row), p.TotalLeads)
		for j, s := range statuses {
			count := p.StatusBreakdown[s]
			colLetter, _ := excelize.ColumnNumberToName(j + 3) // A=1, B=2, so starts at C=3
			f.SetCellValue(summarySheet, fmt.Sprintf("%s%d", colLetter, row), count)
		}
	}

	// Auto-fit summary columns (approximate)
	f.SetColWidth(summarySheet, "A", "A", 25)
	f.SetColWidth(summarySheet, "B", "Z", 15)

	// --- SHEET 2: DETAILS ---
	detailsSheet := "Details"
	f.NewSheet(detailsSheet)

	// Detail Headers
	headers := []string{
		"ID", "Müşteri Adı", "Proje", "Durum", "İlk Kaynak", "Talep Kaynağı",
		"Atanan Personel", "Tarih", "Notlar", "Satılık/Kiralık", "Satın Alma Amacı",
	}

	// Set headers
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(detailsSheet, cell, header)
		f.SetCellStyle(detailsSheet, cell, cell, sumStyle) // Reuse style
	}

	// Set column widths
	f.SetColWidth(detailsSheet, "A", "A", 10)
	f.SetColWidth(detailsSheet, "B", "B", 25)
	f.SetColWidth(detailsSheet, "C", "C", 20)
	f.SetColWidth(detailsSheet, "D", "D", 15)
	f.SetColWidth(detailsSheet, "E", "E", 15)
	f.SetColWidth(detailsSheet, "F", "F", 15)
	f.SetColWidth(detailsSheet, "G", "G", 20)
	f.SetColWidth(detailsSheet, "H", "H", 18)
	f.SetColWidth(detailsSheet, "I", "I", 40)
	f.SetColWidth(detailsSheet, "J", "J", 15)
	f.SetColWidth(detailsSheet, "K", "K", 25)

	// Write Deduplicated Data
	seenIDs := make(map[string]bool)
	row := 2
	for _, lead := range leads {
		if seenIDs[lead.MusteriID] {
			continue // Skip duplicate
		}
		seenIDs[lead.MusteriID] = true

		f.SetCellValue(detailsSheet, fmt.Sprintf("A%d", row), lead.MusteriID)
		f.SetCellValue(detailsSheet, fmt.Sprintf("B%d", row), lead.MusteriAdiSoyadi)
		f.SetCellValue(detailsSheet, fmt.Sprintf("C%d", row), lead.ProjeAdi)
		f.SetCellValue(detailsSheet, fmt.Sprintf("D%d", row), lead.GenerateStatus())
		f.SetCellValue(detailsSheet, fmt.Sprintf("E%d", row), lead.IlkMusteriKaynagi)
		f.SetCellValue(detailsSheet, fmt.Sprintf("F%d", row), lead.TalepMusteriKaynagi)
		f.SetCellValue(detailsSheet, fmt.Sprintf("G%d", row), lead.AtananPersonel)
		f.SetCellValue(detailsSheet, fmt.Sprintf("H%d", row), lead.OlusturmaTarihi.Format("2006-01-02 15:04"))

		notes := lead.WebFormNotu
		if lead.SonGorusmeNotu != "" {
			if notes != "" {
				notes += " | "
			}
			notes += "Son Görüşme: " + lead.SonGorusmeNotu
		}
		f.SetCellValue(detailsSheet, fmt.Sprintf("I%d", row), notes)
		f.SetCellValue(detailsSheet, fmt.Sprintf("J%d", row), lead.SatilikKiralik)
		f.SetCellValue(detailsSheet, fmt.Sprintf("K%d", row), lead.SatinAlmaAmaci)

		row++
	}

	// Set response headers
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=LeadReport_%s.xlsx", time.Now().Format("20060102_1504")))

	if err := f.Write(w); err != nil {
		render.JSON(w, r, models.APIResponse{Success: false, Error: "Excel generation failed"})
	}
}

// tr converts Turkish characters to Latin equivalents for PDF safe rendering
func tr(s string) string {
	s = strings.ReplaceAll(s, "ğ", "g")
	s = strings.ReplaceAll(s, "Ğ", "G")
	s = strings.ReplaceAll(s, "ü", "u")
	s = strings.ReplaceAll(s, "Ü", "U")
	s = strings.ReplaceAll(s, "ş", "s")
	s = strings.ReplaceAll(s, "Ş", "S")
	s = strings.ReplaceAll(s, "ı", "i")
	s = strings.ReplaceAll(s, "İ", "I")
	s = strings.ReplaceAll(s, "ö", "o")
	s = strings.ReplaceAll(s, "Ö", "O")
	s = strings.ReplaceAll(s, "ç", "c")
	s = strings.ReplaceAll(s, "Ç", "C")
	return s
}

// ExportToPDF exports data to PDF format
func (h *LeadHandler) ExportToPDF(w http.ResponseWriter, r *http.Request) {
	filters := h.parseFiltersFromQuery(r)

	// 1. Get Summary Data
	personnelReports, err := h.leadService.GetSalesPersonReport(filters)
	if err != nil {
		render.JSON(w, r, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	// 2. Get Raw Leads
	leads, _, err := h.leadService.GetLeads(1, 100000, filters)
	if err != nil {
		render.JSON(w, r, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetFont("Arial", "", 10)

	// --- Page 1: SUMMARY ---
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(0, 10, "LeadTrackerPro - Sales Performance Summary")
	pdf.Ln(12)

	// Collect unique statuses
	statusSet := make(map[string]bool)
	for _, p := range personnelReports {
		for s := range p.StatusBreakdown {
			statusSet[s] = true
		}
	}
	var statuses []string
	for s := range statusSet {
		if s != "" {
			statuses = append(statuses, s)
		}
	}
	sort.Strings(statuses)

	// For PDF, we can't show too many columns. Show Top 5 + Total.
	// Or dynamically sizes. Let's keep it simple: Person | Total | [Statuses...]

	// Headers for Summary
	pdf.SetFont("Arial", "B", 9)
	pdf.SetFillColor(240, 240, 240)

	// Determine column widths
	// Page width A4 Landscape approx 297mm - 20mm margin = 277mm
	colPerson := 40.0
	colTotal := 20.0
	remWidth := 277.0 - colPerson - colTotal
	colStatus := remWidth / float64(len(statuses))
	if colStatus < 15.0 {
		colStatus = 15.0
	} // Min width

	pdf.CellFormat(colPerson, 8, "Personel", "1", 0, "", true, 0, "")
	pdf.CellFormat(colTotal, 8, "Total", "1", 0, "", true, 0, "")
	for _, s := range statuses {
		pdf.CellFormat(colStatus, 8, tr(s), "1", 0, "", true, 0, "")
	}
	pdf.Ln(-1)

	// Data for Summary
	pdf.SetFont("Arial", "", 9)
	for _, p := range personnelReports {
		pdf.CellFormat(colPerson, 8, tr(p.PersonelAdi), "1", 0, "", false, 0, "")
		pdf.CellFormat(colTotal, 8, fmt.Sprintf("%d", p.TotalLeads), "1", 0, "", false, 0, "")
		for _, s := range statuses {
			pdf.CellFormat(colStatus, 8, fmt.Sprintf("%d", p.StatusBreakdown[s]), "1", 0, "", false, 0, "")
		}
		pdf.Ln(-1)
	}

	// --- Page 2+: DETAILS ---
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(0, 10, "LeadTrackerPro - Lead Details")
	pdf.Ln(12)

	// Table Header for Details
	pdf.SetFont("Arial", "B", 9)
	pdf.SetFillColor(240, 240, 240)
	pdf.CellFormat(30, 8, "Musteri Adi", "1", 0, "", true, 0, "")
	pdf.CellFormat(30, 8, "Proje", "1", 0, "", true, 0, "")
	pdf.CellFormat(20, 8, "Durum", "1", 0, "", true, 0, "")
	pdf.CellFormat(25, 8, "Kaynak", "1", 0, "", true, 0, "")
	pdf.CellFormat(30, 8, "Personel", "1", 0, "", true, 0, "")
	pdf.CellFormat(25, 8, "Tarih", "1", 0, "", true, 0, "")
	pdf.CellFormat(90, 8, "Notlar", "1", 0, "", true, 0, "")
	pdf.Ln(-1)

	pdf.SetFont("Arial", "", 8)

	seenIDs := make(map[string]bool)
	for _, lead := range leads {
		if seenIDs[lead.MusteriID] {
			continue
		}
		seenIDs[lead.MusteriID] = true

		// Calculate max height for row (based on notes)
		notes := tr(lead.WebFormNotu)
		if lead.SonGorusmeNotu != "" {
			if notes != "" {
				notes += " | "
			}
			notes += "Son: " + tr(lead.SonGorusmeNotu)
		}
		if len(notes) > 120 {
			notes = notes[:117] + "..."
		}

		pdf.CellFormat(30, 8, tr(lead.MusteriAdiSoyadi), "1", 0, "", false, 0, "")
		pdf.CellFormat(30, 8, tr(lead.ProjeAdi), "1", 0, "", false, 0, "")
		pdf.CellFormat(20, 8, tr(lead.GenerateStatus()), "1", 0, "", false, 0, "")
		pdf.CellFormat(25, 8, tr(lead.IlkMusteriKaynagi), "1", 0, "", false, 0, "")
		pdf.CellFormat(30, 8, tr(lead.AtananPersonel), "1", 0, "", false, 0, "")
		pdf.CellFormat(25, 8, lead.OlusturmaTarihi.Format("06-01-02 15:04"), "1", 0, "", false, 0, "")
		pdf.CellFormat(90, 8, notes, "1", 0, "", false, 0, "")
		pdf.Ln(-1)
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=LeadReport_%s.pdf", time.Now().Format("20060102_1504")))

	err = pdf.Output(w)
	if err != nil {
		fmt.Printf("PDF generation error: %v\n", err)
	}
}

// Helper method to parse filters from query parameters
// CreateLead creates a new lead
func (h *LeadHandler) CreateLead(w http.ResponseWriter, r *http.Request) {
	var lead models.Lead
	if err := json.NewDecoder(r.Body).Decode(&lead); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Invalid JSON data: " + err.Error(),
		})
		return
	}

	// Validate required fields
	if lead.MusteriAdiSoyadi == "" {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Müşteri Adı Soyadı is required",
		})
		return
	}

	if lead.MusteriAdiSoyadi == "" {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Müşteri adı soyadı is required",
		})
		return
	}

	// Set creation time
	lead.OlusturmaTarihi = time.Now()
	lead.GuncellenmeTarihi = time.Now()

	// Add the lead
	if err := h.leadService.AddLead(&lead); err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Failed to create lead: " + err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    lead,
	})
}

// ExportToCSV exports leads to CSV format
func (h *LeadHandler) ExportToCSV(w http.ResponseWriter, r *http.Request) {
	filters := h.parseFiltersFromQuery(r)
	leads := h.leadService.GetFilteredLeads(filters, 0, 0)

	// Set CSV headers
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=leads.csv")

	// Write CSV header
	csvHeader := "ID,Müşteri Adı Soyadı,Geri Dönüş Yapıldı,İlk Kaynak,Hedef Kitle,Atanan Personel,Oluşturma Tarihi\n"
	w.Write([]byte(csvHeader))

	// Write data rows
	for _, lead := range leads {
		row := fmt.Sprintf("%s,%s,%s,%s,%s,%s,%s\n",
			lead.MusteriID,
			lead.MusteriAdiSoyadi,
			lead.GeriDonusYapildiMi,
			lead.IlkMusteriKaynagi,
			lead.InfoFormGelisYeri2,
			lead.AtananPersonel,
			lead.OlusturmaTarihi.Format("2006-01-02 15:04:05"),
		)
		w.Write([]byte(row))
	}
}

// DownloadCSVTemplate downloads CSV template file
func (h *LeadHandler) DownloadCSVTemplate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=lead_template.csv")

	template := `ad_soyad,telefon,email,durum,info_form_gelis_yeri_2,personel_adi,sehir,notlar
John Doe,+90 555 123 4567,john@example.com,yeni,website,Ahmet Yılmaz,İstanbul,Örnek not
Jane Smith,+90 555 987 6543,jane@example.com,arama,facebook,Ayşe Kaya,Ankara,Başka bir not`

	w.Write([]byte(template))
}

// DownloadExcelTemplate downloads Excel template file
func (h *LeadHandler) DownloadExcelTemplate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=lead_template.xlsx")

	// For now, return CSV content with Excel header
	// In a real implementation, you would use a library like excelize
	template := `ad_soyad,telefon,email,durum,info_form_gelis_yeri_2,personel_adi,sehir,notlar
John Doe,+90 555 123 4567,john@example.com,yeni,website,Ahmet Yılmaz,İstanbul,Örnek not
Jane Smith,+90 555 987 6543,jane@example.com,arama,facebook,Ayşe Kaya,Ankara,Başka bir not`

	w.Write([]byte(template))
}

func (h *LeadHandler) parseFiltersFromQuery(r *http.Request) map[string]interface{} {
	filters := make(map[string]interface{})

	if project := r.URL.Query().Get("project"); project != "" {
		filters["project"] = project
	}
	if personnel := r.URL.Query().Get("personnel"); personnel != "" {
		filters["personnel"] = personnel
	}
	if source := r.URL.Query().Get("source"); source != "" {
		filters["source"] = source
	}
	if city := r.URL.Query().Get("city"); city != "" {
		filters["city"] = city
	}
	if dateFrom := r.URL.Query().Get("date_from"); dateFrom != "" {
		filters["date_from"] = dateFrom
	}
	if dateTo := r.URL.Query().Get("date_to"); dateTo != "" {
		filters["date_to"] = dateTo
	}

	return filters
}

// LoadSampleData loads sample CSV data into the system
func (h *LeadHandler) LoadSampleData(w http.ResponseWriter, r *http.Request) {
	// Open sample CSV file
	file, err := os.Open("sample_leads.csv")
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Sample data file not found: " + err.Error(),
		})
		return
	}
	defer file.Close()

	// Parse CSV
	leads, err := parsers.ParseCSVFile(file)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Failed to parse sample data: " + err.Error(),
		})
		return
	}

	// Import leads
	var successCount, failCount int
	for _, lead := range leads {
		if err := h.leadService.AddLead(&lead); err != nil {
			failCount++
		} else {
			successCount++
		}
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"total":      len(leads),
			"successful": successCount,
			"failed":     failCount,
		},
	})
}

// LoadRealSampleData loads real JSON sample data with proper Excel structure
func (h *LeadHandler) LoadRealSampleData(w http.ResponseWriter, r *http.Request) {
	// Open real sample JSON file
	file, err := os.Open("data/real_leads.json")
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Real sample data file not found: " + err.Error(),
		})
		return
	}
	defer file.Close()

	// Parse JSON
	var leads []models.Lead
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&leads); err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Failed to parse real sample data: " + err.Error(),
		})
		return
	}

	// Clear existing data and import leads
	h.leadService.ClearAllLeads() // Add this method to service
	var successCount, failCount int
	for _, lead := range leads {
		if err := h.leadService.AddLead(&lead); err != nil {
			failCount++
		} else {
			successCount++
		}
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"total":         len(leads),
			"successful":    successCount,
			"failed":        failCount,
			"message":       "Real sample data loaded with proper Excel structure and status values",
			"status_counts": getStatusCounts(leads),
		},
	})
}

func getStatusCounts(leads []models.Lead) map[string]int {
	counts := make(map[string]int)
	for _, lead := range leads {
		status := lead.GenerateStatus()
		counts[status]++
	}
	return counts
}

// GetCampaignAnalytics returns comprehensive campaign analytics data
func (h *LeadHandler) GetCampaignAnalytics(w http.ResponseWriter, r *http.Request) {
	filters := h.extractFilters(r)

	analytics, err := h.leadService.GetCampaignAnalytics(filters)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Kampanya analizi alınırken hata oluştu: " + err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    analytics,
	})
}

// GetCampaignVolume returns campaign analytics sorted by absolute success count (not percentage)
func (h *LeadHandler) GetCampaignVolume(w http.ResponseWriter, r *http.Request) {
	filters := h.extractFilters(r)

	// Extract expense filters from the same date range
	expenseFilters := make(map[string]string)
	if dateFrom, ok := filters["date_from"].(string); ok && dateFrom != "" {
		expenseFilters["date_from"] = dateFrom
	}
	if dateTo, ok := filters["date_to"].(string); ok && dateTo != "" {
		expenseFilters["date_to"] = dateTo
	}

	// Get expenses for the selected time period
	expenses, _ := h.expenseService.GetExpenses(expenseFilters)

	analytics, err := h.leadService.GetCampaignVolume(filters, expenses)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Kampanya hacim analizi alınırken hata oluştu: " + err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    analytics,
	})
}

// GetSummaryMetrics returns summary metrics for the reports page
func (h *LeadHandler) GetSummaryMetrics(w http.ResponseWriter, r *http.Request) {
	leads, _ := h.leadService.GetAllLeads()

	// Count unique personnel and projects
	personnelMap := make(map[string]bool)
	projectMap := make(map[string]bool)
	conversions := 0

	for _, lead := range leads {
		if lead.AtananPersonel != "" {
			personnelMap[lead.AtananPersonel] = true
		}
		if lead.ProjeAdi != "" {
			projectMap[lead.ProjeAdi] = true
		}

		// Count conversions (RANDEVU status)
		if lead.GenerateStatus() == "RANDEVU" {
			conversions++
		}
	}

	conversionRate := 0.0
	if len(leads) > 0 {
		conversionRate = float64(conversions) / float64(len(leads)) * 100
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"total_leads":     len(leads),
			"total_personel":  len(personnelMap),
			"total_projects":  len(projectMap),
			"conversion_rate": conversionRate,
		},
	})
}

// GetSalesPersonelReport returns sales personnel breakdown by status
func (h *LeadHandler) GetSalesPersonelReport(w http.ResponseWriter, r *http.Request) {
	// Parse filter query parameters directly (support comma-separated lists)
	q := r.URL.Query()
	personnelFilter := q.Get("personnel")
	projectFilter := q.Get("project")
	leadTypeFilter := q.Get("lead_type")
	sourceFilter := q.Get("source")
	dateFromStr := q.Get("date_from")
	dateToStr := q.Get("date_to")

	splitAndTrim := func(s string) []string {
		if s == "" {
			return nil
		}
		parts := strings.Split(s, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			t := strings.TrimSpace(p)
			if t != "" {
				out = append(out, strings.ToLower(t))
			}
		}
		return out
	}

	personnelFilters := splitAndTrim(personnelFilter)
	projectFilters := splitAndTrim(projectFilter)
	leadTypeFilters := splitAndTrim(leadTypeFilter)
	sourceFilters := splitAndTrim(sourceFilter)

	var startDate *time.Time
	var endDate *time.Time
	if dateFromStr != "" {
		if d, err := time.Parse("2006-01-02", dateFromStr); err == nil {
			startDate = &d
		}
	}
	if dateToStr != "" {
		if d, err := time.Parse("2006-01-02", dateToStr); err == nil {
			endDate = &d
		}
	}

	// Fetch all leads and apply filters in-memory (small dataset)
	leads, _ := h.leadService.GetAllLeads()

	// Helper to check if a value matches any of the filters (case-insensitive)
	matchesAny := func(value string, filters []string) bool {
		if len(filters) == 0 {
			return true
		}
		lower := strings.ToLower(strings.TrimSpace(value))
		for _, f := range filters {
			if f == lower {
				return true
			}
		}
		return false
	}

	// First pass: collect all unique statuses and group by personnel
	allStatuses := make(map[string]bool)
	personnelStats := make(map[string]map[string]int)

	// Get visit counts from visit service (separate from leads)
	// Pass project filter to get project-specific visit counts
	projectFilterForVisits := ""
	if len(projectFilters) > 0 {
		projectFilterForVisits = projectFilters[0] // Use first project filter
	}
	fmt.Printf("GetSalesPersonelReport: projectFilters=%v, projectFilterForVisits='%s'\n", projectFilters, projectFilterForVisits)
	personnelVisits := h.visitService.GetVisitCounts(dateFromStr, dateToStr, projectFilterForVisits)
	fmt.Printf("GetVisitCounts returned %d personnel\n", len(personnelVisits))

	for _, lead := range leads {
		// Date filtering based on TalepGelisTarihi (DD.MM.YYYY in source)
		if startDate != nil || endDate != nil {
			lg := strings.TrimSpace(lead.TalepGelisTarihi)
			if lg == "" {
				// if no date on lead and filter specified, skip it
				continue
			}
			if parsed, err := time.Parse("02.01.2006", lg); err == nil {
				if startDate != nil && parsed.Before(*startDate) {
					continue
				}
				if endDate != nil && parsed.After(*endDate) {
					continue
				}
			} else {
				// If we cannot parse the lead date, skip when date filter is applied
				continue
			}
		}

		// Personnel filter
		personelName := lead.AtananPersonel
		if personelName == "" {
			personelName = "Atanmamış"
		}
		if !matchesAny(personelName, personnelFilters) {
			continue
		}

		// Project filter
		if !matchesAny(lead.ProjeAdi, projectFilters) {
			continue
		}

		// Lead type filter (Satılık / Kiralık)
		if !matchesAny(lead.SatilikKiralik, leadTypeFilters) {
			continue
		}

		// Source filter (İlk Müşteri Kaynağı)
		if !matchesAny(lead.IlkMusteriKaynagi, sourceFilters) {
			continue
		}

		if personnelStats[personelName] == nil {
			personnelStats[personelName] = make(map[string]int)
		}

		status := strings.TrimSpace(lead.GenerateStatus())
		if status == "" {
			status = "Aranmadı"
		}

		allStatuses[status] = true
		personnelStats[personelName][status]++
		personnelStats[personelName]["total"]++
	}

	// Convert statuses to sorted list
	var statusList []string
	for s := range allStatuses {
		statusList = append(statusList, s)
	}
	sort.Strings(statusList)

	// Build response
	var result []map[string]interface{}
	for personel, stats := range personnelStats {
		personelData := map[string]interface{}{
			"personel_adi": personel,
			"total_leads":  stats["total"],
			"visits":       personnelVisits[personel], // Add visit count
			"status":       make(map[string]int),
		}

		statusMap := make(map[string]int)
		for _, status := range statusList {
			statusMap[status] = stats[status]
		}
		personelData["status"] = statusMap

		result = append(result, personelData)
	}

	// Sort personnel by total descending
	sort.Slice(result, func(i, j int) bool {
		ri := result[i]["total_leads"].(int)
		rj := result[j]["total_leads"].(int)
		return ri > rj
	})

	response := models.APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"personnel": result,
			"statuses":  statusList,
		},
	}

	render.JSON(w, r, response)
}

// GetProjectPerformanceReport returns project breakdown by status
func (h *LeadHandler) GetProjectPerformanceReport(w http.ResponseWriter, r *http.Request) {
	leads, _ := h.leadService.GetAllLeads()

	// Group leads by project
	projectStats := make(map[string]map[string]int)

	for _, lead := range leads {
		project := lead.ProjeAdi
		if project == "" {
			project = "Belirtilmemiş"
		}

		if projectStats[project] == nil {
			projectStats[project] = make(map[string]int)
		}

		status := lead.GenerateStatus()
		projectStats[project][status]++
		projectStats[project]["total"]++
	}

	// Convert to response format
	var result []map[string]interface{}
	for project, stats := range projectStats {
		result = append(result, map[string]interface{}{
			"proje_adi":      project,
			"total_leads":    stats["total"],
			"takip_edilecek": stats["Takip Edilecek"],
			"ulasilamiyor":   stats["Ulaşılamıyor"],
			"olumsuz":        stats["Olumsuz"],
			"randevu":        stats["RANDEVU"],
		})
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    result,
	})
}

// GetLeadSourceAnalysisReport returns lead source analysis
func (h *LeadHandler) GetLeadSourceAnalysisReport(w http.ResponseWriter, r *http.Request) {
	leads, _ := h.leadService.GetAllLeads()

	// Group leads by source
	sourceStats := make(map[string]map[string]int)

	for _, lead := range leads {
		source := lead.IlkMusteriKaynagi
		if source == "" {
			source = "Belirtilmemiş"
		}

		if sourceStats[source] == nil {
			sourceStats[source] = make(map[string]int)
		}

		status := lead.GenerateStatus()
		sourceStats[source][status]++
		sourceStats[source]["total"]++

		// Count conversions and following
		if status == "RANDEVU" {
			sourceStats[source]["conversions"]++
		}
		if status == "Takip Edilecek" {
			sourceStats[source]["following"]++
		}
	}

	// Convert to response format
	var result []map[string]interface{}
	for source, stats := range sourceStats {
		result = append(result, map[string]interface{}{
			"source":      source,
			"total_leads": stats["total"],
			"conversions": stats["conversions"],
			"following":   stats["following"],
		})
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    result,
	})
}

// GetDailyActivityReport returns daily activity breakdown
func (h *LeadHandler) GetDailyActivityReport(w http.ResponseWriter, r *http.Request) {
	leads, _ := h.leadService.GetAllLeads()

	// Group leads by creation date (last 7 days)
	dailyStats := make(map[string]map[string]int)

	// Initialize last 7 days
	for i := 6; i >= 0; i-- {
		date := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		dailyStats[date] = make(map[string]int)
	}

	for _, lead := range leads {
		date := lead.OlusturmaTarihi.Format("2006-01-02")
		if _, exists := dailyStats[date]; exists {
			status := lead.GenerateStatus()
			dailyStats[date]["new_leads"]++

			// Count as "called" if status is not empty
			if status != "Belirtilmemiş" && status != "" {
				dailyStats[date]["called"]++
			}

			if status == "RANDEVU" {
				dailyStats[date]["appointments"]++
			}
			if status == "Olumsuz" {
				dailyStats[date]["negative"]++
			}
		}
	}

	// Convert to response format
	var result []map[string]interface{}
	for date, stats := range dailyStats {
		parsedDate, _ := time.Parse("2006-01-02", date)
		result = append(result, map[string]interface{}{
			"date":         parsedDate.Format("02.01.2006"),
			"new_leads":    stats["new_leads"],
			"called":       stats["called"],
			"appointments": stats["appointments"],
			"negative":     stats["negative"],
		})
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    result,
	})
}

// GetResponseTimeReport returns response time analysis by personnel
func (h *LeadHandler) GetResponseTimeReport(w http.ResponseWriter, r *http.Request) {
	leads, _ := h.leadService.GetAllLeads()

	// Group by personnel and calculate response times
	personnelResponseTimes := make(map[string][]float64)

	for _, lead := range leads {
		personel := lead.AtananPersonel
		if personel == "" {
			personel = "Atanmamış"
		}

		// Simulate response time based on lead creation and status
		// In real implementation, you'd calculate actual response time from lead timestamps
		responseTime := 2.0 + (float64(len(lead.MusteriID)) * 0.1) // Mock calculation
		if lead.GenerateStatus() != "Belirtilmemiş" {
			responseTime += 4.0 // Add time for actual response
		}

		if personnelResponseTimes[personel] == nil {
			personnelResponseTimes[personel] = []float64{}
		}
		personnelResponseTimes[personel] = append(personnelResponseTimes[personel], responseTime)
	}

	// Calculate statistics
	var result []map[string]interface{}
	for personel, times := range personnelResponseTimes {
		if len(times) == 0 {
			continue
		}

		// Calculate average, min, max
		var sum, min, max float64
		min = times[0]
		max = times[0]

		for _, time := range times {
			sum += time
			if time < min {
				min = time
			}
			if time > max {
				max = time
			}
		}

		avg := sum / float64(len(times))

		result = append(result, map[string]interface{}{
			"personel":  personel,
			"avg_hours": avg,
			"fastest":   min,
			"slowest":   max,
		})
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    result,
	})
}

// GetAllLeads returns all leads with optional filtering and pagination
func (h *LeadHandler) GetAllLeads(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")
	
	// Support both parameter formats for backward compatibility
	startDate := r.URL.Query().Get("start_date")
	if startDate == "" {
		startDate = r.URL.Query().Get("date_from")
	}
	
	endDate := r.URL.Query().Get("end_date")
	if endDate == "" {
		endDate = r.URL.Query().Get("date_to")
	}

	// Set defaults
	limit := 50 // Default limit
	offset := 0

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil {
			offset = o
		}
	}

	// Get all leads from service
	leads, err := h.leadService.GetAllLeads()
	if err != nil {
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   fmt.Sprintf("Failed to get leads: %v", err),
		})
		return
	}

	fmt.Printf("[GetAllLeads] Total leads in DB: %d, Filtering with date_from=%s, date_to=%s\n", len(leads), startDate, endDate)

	// Filter by date if provided
	var filteredLeads []models.Lead
	for _, lead := range leads {
		// Parse the date field (Talep Geliş Tarihi is in DD.MM.YYYY format)
		if startDate != "" || endDate != "" {
			leadDate := lead.TalepGelisTarihi
			if leadDate != "" {
				// Parse the Turkish date format DD.MM.YYYY
				if parsedDate, err := time.Parse("02.01.2006", leadDate); err == nil {
					// Check start date
					if startDate != "" {
						if startParsed, err := time.Parse("2006-01-02", startDate); err == nil {
							if parsedDate.Before(startParsed) {
								continue
							}
						}
					}

					// Check end date
					if endDate != "" {
						if endParsed, err := time.Parse("2006-01-02", endDate); err == nil {
							if parsedDate.After(endParsed) {
								continue
							}
						}
					}
				}
			}
		}

		filteredLeads = append(filteredLeads, lead)
	}

	fmt.Printf("[GetAllLeads] After filtering: %d leads\n", len(filteredLeads))

	// Apply pagination
	total := len(filteredLeads)
	start := offset
	end := offset + limit

	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	paginatedLeads := make([]models.Lead, 0)
	if start < end {
		paginatedLeads = filteredLeads[start:end]
	}

	// Return response with pagination info
	response := map[string]interface{}{
		"leads": paginatedLeads,
		"pagination": map[string]interface{}{
			"total":    total,
			"limit":    limit,
			"offset":   offset,
			"has_more": end < total,
		},
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    response,
	})
}

// GetPurchasePurposeReport returns purchase purpose analysis
func (h *LeadHandler) GetPurchasePurposeReport(w http.ResponseWriter, r *http.Request) {
	filters := h.extractFilters(r)

	report, err := h.leadService.GetPurchasePurposeReport(filters)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.APIResponse{
			Success: false,
			Error:   "Kullanım Amacı Talepleri raporu alınırken hata oluştu: " + err.Error(),
		})
		return
	}

	render.JSON(w, r, models.APIResponse{
		Success: true,
		Data:    report,
	})
}

// GetManualSales returns manually entered sales data
func (h *LeadHandler) GetManualSales(w http.ResponseWriter, r *http.Request) {
	sales, err := h.leadService.GetManualSales()
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	render.JSON(w, r, models.APIResponse{Success: true, Data: sales})
}

// SaveManualSale saves a manual sale entry
func (h *LeadHandler) SaveManualSale(w http.ResponseWriter, r *http.Request) {
	var entry models.ManualSalesEntry
	if err := render.DecodeJSON(r.Body, &entry); err != nil {
		render.JSON(w, r, models.APIResponse{Success: false, Error: "Invalid JSON"})
		return
	}

	if err := h.leadService.SaveManualSale(entry); err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	render.JSON(w, r, models.APIResponse{Success: true})
}

// DeleteManualSale deletes a manual sale entry
func (h *LeadHandler) DeleteManualSale(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		render.JSON(w, r, models.APIResponse{Success: false, Error: "Missing ID"})
		return
	}

	if err := h.leadService.DeleteManualSale(id); err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	render.JSON(w, r, models.APIResponse{Success: true})
}
