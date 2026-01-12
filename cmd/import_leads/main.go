package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	"leadtrackerpro/internal/models"

	"github.com/xuri/excelize/v2"
)

func main() {
	excelPath := `C:\Users\Net Mimar\Downloads\LEADS.xlsx`
	jsonPath := `leads_data.json`

	fmt.Printf("Reading Excel file: %s\n", excelPath)
	f, err := excelize.OpenFile(excelPath)
	if err != nil {
		log.Fatalf("Failed to open Excel file: %v", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		log.Fatal("No sheets found in Excel file")
	}
	firstSheet := sheets[0]

	rows, err := f.GetRows(firstSheet)
	if err != nil {
		log.Fatalf("Failed to get rows: %v", err)
	}

	if len(rows) < 1 {
		log.Fatal("Excel file is empty")
	}

	// Dynamic Header Mapping
	headers := rows[0]
	colMap := make(map[string]int)

	for i, h := range headers {
		key := strings.TrimSpace(strings.ToLower(h))
		colMap[key] = i
		// fmt.Printf("DEBUG: Header '%s' -> Index %d\n", h, i)
	}

	// Helper to find index by fuzzy name
	getIdx := func(names ...string) int {
		for _, name := range names {
			n := strings.ToLower(name)
			for h, idx := range colMap {
				// Exact match
				if h == n {
					return idx
				}
				// Contains match if exact fails
				if strings.Contains(h, n) {
					// Be careful with short strings like "id" matching "idea"
					if len(n) > 3 { // Safety check
						return idx
					}
				}
			}
		}
		return -1
	}

	// Define indices
	idxProjeAdi := getIdx("proje adı", "proje adi")
	idxSatilikKiralik := getIdx("satılık / kiralık", "satilik / kiralik", "satılık", "kiralık")
	idxSatinAlmaAmaci := getIdx("kullanım amacı talepleri", "kullanim amaci", "amaç", "amac")

	// Print critical indices
	fmt.Printf("Index ProjeAdi: %d\n", idxProjeAdi)
	fmt.Printf("Index SatilikKiralik: %d\n", idxSatilikKiralik)
	fmt.Printf("Index SatinAlmaAmaci: %d\n", idxSatinAlmaAmaci)

	// Fallback to hardcoded if not found (or assume standard order if headers are weird)
	if idxProjeAdi == -1 {
		idxProjeAdi = 1
	}
	if idxSatilikKiralik == -1 {
		idxSatilikKiralik = 34
	}
	if idxSatinAlmaAmaci == -1 {
		idxSatinAlmaAmaci = 35
	}

	var leads []models.Lead
	fmt.Printf("Processing %d rows...\n", len(rows)-1)

	for i, row := range rows {
		if i == 0 {
			continue // Skip header
		}

		getCol := func(idx int) string {
			if idx >= 0 && idx < len(row) {
				return strings.TrimSpace(row[idx])
			}
			return ""
		}

		lead := models.Lead{
			// Hardcoded mappings for first few critical columns based on observation
			// 0: s (ID), 1: ProjeId, 2: Musteri, 3: Kaynak ...
			MusteriID:           getCol(0),
			ProjeAdi:            getCol(idxProjeAdi), // Dynamic
			MusteriAdiSoyadi:    getCol(2),
			IlkMusteriKaynagi:   getCol(3),
			TalepMusteriKaynagi: getCol(4),
			WebFormNotu:         getCol(5),
			TalepGelisTarihi:    getCol(6),
			InfoFormGelisYeri:   getCol(7),
			InfoFormGelisYeri2:  getCol(8),
			InfoFormGelisYeri3:  getCol(9),
			InfoFormGelisYeri4:  getCol(10),
			InfoFormGelisYeri5:  getCol(11),
			AtananPersonel:      getCol(12),
			HatirlatmaPersoneli: getCol(13),
			GeriDonusYapildiMi:  getCol(14),

			// ... skipping middle columns to index-based to save time unless they are critical ...
			// Actually we stuck to hardcoding for middle columns in previous version.
			// I will keep hardcoding for middle ones but update the ones USER CARES ABOUT.

			WebFormHavuzOlusturmaTarihi:     getCol(15),
			FormSistemOlusturmaTarihi:       getCol(16),
			AtamaSaatFarki:                  getCol(17),
			DonusSaatFarki:                  getCol(18),
			GidenAramaSistemOlusturmaTarihi: getCol(19),
			MusteriGeriDonusTarihi:          getCol(20),
			MusteriyeMailGonderildiMi:       getCol(21),
			MusteriMailGeriDonusTarihi:      getCol(22),
			TelefonlaUlasilamayanMusteriler: getCol(23),
			KacGundurGeriDonusBekliyor:      getCol(24),
			KacGundeGeriDonusYapilmis:       getCol(25),
			GeriDonusNotuGidenArama:         getCol(26),
			GeriDonusNotuGidenMail:          getCol(27),
			BirebirGorusmeYapildiMi:         getCol(28),
			BirebirGorusmeTarihi:            getCol(29),
			DonusGorusmeSonucu:              getCol(30),
			DonusOlumsuzlukNedeni:           getCol(31),
			MusteriyeSatisYapildiMi:         getCol(32),
			SatisAdedi:                      getCol(33),

			// DYNAMIC
			SatilikKiralik: getCol(idxSatilikKiralik),
			SatinAlmaAmaci: getCol(idxSatinAlmaAmaci),

			SirketAdi:        getCol(36),
			RandevuTarihi:    getCol(37),
			SonGorusmeNotu:   getCol(38),
			SonGorusmeSonucu: getCol(39),

			OlusturmaTarihi:   time.Now(),
			GuncellenmeTarihi: time.Now(),
		}

		leads = append(leads, lead)
	}

	// Backup existing file
	if _, err := os.Stat(jsonPath); err == nil {
		backupPath := jsonPath + ".bak"
		src, err := os.Open(jsonPath)
		if err == nil {
			dst, err := os.Create(backupPath)
			if err == nil {
				io.Copy(dst, src)
				dst.Close()
			}
			src.Close()
		}
	}

	// Write new file
	fmt.Printf("Writing %d leads to %s\n", len(leads), jsonPath)
	file, err := os.Create(jsonPath)
	if err != nil {
		log.Fatalf("Failed to create JSON file: %v", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	if err := encoder.Encode(leads); err != nil {
		log.Fatalf("Failed to encode JSON: %v", err)
	}

	fmt.Println("Import completed successfully!")
}
