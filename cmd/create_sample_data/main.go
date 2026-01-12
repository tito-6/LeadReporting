package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"leadtrackerpro/internal/models"
)

func main() {
	// Create sample data to test with
	sampleLeads := []models.Lead{
		{
			MusteriID:          "12345",
			IletisimID:         "67890",
			MusteriAdiSoyadi:   "Ahmet Yılmaz",
			ProjeAdi:           "Test Projesi 1",
			IlkMusteriKaynagi:  "Instagram",
			AtananPersonel:     "Duygu Salbaş",
			GeriDonusYapildiMi: "Evet",
			OlusturmaTarihi:    time.Now(),
			GuncellenmeTarihi:  time.Now(),
		},
		{
			MusteriID:          "12346",
			IletisimID:         "67891",
			MusteriAdiSoyadi:   "Fatma Demir",
			ProjeAdi:           "Test Projesi 2",
			IlkMusteriKaynagi:  "Web Site",
			AtananPersonel:     "Yasemin Kaya",
			GeriDonusYapildiMi: "Hayır",
			OlusturmaTarihi:    time.Now(),
			GuncellenmeTarihi:  time.Now(),
		},
		{
			MusteriID:          "12347",
			IletisimID:         "67892",
			MusteriAdiSoyadi:   "Mehmet Kaya",
			ProjeAdi:           "Test Projesi 3",
			IlkMusteriKaynagi:  "Facebook",
			AtananPersonel:     "Duygu Salbaş",
			GeriDonusYapildiMi: "",
			OlusturmaTarihi:    time.Now(),
			GuncellenmeTarihi:  time.Now(),
		},
	}

	// Save to JSON file
	data, err := json.MarshalIndent(sampleLeads, "", "  ")
	if err != nil {
		fmt.Printf("Error marshaling JSON: %v\n", err)
		return
	}

	err = os.WriteFile("leads_data.json", data, 0644)
	if err != nil {
		fmt.Printf("Error writing file: %v\n", err)
		return
	}

	fmt.Printf("✅ Created sample data with %d leads\n", len(sampleLeads))
}
