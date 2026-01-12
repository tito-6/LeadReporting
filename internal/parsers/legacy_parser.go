package parsers

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"leadtrackerpro/internal/models"

	"github.com/shakinm/xlsReader/xls"
)

// ParseLegacyExcelFile parses an XLS (Excel 97-2003) file and returns lead data
func ParseLegacyExcelFile(file io.Reader) ([]models.Lead, error) {
	// Read the entire file into memory
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read XLS file: %w", err)
	}

	reader := bytes.NewReader(data)
	xlsFile, err := xls.OpenReader(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to open XLS file: %w", err)
	}

	// Use the first sheet
	sheet, err := xlsFile.GetSheet(0)
	if err != nil {
		return nil, fmt.Errorf("failed to get first sheet: %w", err)
	}

	// Iterate rows safely until error
	var rows [][]string
	for i := 0; ; i++ {
		row, err := sheet.GetRow(i)
		if err != nil {
			// Stop iteration on error (likely end of sheet)
			break
		}
		if row == nil {
			continue
		}

		var rowData []string
		// Iterate columns until error
		for j := 0; ; j++ {
			col, err := row.GetCol(j)
			if err != nil {
				// Stop column iteration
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

	if len(rows) < 2 {
		return nil, fmt.Errorf("XLS sheet must contain at least a header and one data row")
	}

	// Try to detect header row
	var header []string
	var headerRowIndex int = -1

	// Check first two rows
	for i, rowData := range rows {
		if i >= 2 {
			break
		}
		if containsExpectedHeaders(rowData) {
			header = rowData
			headerRowIndex = i
			break
		}
	}

	if headerRowIndex == -1 {
		return nil, fmt.Errorf("could not find header row with expected columns")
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
			// Allow partial failure?
			// fmt.Printf("Warning: Failed to parse row %d: %v\n", i+1, err)
			continue
		}

		leads = append(leads, lead)
	}

	return leads, nil
}
