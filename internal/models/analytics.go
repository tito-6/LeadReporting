package models

import "time"

// Pagination represents pagination metadata
type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
	Pages    int `json:"pages"`
}

// StatsSummary represents high-level KPI stats
type StatsSummary struct {
	TotalLeads       int     `json:"total_leads"`
	AvgResponseTime  string  `json:"avg_response_time"`
	ConversionRate   float64 `json:"conversion_rate"`
	TotalSales       int     `json:"total_sales"`
	TotalRevenue     float64 `json:"total_revenue"`
	AvgLeadScore     float64 `json:"avg_lead_score"`
	ActiveCampaigns  int     `json:"active_campaigns"`
	PendingFollowUps int     `json:"pending_follow_ups"`
}

// AudienceAnalysis represents analysis for a specific audience
type AudienceAnalysis struct {
	InfoFormGelisYeri2 string         `json:"audience"`
	TotalLeads         int            `json:"total_leads"`
	OutcomeBreakdown   map[string]int `json:"outcome_breakdown"`
	ConversionRate     float64        `json:"conversion_rate"`
	AvgResponseTime    float64        `json:"avg_response_time"`
	TotalRevenue       float64        `json:"total_revenue"`
	PercentageOfTotal  float64        `json:"percentage_of_total"`
}

// PersonelAnalysis represents analysis for a specific staff member
type PersonelAnalysis struct {
	PersonelAdi     string  `json:"personnel_name"`
	TotalLeads      int     `json:"total_leads"`
	ConvertedLeads  int     `json:"converted_leads"`
	ConversionRate  float64 `json:"conversion_rate"`
	AvgResponseTime float64 `json:"avg_response_time"`
	TotalRevenue    float64 `json:"total_revenue"`
	AvgFollowUpDays float64 `json:"avg_follow_up_days"`
	PendingLeads    int     `json:"pending_leads"`
}

// StatusAnalysis represents analysis for a specific lead status
type StatusAnalysis struct {
	Status     string  `json:"status"`
	Count      int     `json:"count"`
	Revenue    float64 `json:"revenue"`
	Percentage float64 `json:"percentage"`
}

// SalesPersonReport represents detailed report for a salesperson
type SalesPersonReport struct {
	PersonelAdi      string               `json:"personnel_name"`
	TotalLeads       int                  `json:"total_leads"`
	StatusBreakdown  map[string]int       `json:"status_breakdown"`
	ProjectBreakdown map[string]int       `json:"project_breakdown"`
	ProjectStats     []ProjectPerformance `json:"project_stats"`
	ConversionRate   float64              `json:"conversion_rate"`
}

// ProjectPerformance represents detailed report for a project
type ProjectPerformance struct {
	ProjeAdi        string         `json:"project_name"`
	TotalLeads      int            `json:"total_leads"`
	StatusBreakdown map[string]int `json:"status_breakdown"`
	ConvertedLeads  int            `json:"converted_leads"`
	ConversionRate  float64        `json:"conversion_rate"`
}

// AdvancedAudienceAnalysis represents deep dive analysis
type AdvancedAudienceAnalysis struct {
	AudienceName       string                   `json:"audience_name"`
	TotalLeads         int                      `json:"total_leads"`
	ConversionRate     float64                  `json:"conversion_rate"`
	PercentageOfTotal  float64                  `json:"percentage_of_total"`
	StatusBreakdown    map[string]int           `json:"status_breakdown"`
	ProjectBreakdown   map[string]int           `json:"project_breakdown"`
	SourceBreakdown    map[string]int           `json:"source_breakdown"`
	CreativeBreakdown  map[string]int           `json:"creative_breakdown"`
	PersonnelBreakdown map[string]int           `json:"personnel_breakdown"`
	DailyTrend         []DailyLeadCount         `json:"daily_trend"`
	TopPerformers      []AudiencePersonnelStats `json:"top_performers"`
	ProjectPerformance []AudienceProjectStats   `json:"project_performance"`
	ConversionFunnel   []ConversionStage        `json:"conversion_funnel"`
}

