package main

import (
	"fmt"
	"os"
	"leadtrackerpro/internal/parsers"
)

func main() {
	file, err := os.Open("C:\\Users\\Net Mimar\\Downloads\\284da317-cc05-4d92-ae4a-d50bb92acaeb.xls")
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()

	visits, err := parsers.ParseVisitsHTMLFile(file)
	if err != nil {
		fmt.Printf("Error parsing: %v\n", err)
		return
	}

	fmt.Printf("Found %d visits\n", len(visits))
	for i, v := range visits {
		if i < 5 {
			fmt.Printf("Visit %d: Customer=%s, Personnel=%s, Project=%s, Date=%s\n", 
				i+1, v.CustomerName, v.Personnel, v.ProjectName, v.VisitDate)
		}
	}
}
