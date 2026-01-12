package models

import (
	"strings"
	"time"
)

// ManualSalesEntry represents a manually entered sales record
type ManualSalesEntry struct {
	ID            string `json:"id"`
	ProjectName   string `json:"project_name"`
	CustomerName  string `json:"customer_name"`
	CompanyName   string `json:"company_name"`
	UnitInfo      string `json:"unit_info"`      // Bağımsız Bölüm Bilgisi
	SalesPrice    string `json:"sales_price"`    // Satış Fiyatı (Text allows formatting)
	PaymentMethod string `json:"payment_method"` // Ödeme Şekli
	Notes         string `json:"notes"`
	Date          string `json:"date"` // Entry date or sales date
	LastUpdated   string `json:"last_updated"`
}

// Lead represents a lead record matching the REAL Excel data structure
type Lead struct {
	// Primary identifiers
	MusteriID  string `json:"musteri_id" csv:"Müşteri ID"`
	IletisimID string `json:"iletisim_id" csv:"İletişim ID"`

	// Project and Customer Information
	ProjeAdi            string `json:"proje_adi" csv:"Proje Adı"`
	MusteriAdiSoyadi    string `json:"musteri_adi_soyadi" csv:"Müşteri Adı Soyadı"`
	IlkMusteriKaynagi   string `json:"ilk_musteri_kaynagi" csv:"İlk Müşteri Kaynağı"`
	TalepMusteriKaynagi string `json:"talep_musteri_kaynagi" csv:"Talep Müşteri Kaynağı"`

	// Form and Notes
	WebFormNotu      string `json:"webform_notu" csv:"WebForm Notu"`
	TalepGelisTarihi string `json:"talep_gelis_tarihi" csv:"Talep Geliş Tarihi"`

	// Info Form Details (Campaign/Source tracking)
	InfoFormGelisYeri  string `json:"info_form_gelis_yeri" csv:"İnfo Form Geliş Yeri"`
	InfoFormGelisYeri2 string `json:"info_form_gelis_yeri_2" csv:"İnfo Form Geliş Yeri 2"` // Target Audience
	InfoFormGelisYeri3 string `json:"info_form_gelis_yeri_3" csv:"İnfo Form Geliş Yeri 3"` // Creative/Video
	InfoFormGelisYeri4 string `json:"info_form_gelis_yeri_4" csv:"İnfo Form Geliş Yeri 4"`
	InfoFormGelisYeri5 string `json:"info_form_gelis_yeri_5" csv:"İnfo Form Geliş Yeri 5"`

	// Staff Assignment
	AtananPersonel      string `json:"atanan_personel" csv:"Atanan Personel"`
	HatirlatmaPersoneli string `json:"hatirlatma_personeli" csv:"Hatıırlatma Personeli"`

	// Contact Status - OLD
	GeriDonusYapildiMi string `json:"geri_donus_yapildi_mi" csv:"GERİ DÖNÜŞ YAPILDI MI?"`

	// NEW FIELDS FROM REAL EXCEL DATA
	WebFormHavuzOlusturmaTarihi     string `json:"webform_havuz_olusturma_tarihi" csv:"Web Form Havuz Oluşturma Tarihi"`
	FormSistemOlusturmaTarihi       string `json:"form_sistem_olusturma_tarihi" csv:"Form Sistem Olusturma Tarihi"`
	AtamaSaatFarki                  string `json:"atama_saat_farki" csv:"Atama Saat Farkı"`
	DonusSaatFarki                  string `json:"donus_saat_farki" csv:"Dönüş Saat Farkı"`
	GidenAramaSistemOlusturmaTarihi string `json:"giden_arama_sistem_olusturma_tarihi" csv:"Giden Arama Sistem Oluşturma Tarihi"`
	MusteriGeriDonusTarihi          string `json:"musteri_geri_donus_tarihi" csv:"Müşteri Geri Dönüş Tarihi"`
	MusteriyeMailGonderildiMi       string `json:"musteriye_mail_gonderildi_mi" csv:"GERİ DÖNÜŞ YAPILDI MI? (Müşteriye Mail Gönderildi mi?)"`
	MusteriMailGeriDonusTarihi      string `json:"musteri_mail_geri_donus_tarihi" csv:"Müşteri Mail Geri Dönüş Tarihi"`
	TelefonlaUlasilamayanMusteriler string `json:"telefonla_ulasilamayan_musteriler" csv:"Telefonla Ulaşılamayan Müşteriler"`
	KacGundurGeriDonusBekliyor      string `json:"kac_gundur_geri_donus_bekliyor" csv:"Kaç Gündür Geri Dönüş Bekliyor"`
	KacGundeGeriDonusYapilmis       string `json:"kac_gunde_geri_donus_yapilmis" csv:"Kaç Günde Geri Dönüş Yapılmış (Süre)"`
	GeriDonusNotuGidenArama         string `json:"geri_donus_notu_giden_arama" csv:"GERİ DÖNÜŞ NOTU (Giden Arama Notu)"`
	GeriDonusNotuGidenMail          string `json:"geri_donus_notu_giden_mail" csv:"GERİ DÖNÜŞ NOTU (Giden Mail Notu)"`
	BirebirGorusmeYapildiMi         string `json:"birebir_gorusme_yapildi_mi" csv:"Birebir Görüşme Yapıldı mı ?"`
	BirebirGorusmeTarihi            string `json:"birebir_gorusme_tarihi" csv:"Birebir Görüşme Tarihi"`
	DonusGorusmeSonucu              string `json:"donus_gorusme_sonucu" csv:"Dönüş Görüşme Sonucu"`
	DonusOlumsuzlukNedeni           string `json:"donus_olumsuzluk_nedeni" csv:"Dönüş Olumsuzluk Nedeni"`
	MusteriyeSatisYapildiMi         string `json:"musteriye_satis_yapildi_mi" csv:"Müşteriye Satış Yapıldı Mı ?"`
	SatisAdedi                      string `json:"satis_adedi" csv:"Satış Adedi"`
	SatilikKiralik                  string `json:"satilik_kiralik" csv:"Satılık / Kiralık"`
	SatinAlmaAmaci                  string `json:"satin_alma_amaci" csv:"Kullanım Amacı Talepleri"`
	SirketAdi                       string `json:"sirket_adi" csv:"Şirket Adı"`

	// Missing Fields restored
	SonGorusmeNotu     string    `json:"son_gorusme_notu" csv:"Son Görüşme Notu"`
	SonGorusmeSonucu   string    `json:"son_gorusme_sonucu" csv:"Son Görüşme Sonucu"`
	SatisOfisiZiyareti string    `json:"satis_ofisi_ziyareti" csv:"Satış Ofisi Ziyareti"`
	OlusturmaTarihi    time.Time `json:"olusturma_tarihi"`
	GuncellenmeTarihi  time.Time `json:"guncellenme_tarihi"`
	RandevuTarihi      string    `json:"randevu_tarihi"`
}

