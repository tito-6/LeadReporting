package parsers

import (
	"encoding/csv"
	"fmt"
	"io"
	"leadtrackerpro/internal/models"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// getTextContent extracts text content from an HTML node
func getTextContent(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var text string
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		text += getTextContent(c)
	}
	return strings.TrimSpace(text)
}

// ParseVisitsHTMLFile parses visits from HTML/XML table format
func ParseVisitsHTMLFile(r io.Reader) ([]models.Visit, error) {
	doc, err := html.Parse(r)
	if err != nil {
		return nil, err
	}

	var visits []models.Visit
	var headers []string
	var inHeader bool

	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode {
			if n.Data == "tr" {
				var cells []string
				var isHeaderRow bool
				
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					if c.Type == html.ElementNode && (c.Data == "td" || c.Data == "th") {
						if c.Data == "th" {
							isHeaderRow = true
						}
						cells = append(cells, getTextContent(c))
					}
				}

				if len(cells) > 0 {
					if isHeaderRow || inHeader || headers == nil {
						headers = cells
						inHeader = false
					} else if len(headers) > 0 {
						visit := parseVisitRow(headers, cells)
						if visit.CustomerName != "" || visit.Personnel != "" {
							visits = append(visits, visit)
						}
					}
				}
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(doc)

	return visits, nil
}

func parseVisitRow(headers []string, cells []string) models.Visit {
	visit := models.Visit{}
	
	for i, header := range headers {
		if i >= len(cells) {
			break
		}
		
		headerLower := strings.ToLower(strings.TrimSpace(header))
		value := strings.TrimSpace(cells[i])

		switch {
		case strings.Contains(headerLower, "müşteri") && strings.Contains(headerLower, "ad"):
			visit.CustomerName = value
		case strings.Contains(headerLower, "proje"):
			visit.ProjectName = value
		case strings.Contains(headerLower, "ziyaret") && strings.Contains(headerLower, "tarih"):
			visit.VisitDate = value
		case strings.Contains(headerLower, "personel") || strings.Contains(headerLower, "atanan"):
			visit.Personnel = value
		case strings.Contains(headerLower, "not"):
			visit.Notes = value
		}
	}

	return visit
}

// ParseVisitsCSVFile parses visits from CSV file
func ParseVisitsCSVFile(r io.Reader) ([]models.Visit, error) {
	reader := csv.NewReader(r)
	reader.Comma = ','
	reader.LazyQuotes = true
	reader.TrimLeadingSpace = true

	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(rows) < 2 {
		return nil, fmt.Errorf("CSV file must have at least a header row and one data row")
	}

	headers := rows[0]
	
	// Strip BOM from first header if present
	if len(headers) > 0 && len(headers[0]) > 0 {
		headers[0] = strings.TrimPrefix(headers[0], "\xEF\xBB\xBF")
	}
	
	var visits []models.Visit

	// Debug: Print all headers
	fmt.Printf("CSV has %d columns:\n", len(headers))
	for i, h := range headers {
		fmt.Printf("  [%d] = '%s' (len=%d)\n", i, h, len(h))
	}

	// Map header indices
	customerIdx := -1
	dateIdx := -1
	personnelIdx := -1
	officeIdx := -1
	projectIdx := -1
	notesIdx := -1
	customerSourceIdx := -1 // "İletişim Müşteri Kaynağı" - to filter out acenta

	for i, header := range headers {
		headerTrimmed := strings.TrimSpace(header)
		headerLower := strings.ToLower(headerTrimmed)
		
		// Match customer name column - check both exact match and partial match
		if headerTrimmed == "Müşteri Adı Soyadı(40)" || 
		   strings.Contains(headerLower, "müşteri") && strings.Contains(headerLower, "adı") && strings.Contains(headerLower, "soyadı") {
			customerIdx = i
		} else if headerTrimmed == "Tarih" && !strings.Contains(headerLower, "hatırlatma") && !strings.Contains(headerLower, "randevu") {
			dateIdx = i
		} else if headerTrimmed == "Personel Adı(40)" || 
		          (strings.Contains(headerLower, "personel") && strings.Contains(headerLower, "adı") && !strings.Contains(headerLower, "sorumlu")) {
			personnelIdx = i
		} else if headerTrimmed == "Ofis" || headerLower == "ofis" {
			officeIdx = i
		} else if headerTrimmed == "İlgilenilen Projeler" || 
		          (strings.Contains(headerLower, "ilgilenilen") && strings.Contains(headerLower, "proje")) {
			projectIdx = i
		} else if strings.Contains(headerLower, "notlar") {
			notesIdx = i
		} else if headerTrimmed == "İletişim Müşteri Kaynağı" ||
		          (strings.Contains(headerLower, "iletişim") && strings.Contains(headerLower, "müşteri") && strings.Contains(headerLower, "kaynağı")) {
			customerSourceIdx = i
		}
	}

	fmt.Printf("CSV column indices - Customer: %d, Date: %d, Personnel: %d, Office: %d, Project: %d\n", 
		customerIdx, dateIdx, personnelIdx, officeIdx, projectIdx)

	// Parse data rows
	for i := 1; i < len(rows); i++ {
		row := rows[i]
		if len(row) == 0 {
			continue
		}

		customerName := ""
		if customerIdx >= 0 && customerIdx < len(row) {
			customerName = strings.TrimSpace(row[customerIdx])
		}

		dateStr := ""
		var visitDate time.Time
		if dateIdx >= 0 && dateIdx < len(row) {
			dateStr = strings.TrimSpace(row[dateIdx])
			// Parse DD/MM/YYYY format
			if parsedDate, err := time.Parse("02/01/2006", dateStr); err == nil {
				visitDate = parsedDate
			} else {
				fmt.Printf("Warning: failed to parse date '%s' for customer '%s'\n", dateStr, customerName)
				continue
			}
		}

		personnelName := ""
		if personnelIdx >= 0 && personnelIdx < len(row) {
			personnelName = strings.TrimSpace(row[personnelIdx])
		}

		officeName := ""
		if officeIdx >= 0 && officeIdx < len(row) {
			officeName = strings.TrimSpace(row[officeIdx])
		}

		projectNames := ""
		if projectIdx >= 0 && projectIdx < len(row) {
			projectNames = strings.TrimSpace(row[projectIdx])
		}

		notes := ""
		if notesIdx >= 0 && notesIdx < len(row) {
			notes = strings.TrimSpace(row[notesIdx])
		}

		// Check "İletişim Müşteri Kaynağı" column and skip acenta visits
		customerSource := ""
		if customerSourceIdx >= 0 && customerSourceIdx < len(row) {
			customerSource = strings.TrimSpace(row[customerSourceIdx])
		}
		customerSourceLower := strings.ToLower(customerSource)
		if strings.Contains(customerSourceLower, "acenta") {
			fmt.Printf("Skipping acenta visit: %s (Source: %s)\n", customerName, customerSource)
			continue
		}

		// Skip empty rows
		if customerName == "" || personnelName == "" {
			continue
		}

		// Parse project names from "İlgilenilen Projeler" column
		projects := parseProjectNames(projectNames)

		// If no projects specified, try to map from office name
		if len(projects) == 0 && officeName != "" {
			projects = []string{mapOfficeToProject(officeName)}
		}

		// If still no project, use "Diğer"
		if len(projects) == 0 {
			projects = []string{"Diğer"}
		}

		// Use only the FIRST project to avoid double-counting visits
		// Each physical visit should count only once for a single project
		primaryProject := projects[0]
		
		visit := models.Visit{
			CustomerName: customerName,
			ProjectName:  primaryProject,
			VisitDate:    visitDate.Format("02.01.2006"),
			Personnel:    personnelName,
			Notes:        notes,
		}
		fmt.Printf("Visit: %s -> %s (from: %s)\n", personnelName, primaryProject, projectNames)
		visits = append(visits, visit)
	}

	return visits, nil
}

// parseProjectNames parses comma-separated project names and normalizes them
func parseProjectNames(projectNames string) []string {
	if projectNames == "" {
		return nil
	}

	var projects []string
	parts := strings.Split(projectNames, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		// Normalize project names
		partLower := strings.ToLower(part)

		if strings.Contains(partLower, "model sanayi merkezi") {
			projects = append(projects, "Model Sanayi Merkezi")
		} else if strings.Contains(partLower, "model kuyum merkezi") {
			projects = append(projects, "Model Kuyum Merkezi")
		} else if strings.Contains(partLower, "kuyum") {
			projects = append(projects, "Model Kuyum Merkezi")
		} else if strings.Contains(partLower, "sanayi") {
			projects = append(projects, "Model Sanayi Merkezi")
		} else {
			// Keep original name if no match
			projects = append(projects, part)
		}
	}

	// Remove duplicates
	seen := make(map[string]bool)
	var unique []string
	for _, proj := range projects {
		if !seen[proj] {
			seen[proj] = true
			unique = append(unique, proj)
		}
	}

	return unique
}

// mapOfficeToProject maps office names to project names
func mapOfficeToProject(officeName string) string {
	officeName = strings.TrimSpace(strings.ToLower(officeName))

	if strings.Contains(officeName, "ikitelli") {
		return "Model Sanayi Merkezi"
	}
	if strings.Contains(officeName, "kapaklı") || strings.Contains(officeName, "kapakli") {
		return "Model Kuyum Merkezi"
	}

	return "Diğer"
}
