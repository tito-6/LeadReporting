package parsers

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/tealeg/xlsx/v3"

	"leadtrackerpro/internal/models"
)

// ParseCSVFile parses a CSV file and returns lead data
func ParseCSVFile(file io.Reader) ([]models.Lead, error) {
	reader := csv.NewReader(file)
	reader.LazyQuotes = true
	reader.TrimLeadingSpace = true

	// Read all records
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV file must contain at least a header and one data row")
	}

	// Parse header to get column mapping
	header := records[0]
	columnMap := createColumnMapping(header)

	var leads []models.Lead

	// Parse data rows (skip header)
	for i, record := range records[1:] {
		lead, err := parseLeadFromRecord(record, columnMap)
		if err != nil {
			// Log error but continue processing other rows
			fmt.Printf("Warning: Failed to parse row %d: %v\n", i+2, err)
			continue
		}
		leads = append(leads, lead)
	}

	return leads, nil
}

// ParseExcelFile parses an Excel file and returns lead data
func ParseExcelFile(file io.Reader) ([]models.Lead, error) {
	// Read the entire file into memory
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read Excel file: %w", err)
	}

	// Open the Excel file
	xlsxFile, err := xlsx.OpenBinary(data)
	if err != nil {
		return nil, fmt.Errorf("failed to open Excel file: %w", err)
	}

	if len(xlsxFile.Sheets) == 0 {
		return nil, fmt.Errorf("Excel file contains no sheets")
	}

	// Use the first sheet
	sheet := xlsxFile.Sheets[0]

	if sheet.MaxRow < 2 {
		return nil, fmt.Errorf("Excel sheet must contain at least a header and one data row")
	}

	// Try to detect header row (could be in row 0 or 1)
	var header []string
	var headerRowIndex int = -1

	// Check first two rows to find the header
	for checkRow := 0; checkRow < 2 && checkRow < sheet.MaxRow; checkRow++ {
		row, err := sheet.Row(checkRow)
		if err != nil {
			continue
		}

		var testHeader []string
		row.ForEachCell(func(c *xlsx.Cell) error {
			testHeader = append(testHeader, strings.TrimSpace(c.String()))
			return nil
		})

		// Check if this looks like a header (contains expected column names)
		if containsExpectedHeaders(testHeader) {
			header = testHeader
			headerRowIndex = checkRow
			break
		}
	}

	if headerRowIndex == -1 {
		return nil, fmt.Errorf("could not find header row with expected columns")
	}

	// Create column mapping
	columnMap := createColumnMapping(header)

	// Debug: Print header and column mapping
	fmt.Printf("Excel Header found: %v\n", header)
	fmt.Printf("Column mapping: %v\n", columnMap)

	var leads []models.Lead

	// Parse data rows (start after header row)
	for rowIndex := headerRowIndex + 1; rowIndex < sheet.MaxRow; rowIndex++ {
		row, err := sheet.Row(rowIndex)
		if err != nil {
			fmt.Printf("Warning: Failed to read row %d: %v\n", rowIndex+1, err)
			continue
		}

		var record []string
		row.ForEachCell(func(c *xlsx.Cell) error {
			record = append(record, strings.TrimSpace(c.String()))
			return nil
		})

		// Skip empty rows
		if len(record) == 0 || isEmptyRow(record) {
			continue
		}

		lead, err := parseLeadFromRecord(record, columnMap)
		if err != nil {
			fmt.Printf("Warning: Failed to parse row %d: %v\n", rowIndex+1, err)
			continue
		}

		// Debug: Print first few leads to see what's parsed
		if len(leads) < 3 {
			fmt.Printf("Parsed lead %d: ID=%s, Name=%s, Status=%s\n", len(leads)+1, lead.MusteriID, lead.MusteriAdiSoyadi, lead.GeriDonusYapildiMi)
		}

		leads = append(leads, lead)
	}

	return leads, nil
}

