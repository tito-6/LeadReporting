package models

import (
	"time"
)

// Offer represents a sales offer/proposal record
type Offer struct {
	ID              string    `json:"id"`
	Tarih           time.Time `json:"tarih"` // Teklif Tarihi
	MusteriAdi      string    `json:"musteri_adi"`
	Proje           string    `json:"proje"`
	Tutar           float64   `json:"tutar"`
	ParaBirimi      string    `json:"para_birimi"` // TL, USD, EUR
	AtananPersonel  string    `json:"atanan_personel"`
	Durum           string    `json:"durum"` // Bekliyor, Onaylandı, Reddedildi
	Notlar          string    `json:"notlar"`
	OlusturmaTarihi time.Time `json:"olusturma_tarihi"`
}

// OfferStats represents summary statistics for offers
type OfferStats struct {
	TotalOffers     int            `json:"total_offers"`
	TotalAmount     float64        `json:"total_amount"`
	StatusBreakdown map[string]int `json:"status_breakdown"`
}