// APIResponse represents a standard API response
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
}

// PurchasePurposeReport holds the data for Purchase Purpose Analysis
type PurchasePurposeReport struct {
	TimeFrame        string                   `json:"time_frame"`
	ProjectBreakdown []ProjectPurchasePurpose `json:"project_breakdown"`
}

type ProjectPurchasePurpose struct {
	ProjectName string        `json:"project_name"`
	Purposes    []PurposeStat `json:"purposes"`
	Types       []TypeStat    `json:"types"`
	TotalCount  int           `json:"total_count"`
}

type PurposeStat struct {
	Purpose      string  `json:"purpose"`
	Count        int     `json:"count"`
	Percentage   float64 `json:"percentage"`
	SatilikCount int     `json:"satilik_count"`
	KiralikCount int     `json:"kiralik_count"`
}

type TypeStat struct {
	Type       string  `json:"type"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

// TimeSeriesData for charts
type TimeSeriesData struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// GenerateStatus calculates the lead status
func (l *Lead) GenerateStatus() string {
	if strings.EqualFold(l.MusteriyeSatisYapildiMi, "Evet") || strings.EqualFold(l.MusteriyeSatisYapildiMi, "Satış") {
		return "Satış"
	}
	if strings.EqualFold(l.SonGorusmeSonucu, "Olumsuz") || strings.EqualFold(l.DonusGorusmeSonucu, "Olumsuz") {
		return "Olumsuz"
	}
	if strings.Contains(strings.ToLower(l.SonGorusmeSonucu), "randevu") {
		return "Randevu"
	}
	if strings.EqualFold(l.SatisOfisiZiyareti, "Evet") {
		return "Ziyaret"
	}
	return "Aktif"
}
