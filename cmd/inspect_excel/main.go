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

	// Get all sheet names
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		log.Fatal("No sheets found")
	}
	firstSheet := sheets[0]
	fmt.Printf("Reading sheet: %s\n", firstSheet)

	// Get rows
	rows, err := f.GetRows(firstSheet)
	if err != nil {
		log.Fatal(err)
	}

	if len(rows) > 0 {
		fmt.Println("Headers:")
		for i, col := range rows[0] {
			fmt.Printf("%d: %s\n", i, col)
		}
	} else {
		fmt.Println("Empty sheet")
	}
}