type DailyLeadCount struct {
	Date      string `json:"date"`
	LeadCount int    `json:"lead_count"`
	Converted int    `json:"converted"`
}

// AudiencePersonnelStats matches usage in lead_service.go
type AudiencePersonnelStats struct {
	PersonnelName  string  `json:"personnel_name"`
	LeadCount      int     `json:"lead_count"`
	ConvertedLeads int     `json:"converted_leads"`
	ConversionRate float64 `json:"conversion_rate"`
}

type AudienceProjectStats struct {
	ProjectName     string         `json:"project_name"`
	LeadCount       int            `json:"lead_count"`
	ConvertedLeads  int            `json:"converted_leads"`
	ConversionRate  float64        `json:"conversion_rate"`
	StatusBreakdown map[string]int `json:"status_breakdown"`
}

type ConversionStage struct {
	StageName   string  `json:"stage_name"`
	Count       int     `json:"count"`
	Percentage  float64 `json:"percentage"`
	DropoffRate float64 `json:"dropoff_rate"`
}

// ComprehensiveReport represents a full system report
type ComprehensiveReport struct {
	GeneratedAt       time.Time                   `json:"generated_at"`
	TotalLeads        int                         `json:"total_leads"`
	OverallConversion float64                     `json:"overall_conversion"`
	TopSources        []SourcePerformance         `json:"top_sources"`
	TopProjects       []ProjectPerformanceSummary `json:"top_projects"`
	TopPersonnel      []PersonnelPerformance      `json:"top_personnel"`
	AudienceAnalysis  []AdvancedAudienceAnalysis  `json:"audience_analysis"`
	TotalAudiences    int                         `json:"total_audiences"`
}

type SourcePerformance struct {
	SourceName     string  `json:"source_name"`
	TotalLeads     int     `json:"total_leads"`
	ConvertedLeads int     `json:"converted_leads"`
	ConversionRate float64 `json:"conversion_rate"`
}

type ProjectPerformanceSummary struct {
	Project        string  `json:"project"`
	TotalLeads     int     `json:"total_leads"`
	ConvertedLeads int     `json:"converted_leads"`
	ConversionRate float64 `json:"conversion_rate"`
}

type PersonnelPerformance struct {
	Personnel      string  `json:"personnel"`
	TotalLeads     int     `json:"total_leads"`
	ConvertedLeads int     `json:"converted_leads"`
	ConversionRate float64 `json:"conversion_rate"`
}

// CampaignAnalyticsReport represents marketing campaign performance
type CampaignAnalyticsReport struct {
	TotalSpending       float64                `json:"total_spending"`
	TotalLeads          int                    `json:"total_leads"`
	TotalSales          int                    `json:"total_sales"`
	CPC                 float64                `json:"cpc"`
	CPL                 float64                `json:"cpl"`
	CPS                 float64                `json:"cps"`
	ROI                 float64                `json:"roi"`
	ConversionRate      float64                `json:"conversion_rate"`
	Overview            CampaignOverview       `json:"overview"`
	PlatformPerformance []PlatformPerformance  `json:"platform_performance"`
	AudiencePerformance []AudiencePerformance  `json:"audience_performance"`
	TopCampaigns        []TopCampaign          `json:"top_campaigns"`
	SuccessDistribution SuccessDistribution    `json:"success_distribution"`
	Trends              []CampaignTrend        `json:"trends"`
	CostAnalysis        []PlatformCostAnalysis `json:"cost_analysis"`
}

type CampaignOverview struct {
	TotalCampaigns  int     `json:"total_campaigns"`
	ActiveCampaigns int     `json:"active_campaigns"`
	TotalPlatforms  int     `json:"total_platforms"`
	TotalAudiences  int     `json:"total_audiences"`
	TotalLeads      int     `json:"total_leads"`
	SuccessRate     float64 `json:"success_rate"`
	QualityScore    float64 `json:"quality_score"`
}