// containsExpectedHeaders checks if the row contains expected header names
func containsExpectedHeaders(headers []string) bool {
	expectedHeaders := []string{
		"Müşteri ID", "İletişim ID", "Proje Adı", "Müşteri Adı Soyadı",
		"Atanan Personel", "İnfo Form Geliş Yeri",
	}

	found := 0
	for _, expected := range expectedHeaders {
		for _, header := range headers {
			if strings.Contains(strings.ToLower(header), strings.ToLower(expected)) {
				found++
				break
			}
		}
	}

	// If we find at least 3 expected headers, consider it valid
	return found >= 3
}

// createColumnMapping creates a mapping from Turkish column names to field indices
func createColumnMapping(header []string) map[string]int {
	columnMap := make(map[string]int)

	fmt.Printf("DEBUG: Parsing Headers: %v\n", header)

	// Map Turkish column names to indices based on real data structure
	for i, colRaw := range header {
		col := strings.TrimSpace(colRaw)
		// Handle multi-line column headers
		col = strings.ReplaceAll(col, "\n", " ")
		col = strings.ReplaceAll(col, "\r", "")
		colLower := strings.ToLower(col)

		switch {
		case col == "Müşteri ID" || colLower == "müşteri id" || colLower == "musteri id":
			columnMap["musteri_id"] = i
		case col == "İletişim ID" || colLower == "iletişim id" || colLower == "iletisim id":
			columnMap["iletisim_id"] = i
		case col == "Proje Adı" || colLower == "proje adı" || colLower == "proje adi":
			columnMap["proje_adi"] = i
		case col == "Müşteri Adı Soyadı" || colLower == "müşteri adı soyadı" || colLower == "musteri adi soyadi":
			columnMap["musteri_adi_soyadi"] = i
		case col == "İlk Müşteri Kaynağı" || colLower == "ilk müşteri kaynağı" || colLower == "ilk musteri kaynagi":
			columnMap["ilk_musteri_kaynagi"] = i
		case col == "Talep Müşteri Kaynağı" || colLower == "talep müşteri kaynağı" || colLower == "talep musteri kaynagi":
			columnMap["talep_musteri_kaynagi"] = i
		case col == "WebForm Notu" || colLower == "webform notu":
			columnMap["webform_notu"] = i
		case col == "Talep Geliş Tarihi" || colLower == "talep geliş tarihi" || colLower == "talep gelis tarihi":
			columnMap["talep_gelis_tarihi"] = i
		case col == "İnfo Form Geliş Yeri" || colLower == "info form geliş yeri" || colLower == "info form gelis yeri":
			columnMap["info_form_gelis_yeri"] = i
		case col == "İnfo Form Geliş Yeri 2" || colLower == "info form geliş yeri 2" || colLower == "info form gelis yeri 2":
			columnMap["info_form_gelis_yeri_2"] = i
		case col == "İnfo Form Geliş Yeri 3" || colLower == "info form geliş yeri 3" || colLower == "info form gelis yeri 3":
			columnMap["info_form_gelis_yeri_3"] = i
		case col == "İnfo Form Geliş Yeri 4" || colLower == "info form geliş yeri 4" || colLower == "info form gelis yeri 4":
			columnMap["info_form_gelis_yeri_4"] = i
		case col == "İnfo Form Geliş Yeri 5" || colLower == "info form geliş yeri 5" || colLower == "info form gelis yeri 5":
			columnMap["info_form_gelis_yeri_5"] = i
		case col == "Atanan Personel" || colLower == "atanan personel":
			columnMap["atanan_personel"] = i
		case col == "Hatıırlatma Personeli" || colLower == "hatırlatma personeli" || colLower == "hatirlatma personeli":
			columnMap["hatirlatma_personeli"] = i
		case strings.Contains(colLower, "geri dönüş yapıldı mı") || strings.Contains(colLower, "geri donus yapildi mi"):
			columnMap["geri_donus_yapildi_mi"] = i
		case col == "Web Form Havuz Oluşturma Tarihi" || colLower == "web form havuz oluşturma tarihi":
			columnMap["webform_havuz_olusturma_tarihi"] = i
		case col == "Form Sistem Olusturma Tarihi" || colLower == "form sistem oluşturma tarihi":
			columnMap["form_sistem_olusturma_tarihi"] = i
		case col == "Atama Saat Farkı" || colLower == "atama saat farkı":
			columnMap["atama_saat_farki"] = i
		case col == "Dönüş Saat Farkı" || colLower == "dönüş saat farkı":
			columnMap["donus_saat_farki"] = i
		case col == "Giden Arama Sistem Oluşturma Tarihi" || colLower == "giden arama sistem oluşturma tarihi":
			columnMap["giden_arama_sistem_olusturma_tarihi"] = i
		case strings.Contains(colLower, "müşteri geri dönüş tarihi") || strings.Contains(colLower, "musteri geri donus tarihi"):
			columnMap["musteri_geri_donus_tarihi"] = i
		case strings.Contains(colLower, "müşteriye mail gönderildi") || strings.Contains(colLower, "musteriye mail gonderildi"):
			columnMap["musteriye_mail_gonderildi_mi"] = i
		case col == "Müşteri Mail Geri Dönüş Tarihi" || colLower == "müşteri mail geri dönüş tarihi":
			columnMap["musteri_mail_geri_donus_tarihi"] = i
		case col == "Telefonla Ulaşılamayan Müşteriler" || colLower == "telefonla ulaşılamayan müşteriler":
			columnMap["telefonla_ulasilamayan_musteriler"] = i
		case col == "Kaç Gündür Geri Dönüş Bekliyor" || colLower == "kaç gündür geri dönüş bekliyor":
			columnMap["kac_gundur_geri_donus_bekliyor"] = i
		case strings.Contains(colLower, "kaç günde geri dönüş yapılmış") || strings.Contains(colLower, "kac gunde geri donus yapilmis"):
			columnMap["kac_gunde_geri_donus_yapilmis"] = i
		case strings.Contains(colLower, "giden arama notu"):
			columnMap["geri_donus_notu_giden_arama"] = i
		case strings.Contains(colLower, "giden mail notu"):
			columnMap["geri_donus_notu_giden_mail"] = i
		case col == "Birebir Görüşme Yapıldı mı ?" || colLower == "birebir görüşme yapıldı mı ?" || colLower == "birebir gorusme yapildi mi ?":
			columnMap["birebir_gorusme_yapildi_mi"] = i
		case col == "Birebir Görüşme Tarihi" || colLower == "birebir görüşme tarihi":
			columnMap["birebir_gorusme_tarihi"] = i
		case col == "Dönüş Görüşme Sonucu" || colLower == "dönüş görüşme sonucu" || colLower == "donus gorusme sonucu":
			columnMap["donus_gorusme_sonucu"] = i
		case col == "Dönüş Olumsuzluk Nedeni" || colLower == "dönüş olumsuzluk nedeni" || colLower == "donus olumsuzluk nedeni":
			columnMap["donus_olumsuzluk_nedeni"] = i
		case col == "Müşteriye Satış Yapıldı Mı ?" || colLower == "müşteriye satış yapıldı mı ?" || colLower == "musteriye satis yapildi mi ?":
			columnMap["musteriye_satis_yapildi_mi"] = i
		case col == "Satış Adedi" || colLower == "satış adedi" || colLower == "satis adedi":
			columnMap["satis_adedi"] = i
		case col == "Satılık / Kiralık" || colLower == "satılık / kiralık" || colLower == "satilik / kiralik" || colLower == "tip" || colLower == "tipi" || colLower == "satılık" || colLower == "kiralık" || strings.Contains(colLower, "satılık / kiralık") || strings.Contains(colLower, "satilik / kiralik"):
			columnMap["satilik_kiralik"] = i
		case col == "Kullanım Amacı Talepleri" || colLower == "kullanım amacı talepleri" || colLower == "kullanım amacı" || colLower == "satın alma amacı" || colLower == "satin alma amaci" || colLower == "talep nedeni" || colLower == "amaç" || colLower == "amacı" || strings.Contains(colLower, "satın alma") || strings.Contains(colLower, "satin alma"):
			columnMap["satin_alma_amaci"] = i
		case col == "Şirket Adı" || colLower == "şirket adı" || colLower == "sirket adi" || colLower == "firma adı":
			columnMap["sirket_adi"] = i
		case col == "Randevu Tarihi" || colLower == "randevu tarihi":
			columnMap["randevu_tarihi"] = i
		case col == "SON GORUSME NOTU" || colLower == "son görüşme notu" || colLower == "son gorusme notu":
			columnMap["son_gorusme_notu"] = i
		case col == "SON GORUSME SONUCU" || colLower == "son görüşme sonucu" || colLower == "son gorusme sonucu":
			columnMap["son_gorusme_sonucu"] = i
		case strings.Contains(colLower, "satış ofisi ziy") || strings.Contains(colLower, "satis ofisi ziy") || strings.Contains(colLower, "ofis ziyareti") || (strings.Contains(colLower, "ziyaret") && !strings.Contains(colLower, "not") && !strings.Contains(colLower, "tarih") && !strings.Contains(colLower, "neden")):
			// Strict check to avoid "Ziyaret Notu" or "Ziyaret Tarihi" overwriting the status
			fmt.Printf("DEBUG: Mapped 'satis_ofisi_ziyareti' to column '%s' (Index: %d)\n", col, i)
			columnMap["satis_ofisi_ziyareti"] = i
		}
	}

	return columnMap
}

