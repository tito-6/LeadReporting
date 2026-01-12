package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"leadtrackerpro/internal/models"
)

func main() {
	leadsPath := `c:/D/leadreportfınal/leadgo/leads_data.json`
	leadsContent, err := ioutil.ReadFile(leadsPath)
	if err != nil {
		panic(err)
	}

	var leads []models.Lead
	if err := json.Unmarshal(leadsContent, &leads); err != nil {
		panic(err)
	}

	fmt.Printf("Before Revert: %d leads\n", len(leads))

	var keptLeads []models.Lead
	removedCount := 0

	for _, l := range leads {
		if l.TalepMusteriKaynagi == "Manuel Ziyaret Listesi" {
			removedCount++
			continue
		}
		keptLeads = append(keptLeads, l)
	}

	fmt.Printf("Removed: %d leads\n", removedCount)
	fmt.Printf("After Revert: %d leads\n", len(keptLeads))

	// Save
	outBytes, err := json.MarshalIndent(keptLeads, "", "  ")
	if err != nil {
		panic(err)
	}
	if err := ioutil.WriteFile(leadsPath, outBytes, 0644); err != nil {
		panic(err)
	}
	fmt.Println("Successfully reverted leads_data.json")
}