type PlatformPerformance struct {
	PlatformName   string  `json:"platform_name"`
	Spending       float64 `json:"spending"`
	TotalLeads     int     `json:"total_leads"`
	CPL            float64 `json:"cpl"`
	Conversions    int     `json:"conversions"` // Alias for Sales? Or used separately?
	ROI            float64 `json:"roi"`
	ConversionRate float64 `json:"conversion_rate"`
	// Detailed stats
	Positive     int     `json:"positive"`
	FollowUp     int     `json:"follow_up"`
	Sales        int     `json:"sales"`
	OfficeVisits int     `json:"office_visits"`
	Negative     int     `json:"negative"`
	SuccessRate  float64 `json:"success_rate"`
	QualityScore float64 `json:"quality_score"`
}

type AudiencePerformance struct {
	AudienceName string  `json:"audience_name"`
	PlatformName string  `json:"platform_name"`
	TotalLeads   int     `json:"total_leads"`
	Conversions  int     `json:"conversions"`   // Legacy?
	CPL          float64 `json:"cpl"`           // Legacy?
	CostPerLead  float64 `json:"cost_per_lead"` // Matches usage
	ROI          float64 `json:"roi"`
	// Detailed stats
	Positive     int     `json:"positive"`
	FollowUp     int     `json:"follow_up"`
	Sales        int     `json:"sales"`
	OfficeVisits int     `json:"office_visits"`
	Negative     int     `json:"negative"`
	SuccessRate  float64 `json:"success_rate"`
	QualityScore float64 `json:"quality_score"`
}

type TopCampaign struct {
	PlatformName   string  `json:"platform_name"` // Used as Name/Platform
	AudienceName   string  `json:"audience_name"`
	TotalLeads     int     `json:"total_leads"`
	Sales          int     `json:"sales"`
	CPL            float64 `json:"cpl"`
	ConversionRate float64 `json:"conversion_rate"`
	SuccessScore   float64 `json:"success_score"`
}

type SuccessDistribution struct {
	Positive     int `json:"positive"`
	FollowUp     int `json:"follow_up"`
	Sales        int `json:"sales"`
	OfficeVisits int `json:"office_visits"`
	Negative     int `json:"negative"`
}

type CampaignTrend struct {
	Date         string  `json:"date"`
	Leads        int     `json:"leads"`
	Conversions  int     `json:"conversions"`
	Cost         float64 `json:"cost"`
	Positive     int     `json:"positive"`
	FollowUp     int     `json:"follow_up"`
	Sales        int     `json:"sales"`
	OfficeVisits int     `json:"office_visits"`
	Negative     int     `json:"negative"`
}

// PlatformCostAnalysis represents CPL analysis
type PlatformCostAnalysis struct {
	PlatformName string  `json:"platform_name"`
	TotalCost    float64 `json:"total_cost"`
	TotalLeads   int     `json:"total_leads"`
	CostPerLead  float64 `json:"cost_per_lead"`
	// Project Breakdowns
	SanayiLeads int     `json:"sanayi_leads"`
	SanayiCost  float64 `json:"sanayi_cost"`
	SanayiCPL   float64 `json:"sanayi_cpl"`
	KuyumLeads  int     `json:"kuyum_leads"`
	KuyumCost   float64 `json:"kuyum_cost"`
	KuyumCPL    float64 `json:"kuyum_cpl"`
	InsaatLeads int     `json:"insaat_leads"`
	InsaatCost  float64 `json:"insaat_cost"`
	InsaatCPL   float64 `json:"insaat_cpl"`
}

// FilterOptions provides available filter values
type FilterOptions struct {
	Projects  []string  `json:"projects"`
	Personnel []string  `json:"personnel"`
	Platforms []string  `json:"platforms"`
	Sources   []string  `json:"sources"`
	Audiences []string  `json:"audiences"`
	Cities    []string  `json:"cities"`
	Campaigns []string  `json:"campaigns"`
	LeadTypes []string  `json:"lead_types"`
	DateRange DateRange `json:"date_range"`
}

type DateRange struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}