// parseLeadFromRecord parses a single data record into a Lead struct
func parseLeadFromRecord(record []string, columnMap map[string]int) (models.Lead, error) {
	lead := models.Lead{
		OlusturmaTarihi:   time.Now(),
		GuncellenmeTarihi: time.Now(),
	}

	// Helper function to get value from record
	getValue := func(fieldName string) string {
		if idx, exists := columnMap[fieldName]; exists && idx < len(record) {
			return strings.TrimSpace(record[idx])
		}
		return ""
	}

	// Parse all fields based on real data structure
	lead.MusteriID = getValue("musteri_id")
	lead.IletisimID = getValue("iletisim_id")
	lead.ProjeAdi = getValue("proje_adi")
	lead.MusteriAdiSoyadi = getValue("musteri_adi_soyadi")
	lead.IlkMusteriKaynagi = getValue("ilk_musteri_kaynagi")
	lead.TalepMusteriKaynagi = getValue("talep_musteri_kaynagi")
	lead.WebFormNotu = getValue("webform_notu")
	lead.TalepGelisTarihi = getValue("talep_gelis_tarihi")
	lead.InfoFormGelisYeri = getValue("info_form_gelis_yeri")
	lead.InfoFormGelisYeri2 = getValue("info_form_gelis_yeri_2")
	lead.InfoFormGelisYeri3 = getValue("info_form_gelis_yeri_3")
	lead.InfoFormGelisYeri4 = getValue("info_form_gelis_yeri_4")
	lead.InfoFormGelisYeri5 = getValue("info_form_gelis_yeri_5")
	lead.AtananPersonel = getValue("atanan_personel")
	lead.HatirlatmaPersoneli = getValue("hatirlatma_personeli")
	lead.GeriDonusYapildiMi = getValue("geri_donus_yapildi_mi")
	lead.WebFormHavuzOlusturmaTarihi = getValue("webform_havuz_olusturma_tarihi")
	lead.FormSistemOlusturmaTarihi = getValue("form_sistem_olusturma_tarihi")
	lead.AtamaSaatFarki = getValue("atama_saat_farki")
	lead.DonusSaatFarki = getValue("donus_saat_farki")
	lead.GidenAramaSistemOlusturmaTarihi = getValue("giden_arama_sistem_olusturma_tarihi")
	lead.MusteriGeriDonusTarihi = getValue("musteri_geri_donus_tarihi")
	lead.MusteriyeMailGonderildiMi = getValue("musteriye_mail_gonderildi_mi")
	lead.MusteriMailGeriDonusTarihi = getValue("musteri_mail_geri_donus_tarihi")
	lead.TelefonlaUlasilamayanMusteriler = getValue("telefonla_ulasilamayan_musteriler")
	lead.KacGundurGeriDonusBekliyor = getValue("kac_gundur_geri_donus_bekliyor")
	lead.KacGundeGeriDonusYapilmis = getValue("kac_gunde_geri_donus_yapilmis")
	lead.GeriDonusNotuGidenArama = getValue("geri_donus_notu_giden_arama")
	lead.GeriDonusNotuGidenMail = getValue("geri_donus_notu_giden_mail")
	lead.BirebirGorusmeYapildiMi = getValue("birebir_gorusme_yapildi_mi")
	lead.BirebirGorusmeTarihi = getValue("birebir_gorusme_tarihi")
	lead.DonusGorusmeSonucu = getValue("donus_gorusme_sonucu")
	lead.DonusOlumsuzlukNedeni = getValue("donus_olumsuzluk_nedeni")
	lead.MusteriyeSatisYapildiMi = getValue("musteriye_satis_yapildi_mi")
	lead.SatisAdedi = getValue("satis_adedi")
	lead.SatilikKiralik = getValue("satilik_kiralik")
	lead.SatinAlmaAmaci = getValue("satin_alma_amaci")
	lead.SirketAdi = getValue("sirket_adi")
	lead.RandevuTarihi = getValue("randevu_tarihi")
	lead.SonGorusmeNotu = getValue("son_gorusme_notu")
	lead.SonGorusmeSonucu = getValue("son_gorusme_sonucu")
	lead.SatisOfisiZiyareti = getValue("satis_ofisi_ziyareti")

	// Apply Business Rule: Enforce Model Kuyum Merkezi for jewelry related leads
	// Check key text fields for keywords
	checkText := strings.ToLower(lead.SatinAlmaAmaci + " " + lead.WebFormNotu + " " + lead.SonGorusmeNotu + " " + lead.GeriDonusNotuGidenArama + " " + lead.ProjeAdi)
	if strings.Contains(checkText, "kuyum") || strings.Contains(checkText, "jewel") || strings.Contains(checkText, "mücevher") || strings.Contains(checkText, "mucevher") {
		lead.ProjeAdi = "Model Kuyum Merkezi"
	}

	// Normalize SatinAlmaAmaci (Purchase Purpose)
	purpose := strings.TrimSpace(lead.SatinAlmaAmaci)
	purposeLower := strings.ToLower(purpose)

	switch {
	case strings.Contains(purposeLower, "uretim") || strings.Contains(purposeLower, "üretim"):
		lead.SatinAlmaAmaci = "Üretim"
	case strings.Contains(purposeLower, "yatirim") || strings.Contains(purposeLower, "yatırım"):
		lead.SatinAlmaAmaci = "Yatırım"
	case strings.Contains(purposeLower, "showroom"):
		lead.SatinAlmaAmaci = "Showroom"
	case strings.Contains(purposeLower, "depolama"):
		lead.SatinAlmaAmaci = "Depolama"
	case strings.Contains(purposeLower, "kuyumcu_malzemeleri") || strings.Contains(purposeLower, "kuyumcu malzemeleri"):
		lead.SatinAlmaAmaci = "Kuyumcu Malzemeleri"
	case strings.Contains(purposeLower, "kuyum_imalati") || strings.Contains(purposeLower, "kuyum imalati") || strings.Contains(purposeLower, "kuyum imalatı"):
		lead.SatinAlmaAmaci = "Kuyum İmalatı"
	case strings.Contains(purposeLower, "kuyumcu"):
		lead.SatinAlmaAmaci = "Kuyumcu"
	case strings.Contains(purposeLower, "banka_subesi") || strings.Contains(purposeLower, "banka şubesi"):
		lead.SatinAlmaAmaci = "Banka Şubesi"
	case strings.Contains(purposeLower, "ofis"):
		lead.SatinAlmaAmaci = "Ofis"
	case strings.Contains(purposeLower, "atölye") || strings.Contains(purposeLower, "atolye"):
		lead.SatinAlmaAmaci = "Atölye"
	default:
		// General cleanup: Replace underscores with spaces and Title Case
		// e.g. "satis_ofisi" -> "Satis Ofisi"
		if purpose != "" {
			cleaned := strings.ReplaceAll(purpose, "_", " ")
			// Simple Title Case for fallback
			lead.SatinAlmaAmaci = strings.Title(strings.ToLower(cleaned))
		}
	}

	// Business Rule: Specific conversions for Model Kuyum Merkezi project
	projNameLower := strings.ToLower(strings.TrimSpace(lead.ProjeAdi))
	if strings.Contains(projNameLower, "kuyum") && strings.Contains(projNameLower, "merkez") {
		// Ensure project name is normalized to standard form if it matched fuzzy check
		lead.ProjeAdi = "Model Kuyum Merkezi"

		paLower := strings.ToLower(lead.SatinAlmaAmaci)
		oldPurpose := lead.SatinAlmaAmaci

		if strings.Contains(paLower, "showroom") {
			lead.SatinAlmaAmaci = "Kuyumcu"
		} else if strings.Contains(paLower, "uretim") || strings.Contains(paLower, "üretim") {
			lead.SatinAlmaAmaci = "Kuyum İmalatı"
		} else if strings.Contains(paLower, "depolama") {
			lead.SatinAlmaAmaci = "Yatırım"
		} else if strings.Contains(paLower, "diğer") || strings.Contains(paLower, "diger") || lead.SatinAlmaAmaci == "" || strings.Contains(paLower, "belirtilm") {
			lead.SatinAlmaAmaci = "Yatırım" // Empty/Other becomes Investment
		}

		if oldPurpose != lead.SatinAlmaAmaci {
			fmt.Printf("DEBUG: Converted Lead %s (Project: %s): %s -> %s\n", lead.MusteriAdiSoyadi, lead.ProjeAdi, oldPurpose, lead.SatinAlmaAmaci)
		}
	}

	return lead, nil
}

