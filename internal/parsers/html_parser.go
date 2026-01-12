package parsers

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"leadtrackerpro/internal/models"

	"golang.org/x/net/html"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
)

// ParseHTMLTableFile parses an HTML/XML/CSV file and returns lead data.
func ParseHTMLTableFile(file io.Reader) ([]models.Lead, error) {
	// Read entire file content
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// 1. Try HTML/XML Parsing
	var rows [][]string
	doc, err := html.Parse(bytes.NewReader(data))
	if err == nil {
		rows = extractLeadHTMLXMLRows(doc)
	}

	// 2. Fallback: CSV/TSV
	if len(rows) < 2 {
		rows, err = parseLeadCSVOrTSV(data)
		if err != nil || len(rows) < 2 {
			// If both failed, return error
			return nil, fmt.Errorf("failed to parse file as HTML/XML or CSV")
		}
	}

	// Try to detect header row
	var header []string
	var headerRowIndex int = -1

	// Search deeper (20 rows) for header
	for i := 0; i < 20 && i < len(rows); i++ {
		rowData := rows[i]
		if containsExpectedHeaders(rowData) {
			header = rowData
			headerRowIndex = i
			break
		}
	}

	if headerRowIndex == -1 {
		// Fallback: Use first row if it looks populated
		if len(rows) > 0 && len(rows[0]) > 5 {
			header = rows[0]
			headerRowIndex = 0
		} else {
			return nil, fmt.Errorf("could not find header row with expected columns")
		}
	}

	columnMap := createColumnMapping(header)
	var leads []models.Lead

	// Parse data rows
	for i := headerRowIndex + 1; i < len(rows); i++ {
		record := rows[i]
		if len(record) == 0 || isEmptyRow(record) {
			continue
		}

		lead, err := parseLeadFromRecord(record, columnMap)
		if err != nil {
			continue
		}
		leads = append(leads, lead)
	}

	return leads, nil
}

func extractLeadHTMLXMLRows(doc *html.Node) [][]string {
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
							text := extractLeadTableText(c)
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

func extractLeadTableText(n *html.Node) string {
	if strings.HasSuffix(n.Data, "cell") {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode && strings.HasSuffix(c.Data, "data") {
				return extractLeadText(c)
			}
		}
	}
	return extractLeadText(n)
}

func parseLeadCSVOrTSV(data []byte) ([][]string, error) {
	// Attempt 1: Standard UTF-8 parsing
	rows, err := parseLeadCSVOrTSVContent(string(data))
	if err == nil && len(rows) >= 2 {
		return rows, nil
	}

	// Attempt 2: Decode Windows-1254 (Turkish) -> UTF-8
	reader := transform.NewReader(bytes.NewReader(data), charmap.Windows1254.NewDecoder())
	decoded, err := io.ReadAll(reader)
	if err == nil {
		rows, err := parseLeadCSVOrTSVContent(string(decoded))
		if err == nil && len(rows) >= 2 {
			return rows, nil
		}
	}
	return nil, fmt.Errorf("no valid csv structure found")
}

func parseLeadCSVOrTSVContent(content string) ([][]string, error) {
	content = strings.TrimPrefix(content, "\ufeff")
	// Replace null bytes
	content = strings.ReplaceAll(content, "\x00", "")

	delimiters := []rune{'\t', ';', ','}
	for _, delim := range delimiters {
		r := csv.NewReader(strings.NewReader(content))
		r.Comma = delim
		r.FieldsPerRecord = -1
		r.LazyQuotes = true

		rows, err := r.ReadAll()
		if err == nil && len(rows) >= 2 {
			if len(rows[0]) > 2 {
				return rows, nil
			}
		}
	}
	return nil, fmt.Errorf("failed to parse")
}

func extractLeadText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var text string
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		text += extractLeadText(c)
	}
	return text
}
