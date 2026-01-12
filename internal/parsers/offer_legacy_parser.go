package parsers

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"leadtrackerpro/internal/models"
	"strconv"
	"strings"

	"github.com/shakinm/xlsReader/xls"
	"golang.org/x/net/html"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
)

// ParseOfferLegacyExcelFile parses an XLS (Excel 97-2003) file and returns offer data
func ParseOfferLegacyExcelFile(file io.Reader) ([]models.Offer, error) {
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read XLS file: %w", err)
	}

	reader := bytes.NewReader(data)
	xlsFile, err := xls.OpenReader(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to open XLS file: %w", err)
	}

	sheet, err := xlsFile.GetSheet(0)
	if err != nil {
		return nil, fmt.Errorf("failed to get first sheet: %w", err)
	}

	var rows [][]string
	for i := 0; ; i++ {
		row, err := sheet.GetRow(i)
		if err != nil {
			break
		}
		if row == nil {
			continue
		}
		var rowData []string
		for j := 0; ; j++ {
			col, err := row.GetCol(j)
			if err != nil {
				break
			}
			val := ""
			if col != nil {
				val = strings.TrimSpace(col.GetString())
			}
			rowData = append(rowData, val)
		}
		rows = append(rows, rowData)
	}

	return processOfferRows(rows)
}

// ParseOfferHTMLTableFile parses an HTML/XML or CSV/TSV file and returns offer data
func ParseOfferHTMLTableFile(file io.Reader) ([]models.Offer, error) {
	// Read entire file content once
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// 1. Try HTML/XML Parsing
	doc, err := html.Parse(bytes.NewReader(data))
	var rows [][]string
	if err == nil {
		rows = extractHTMLXMLRows(doc)
	}

	// 2. Fallback: If no HTML rows found, try CSV/TSV
	if len(rows) < 2 {
		if csvRows, err := parseCSVOrTSV(data); err == nil && len(csvRows) >= 2 {
			rows = csvRows
		}
	}

	return processOfferRows(rows)
}

func extractHTMLXMLRows(doc *html.Node) [][]string {
	var rows [][]string
	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.ElementNode {
			if n.Data == "tr" || strings.HasSuffix(n.Data, "row") {
				var row []string
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					if c.Type == html.ElementNode {
						tag := c.Data
						if tag == "td" || tag == "th" || strings.HasSuffix(tag, "cell") {
							text := extractTableText(c)
							row = append(row, strings.TrimSpace(text))

							colspan := 1
							for _, attr := range c.Attr {
								if attr.Key == "colspan" {
									val, err := strconv.Atoi(attr.Val)
									if err == nil && val > 1 {
										colspan = val
									}
									break
								}
							}
							for k := 1; k < colspan; k++ {
								row = append(row, "")
							}
						}
					}
				}
				if len(row) > 0 {
					rows = append(rows, row)
				}
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}
	traverse(doc)
	return rows
}

func parseCSVOrTSV(data []byte) ([][]string, error) {
	// Attempt 1: Standard UTF-8 parsing
	rows, err := parseCSVOrTSVContent(string(data))
	if err == nil && len(rows) >= 2 {
		return rows, nil
	}

	// Attempt 2: Decode Windows-1254 (Turkish) -> UTF-8
	reader := transform.NewReader(bytes.NewReader(data), charmap.Windows1254.NewDecoder())
	decoded, err := io.ReadAll(reader)
	if err == nil {
		rows, err := parseCSVOrTSVContent(string(decoded))
		if err == nil && len(rows) >= 2 {
			return rows, nil
		}
	}

	return nil, fmt.Errorf("no valid csv structure found")
}

func parseCSVOrTSVContent(content string) ([][]string, error) {
	// Clean string
	content = strings.TrimPrefix(content, "\ufeff")
	// Replace null bytes which might break CSV reader
	content = strings.ReplaceAll(content, "\x00", "")

	delimiters := []rune{'\t', ';', ','}

	for _, delim := range delimiters {
		r := csv.NewReader(strings.NewReader(content))
		r.Comma = delim
		r.FieldsPerRecord = -1
		r.LazyQuotes = true

		rows, err := r.ReadAll()
		if err == nil && len(rows) >= 2 {
			// Basic heuristic: Row 0 should have > 2 columns
			if len(rows[0]) > 2 {
				return rows, nil
			}
		}
	}
	return nil, fmt.Errorf("failed to parse")
}

func extractTableText(n *html.Node) string {
	// If XML Cell, look for <Data> child
	if strings.HasSuffix(n.Data, "cell") {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode && strings.HasSuffix(c.Data, "data") {
				return extractOfferText(c)
			}
		}
	}
	// Default/HTML
	return extractOfferText(n)
}

func extractOfferText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var text string
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		text += extractOfferText(c)
	}
	return text
}

func processOfferRows(rows [][]string) ([]models.Offer, error) {
	if len(rows) < 2 {
		return nil, fmt.Errorf("file must contain at least a header and one data row")
	}

	// Detect header
	var header []string
	var headerRowIndex int = -1

	// Increase search depth to 20 lines
	for i := 0; i < 20 && i < len(rows); i++ {
		rowData := rows[i]
		found := 0
		keys := []string{"teklif", "tarih", "tutar", "müşteri", "proje", "fiyat", "durum", "personel"}

		fmt.Printf("Debug Row %d: %v\n", i, rowData) // Debug log

		for _, k := range keys {
			for _, h := range rowData {
				if strings.Contains(strings.ToLower(h), k) {
					found++
					// Don't break here, count total matches in row
				}
			}
		}

		// Relaxed: Require only 1 key text match to assume it's a header if row has multiple cols
		if found >= 1 && len(rowData) > 3 {
			header = rowData
			headerRowIndex = i
			fmt.Printf("Debug: Header found at row %d with %d matches\n", i, found)
			break
		}
	}

	if headerRowIndex == -1 {
		// Last Resort: If row 0 has > 3 cols, assume it is header
		if len(rows[0]) > 3 {
			header = rows[0]
			headerRowIndex = 0
			fmt.Println("Debug: Forced header at row 0 (fallback)")
		} else {
			return nil, fmt.Errorf("could not find Offer header row (debug: checked first 20 rows)")
		}
	}

	columnMap := CreateOfferColumnMapping(header)
	fmt.Printf("Debug Column Map: %v\n", columnMap)

	var offers []models.Offer

	for i := headerRowIndex + 1; i < len(rows); i++ {
		record := rows[i]
		if len(record) == 0 {
			continue
		}
		offer := ParseOfferFromRecord(record, columnMap)
		if offer.MusteriAdi != "" || offer.ID != "" || offer.Tutar > 0 {
			offers = append(offers, offer)
		}
	}

	// If no valid offers parsed, return error
	if len(offers) == 0 {
		return nil, fmt.Errorf("parsed 0 offers from file (check column mapping)")
	}

	return offers, nil
}