// Helper functions for parsing

func isEmptyRow(record []string) bool {
	for _, field := range record {
		if strings.TrimSpace(field) != "" {
			return false
		}
	}
	return true
}

func parseTurkishDate(dateStr string) (time.Time, error) {
	dateStr = strings.TrimSpace(dateStr)
	if dateStr == "" {
		return time.Time{}, fmt.Errorf("empty date string")
	}

	// Try different Turkish date formats
	formats := []string{
		"02.01.2006",
		"02/01/2006",
		"02.01.2006 15:04",
		"02/01/2006 15:04",
		"02.01.2006 15:04:05",
		"02/01/2006 15:04:05",
		"2006-01-02",
		"2006-01-02 15:04:05",
	}

	for _, format := range formats {
		if date, err := time.Parse(format, dateStr); err == nil {
			return date, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse date: %s", dateStr)
}

func parseDuration(durationStr string) (time.Duration, error) {
	durationStr = strings.TrimSpace(durationStr)
	if durationStr == "" {
		return 0, fmt.Errorf("empty duration string")
	}

	// Handle HH:MM:SS or HH:MM format
	parts := strings.Split(durationStr, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, fmt.Errorf("invalid duration format: %s", durationStr)
	}

	hours, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, fmt.Errorf("invalid hours: %s", parts[0])
	}

	minutes, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, fmt.Errorf("invalid minutes: %s", parts[1])
	}

	seconds := 0
	if len(parts) == 3 {
		seconds, err = strconv.Atoi(parts[2])
		if err != nil {
			return 0, fmt.Errorf("invalid seconds: %s", parts[2])
		}
	}

	return time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute + time.Duration(seconds)*time.Second, nil
}

func parseFloat(floatStr string) (float64, error) {
	floatStr = strings.TrimSpace(floatStr)
	if floatStr == "" {
		return 0, nil
	}

	// Replace Turkish decimal separator
	floatStr = strings.Replace(floatStr, ",", ".", -1)

	// Remove thousand separators (both Turkish and international)
	floatStr = strings.Replace(floatStr, ".", "", strings.Count(floatStr, ".")-1)

	return strconv.ParseFloat(floatStr, 64)
}

func parseTurkishBoolean(boolStr string) bool {
	boolStr = strings.TrimSpace(strings.ToLower(boolStr))

	switch boolStr {
	case "evet", "yes", "true", "1", "var", "doğru":
		return true
	case "hayır", "no", "false", "0", "yok", "yanlış":
		return false
	default:
		return false
	}
}
