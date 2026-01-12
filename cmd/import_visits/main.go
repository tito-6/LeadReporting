package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"leadtrackerpro/internal/models"
	"os"
	"strings"
	"time"
)

func main() {
	// 1. Read XLS (TSV)
	xlsPath := `C:\Users\Net Mimar\Downloads\Aralık Ziyaretler.xls`
	content, err := os.ReadFile(xlsPath)
	if err != nil {
		panic(err)
	}

	// Convert to string
	dataStr := string(content)
	lines := strings.Split(dataStr, "\n")

	// 2. Read existing leads
	leadsPath := `c:/D/leadreportfınal/leadgo/leads_data.json`
	leadsContent, err := os.ReadFile(leadsPath)
	if err != nil {
		panic(err)
	}

	var leads []models.Lead
	if err := json.Unmarshal(leadsContent, &leads); err != nil {
		panic(err)
	}

	fmt.Printf("Initial leads count: %d\n", len(leads))

	// 3. Parse and Append
	addedCount := 0

	// Skip header
	for i, line := range lines {
		if i == 0 || strings.TrimSpace(line) == "" {
			continue
		}

		// Clean quotes and parse TSV
		// Note: Simple split might break if notes contain tabs, but usually unlikely in this context.
		// A robust CSV parser with '\t' comma is better, but this file seems custom.

		// Remove surrounding quotes if they exist for each field logic is tricky with split.
		// Let's assume standard TSV but fields are quoted.

		parts := strings.Split(line, "\t")

		// Clean quotes from each part
		for j := range parts {
			parts[j] = strings.Trim(parts[j], "\"")
			parts[j] = strings.TrimSpace(parts[j])
		}

		if len(parts) < 5 {
			continue
		}

		// Mapping based on "Get-Content" observation:
		// 0: "Müşteri Adı Soyadı(40)"
		// 1: "Tarih"
		// 2: "Personel Adı(40)"
		// 3: "Ofis"
		// 4: "Notlar"

		name := parts[0]
		dateStr := parts[1]
		personnel := parts[2]
		office := parts[3]
		notes := parts[4]

		// Parse Date
		t, err := time.Parse("02/01/2006", dateStr)
		if err != nil {
			// Try dot
			t, err = time.Parse("02.01.2006", dateStr)
			if err != nil {
				// fmt.Printf("Date parse error: %s\n", dateStr)
				t = time.Now()
			}
		}

		// Map Project
		project := "Model Sanayi Merkezi" // Default
		officeLower := strings.ToLower(office)
		if strings.Contains(officeLower, "kuyum") {
			project = "Model Kuyum Merkezi"
		} else if strings.Contains(officeLower, "ikitelli") || strings.Contains(officeLower, "kapaklı") || strings.Contains(officeLower, "kapakli") || strings.Contains(officeLower, "sanayi") {
			project = "Model Sanayi Merkezi"
		} else {
			// Keep default or logic
		}

		// Sanitize Name
		if name == "" {
			continue
		}

		// Check for duplicates (Simple check by Name + Date)
		isDup := false
		targetDate := t.Format("2006-01-02")
		for _, l := range leads {
			// Check if name is similar
			if l.MusteriAdiSoyadi == name && (strings.HasPrefix(l.TalepGelisTarihi, targetDate)) {
				isDup = true
				break
			}
		}
		if isDup {
			continue
		}

		newLead := models.Lead{
			MusteriAdiSoyadi:    name,
			TalepGelisTarihi:    targetDate,
			AtananPersonel:      personnel,
			ProjeAdi:            project,
			SonGorusmeNotu:      notes,
			SatisOfisiZiyareti:  "Evet", // Key requirement
			SonGorusmeSonucu:    "Ziyaret",
			TalepMusteriKaynagi: "Manuel Ziyaret Listesi",
			OlusturmaTarihi:     time.Now(),
			GuncellenmeTarihi:   time.Now(),
			// Ensure status generation logic sees this as Positive/Visit
		}

		leads = append(leads, newLead)
		addedCount++
	}

	fmt.Printf("Added leads: %d\n", addedCount)
	fmt.Printf("Total leads: %d\n", len(leads))

	// 4. Save
	outBytes, err := json.MarshalIndent(leads, "", "  ")
	if err != nil {
		panic(err)
	}
	if err := ioutil.WriteFile(leadsPath, outBytes, 0644); err != nil {
		panic(err)
	}
	fmt.Println("Successfully saved leads_data.json")
}
