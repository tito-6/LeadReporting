package models

// Visit represents an office visit record
type Visit struct {
	CustomerName string `json:"customer_name" csv:"Müşteri Adı Soyadı"`
	ProjectName  string `json:"project_name" csv:"Proje Adı"`
	VisitDate    string `json:"visit_date" csv:"Ziyaret Tarihi"`
	Personnel    string `json:"personnel" csv:"Atanan Personel"`
	Notes        string `json:"notes" csv:"Notlar"`
}
