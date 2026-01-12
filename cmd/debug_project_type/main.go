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

	fmt.Println("Checking 'Satılık / Kiralık' for 'Model Sanayi Merkezi'...")
	distribution := make(map[string]int)

	for i, row := range rows {
		if i == 0 {
			continue
		}
		project := ""
		if len(row) > 1 {
			project = row[1]
		}

		if strings.Contains(strings.ToLower(project), "model sanayi") {
			ltype := ""
			if len(row) > 34 {
				ltype = strings.TrimSpace(row[34])
			}
			distribution[ltype]++
		}
	}

	for k, v := range distribution {
		fmt.Printf("'%s': %d\n", k, v)
	}
}
