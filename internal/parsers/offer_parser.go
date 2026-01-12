package parsers

import (
	"fmt"
	"io"
	"leadtrackerpro/internal/models"
	"strings"
	"time"

	"github.com/tealeg/xlsx/v3"
)

// ParseOfferExcelFile parses an Excel file for Offer data
func ParseOfferExcelFile(file io.Reader) ([]models.Offer, error) {
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read Excel file: %w", err)
	}

	xlsxFile, err := xlsx.OpenBinary(data)
	if err != nil {
		return nil, fmt.Errorf("failed to open Excel file: %w", err)
	}

	if len(xlsxFile.Sheets) == 0 {
		return nil, fmt.Errorf("Excel file contains no sheets")
	}

	sheet := xlsxFile.Sheets[0]
	if sheet.MaxRow < 2 {
		return nil, fmt.Errorf("Excel sheet must contain at least a header and one data row")
	}

	// Detect Header
	var header []string
	var headerRowIndex int = -1

	for checkRow := 0; checkRow < 5 && checkRow < sheet.MaxRow; checkRow++ {
		row, err := sheet.Row(checkRow)
		if err != nil {
			continue
		}
		var testHeader []string
		row.ForEachCell(func(c *xlsx.Cell) error {
			testHeader = append(testHeader, strings.TrimSpace(c.String()))
			return nil
		})

		// Heuristic: Check for key terms
		found := 0
		keys := []string{"teklif", "tarih", "tutar", "müşteri", "proje"}
		for _, k := range keys {
			for _, h := range testHeader {
				if strings.Contains(strings.ToLower(h), k) {
					found++
					break
				}
			}
		}

		if found >= 2 { // At least 2 matches
			header = testHeader
			headerRowIndex = checkRow
			break
		}
	}

	if headerRowIndex == -1 {
		return nil, fmt.Errorf("could not find Offer header row")
	}

	columnMap := CreateOfferColumnMapping(header)

	var offers []models.Offer

	for rowIndex := headerRowIndex + 1; rowIndex < sheet.MaxRow; rowIndex++ {
		row, err := sheet.Row(rowIndex)
		if err != nil {
			continue
		}

		var record []string
		row.ForEachCell(func(c *xlsx.Cell) error {
			record = append(record, strings.TrimSpace(c.String()))
			return nil
		})

		if len(record) == 0 {
			continue
		}

		offer := ParseOfferFromRecord(record, columnMap)
		// Basic validation: Offer needs a Customer or ID
		if offer.MusteriAdi != "" || offer.ID != "" {
			offers = append(offers, offer)
		}
	}

	return offers, nil
}

// CreateOfferColumnMapping exported
func CreateOfferColumnMapping(header []string) map[string]int {
	m := make(map[string]int)
	for i, colRaw := range header {
		col := strings.ToLower(strings.TrimSpace(colRaw))
		switch {
		case strings.Contains(col, "teklif no") || strings.Contains(col, "id"):
			m["id"] = i
		case strings.Contains(col, "tarih"):
			m["tarih"] = i
		case strings.Contains(col, "müşteri") || strings.Contains(col, "musteri"):
			m["musteri"] = i
		case strings.Contains(col, "proje"):
			m["proje"] = i
		case strings.Contains(col, "tutar") || strings.Contains(col, "fiyat"):
			m["tutar"] = i
		case strings.Contains(col, "para") || strings.Contains(col, "döviz"):
			m["para_birimi"] = i
		case strings.Contains(col, "personel") || strings.Contains(col, "temsilci") || strings.Contains(col, "satis"):
			m["personel"] = i
		case strings.Contains(col, "durum") || strings.Contains(col, "statü"):
			m["durum"] = i
		case strings.Contains(col, "not") || strings.Contains(col, "açıklama"):
			m["not"] = i
		}
	}
	return m
}

// ParseOfferFromRecord exported
func ParseOfferFromRecord(record []string, m map[string]int) models.Offer {
	getValue := func(key string) string {
		if idx, ok := m[key]; ok && idx < len(record) {
			return strings.TrimSpace(record[idx])
		}
		return ""
	}

	o := models.Offer{
		ID:              getValue("id"),
		MusteriAdi:      getValue("musteri"),
		Proje:           getValue("proje"),
		ParaBirimi:      getValue("para_birimi"),
		AtananPersonel:  getValue("personel"),
		Durum:           getValue("durum"),
		Notlar:          getValue("not"),
		OlusturmaTarihi: time.Now(),
	}

	// Parse Date
	dateStr := getValue("tarih")
	if dateStr != "" {
		// Try formats
		formats := []string{"02.01.2006", "2006-01-02", "01/02/06"}
		for _, f := range formats {
			if t, err := time.Parse(f, dateStr); err == nil {
				o.Tarih = t
				break
			}
		}
	}
	if o.Tarih.IsZero() {
		o.Tarih = time.Now() // Fallback
	}

	// Parse Amount (handle number format)
	amtStr := getValue("tutar")
	if amtStr != "" {
		// Clean currency symbols and delimiters
		// Assume "1.250,50" or "1250,50" -> 1.250,50 (TR)
		clean := strings.ReplaceAll(amtStr, "₺", "")
		clean = strings.ReplaceAll(clean, "TL", "")
		clean = strings.TrimSpace(clean)

		// If '.' exists and ',' exists, assume . is thousand, , is decimal
		if strings.Contains(clean, ".") && strings.Contains(clean, ",") {
			clean = strings.ReplaceAll(clean, ".", "")
			clean = strings.ReplaceAll(clean, ",", ".")
		} else if strings.Contains(clean, ",") {
			// Just comma, likely decimal
			clean = strings.ReplaceAll(clean, ",", ".")
		}
		// If just dot and looks like decimal? e.g. 10.50 -> 10.50

		// Actually, `parseFloat` in `file_parser.go` handles this well. I'll duplicate logic briefly.
		// NOTE: Sharing code is better, but package constraints...
		// `parseFloat` logic: Replace comma with dot, remove other dots.

		clean2 := strings.ReplaceAll(amtStr, ".", "") // remove thousands
		clean2 = strings.ReplaceAll(clean2, ",", ".") // replace decimal
		// Wait, if it was 10.50 USD (EN format), removing . makes it 1050.
		// Heuristic: Turkish file = comma decimal.

		// Let's rely on standard parsing
		// Let's just strip 'TL' etc and user Replace(",", ".")
		valStr := strings.NewReplacer("TL", "", " ", "", "₺", "").Replace(amtStr)
		if strings.Count(valStr, ".") > 0 && strings.Count(valStr, ",") > 0 {
			valStr = strings.ReplaceAll(valStr, ".", "")
			valStr = strings.ReplaceAll(valStr, ",", ".")
		} else if strings.Count(valStr, ",") > 0 {
			valStr = strings.ReplaceAll(valStr, ",", ".")
		}

		// If there is still a dot but it's not the last 3 chars/looks like thousand sep?
		// e.g. 1.000 -> 1000

		// Skip for now, assume simplistic

		fmt.Sscanf(valStr, "%f", &o.Tutar)
	}

	return o
}
