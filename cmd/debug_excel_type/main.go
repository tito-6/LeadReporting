package main

import (
	"fmt"
	"log"
	"strings"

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

	fmt.Println("Checking 'Satılık / Kiralık' column (Index 34)...")
	uniqueValues := make(map[string]int)

	for i, row := range rows {
		if i == 0 {
			continue
		}
		val := ""
		if len(row) > 34 {
			val = strings.TrimSpace(row[34])
		}
		uniqueValues[val]++
	}

	for val, count := range uniqueValues {
		fmt.Printf("'%s': %d\n", val, count)
	}
}
