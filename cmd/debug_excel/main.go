package main

import (
	"fmt"
	"log"

	"github.com/xuri/excelize/v2"
)

func main() {
	f, err := excelize.OpenFile(`C:\Users\Net Mimar\Downloads\LEADS.xlsx`)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	rows, err := f.GetRows(f.GetSheetName(0))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Checking 'Satın Alma Amacı' column (Index 35)...")
	for i, row := range rows {
		if i > 20 {
			break
		} // Check first 20 rows
		val := ""
		if len(row) > 35 {
			val = row[35]
		}
		fmt.Printf("Row %d: '%s'\n", i, val)
	}
}
