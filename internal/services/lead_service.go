package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"leadtrackerpro/internal/models"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// LeadService handles all lead-related business logic
type LeadService struct {
	leads           []models.Lead
	manualSales     []models.ManualSalesEntry
	leadsFilePath   string
	manualSalesPath string
	mutex           sync.RWMutex
}

// ...existing code...

// GetNegativeReasonReport analyzes Dönüş Olumsuzluk Nedeni by project, campaign, audience, etc.
func (s *LeadService) GetNegativeReasonReport(filters map[string]interface{}) (map[string]interface{}, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	// Apply filters first
	allLeads := s.filterLeads(s.leads, filters)

	// Filter leads for those with a negative reason
	var filtered []models.Lead
	for _, lead := range allLeads {
		if lead.DonusOlumsuzlukNedeni != "" {
			filtered = append(filtered, lead)
		}
	}

	// Group and count by project, campaign, audience, and reason
	byProject := make(map[string]map[string]int)
	byCampaign := make(map[string]map[string]int)
	byAudience := make(map[string]map[string]int)
	reasonCounts := make(map[string]int)

	for _, lead := range filtered {
		project := lead.ProjeAdi
		campaign := lead.InfoFormGelisYeri
		audience := lead.InfoFormGelisYeri2
		reason := lead.DonusOlumsuzlukNedeni

		if byProject[project] == nil {
			byProject[project] = make(map[string]int)
		}
		byProject[project][reason]++

		if byCampaign[campaign] == nil {
			byCampaign[campaign] = make(map[string]int)
		}
		byCampaign[campaign][reason]++

		if byAudience[audience] == nil {
			byAudience[audience] = make(map[string]int)
		}
		byAudience[audience][reason]++

		reasonCounts[reason]++
	}

	// Prepare chart data (top 10 reasons)
	type reasonPair struct {
		Reason string
		Count  int
	}
	var pairs []reasonPair
	for k, v := range reasonCounts {
		pairs = append(pairs, reasonPair{k, v})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].Count > pairs[j].Count })
	var labels []string
	var data []int
	for i, p := range pairs {
		if i >= 10 {
			break
		}
		labels = append(labels, p.Reason)
		data = append(data, p.Count)
	}
	chartData := map[string]interface{}{
		"labels": labels,
		"datasets": []map[string]interface{}{
			{
				"label":           "Negative Lead Reasons",
				"data":            data,
				"backgroundColor": "rgba(255, 99, 132, 0.5)",
			},
		},
	}

	// Prepare table data (project, campaign, audience, reason, count)
	tableColumns := []string{"Project", "Campaign", "Audience", "Reason", "Personnel"}
	tableRows := [][]interface{}{}
	for _, lead := range filtered {
		tableRows = append(tableRows, []interface{}{
			lead.ProjeAdi,
			lead.InfoFormGelisYeri,
			lead.InfoFormGelisYeri2,
			lead.DonusOlumsuzlukNedeni,
			lead.AtananPersonel,
		})
	}

	// Insights (top reason, most affected project, etc.)
	var insights []string
	if len(pairs) > 0 {
		insights = append(insights, "Most common negative reason: "+pairs[0].Reason+" ("+fmt.Sprint(pairs[0].Count)+" times)")
	}
	var topProject string
	var topProjectCount int
	for project, reasons := range byProject {
		var sum int
		for _, c := range reasons {
			sum += c
		}
		if sum > topProjectCount {
			topProject = project
			topProjectCount = sum
		}
	}
	if topProject != "" {
		insights = append(insights, "Project with most negative leads: "+topProject+" ("+fmt.Sprint(topProjectCount)+" leads)")
	}

	return map[string]interface{}{
		"chartData": chartData,
		"tableData": map[string]interface{}{
			"columns": tableColumns,
			"rows":    tableRows,
		},
		"insights": insights,
	}, nil
}

// NewLeadService creates a new instance of LeadService
func NewLeadService(leadsPath, manualSalesPath string) *LeadService {
	service := &LeadService{
		leads:           make([]models.Lead, 0),
		manualSales:     make([]models.ManualSalesEntry, 0),
		leadsFilePath:   leadsPath,
		manualSalesPath: manualSalesPath,
	}

	// Try to load leads from file
	if err := service.LoadFromFile(service.leadsFilePath); err != nil {
		fmt.Printf("No existing data file found at %s, starting fresh: %v\n", service.leadsFilePath, err)
	} else {
		fmt.Printf("Loaded %d leads from file %s\n", len(service.leads), service.leadsFilePath)
	}

	// Try to load manual sales from file
	if err := service.LoadManualSalesFromFile(service.manualSalesPath); err != nil {
		fmt.Printf("No existing manual sales file found at %s: %v\n", service.manualSalesPath, err)
	} else {
		fmt.Printf("Loaded %d manual sales from file %s\n", len(service.manualSales), service.manualSalesPath)
	}

	return service
}

// AddLeads adds multiple leads to the service with smart merging
func (s *LeadService) AddLeads(newLeads []models.Lead) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Index existing leads for fast lookup
	// We optimize for Name matching as it's the most common common denominator
	byName := make(map[string]*models.Lead)
	byID := make(map[string]*models.Lead)

	for i := range s.leads {
		l := &s.leads[i]
		if l.MusteriAdiSoyadi != "" {
			norm := strings.ToLower(strings.TrimSpace(l.MusteriAdiSoyadi))
			byName[norm] = l
		}
		if l.MusteriID != "" {
			byID[l.MusteriID] = l
		}
	}

	updatedCount := 0
	addedCount := 0
	duplicatesByID := 0
	duplicatesByName := 0

	for _, lead := range newLeads {
		var match *models.Lead
		matchType := ""

		// 1. Try ID match (Müşteri ID - primary duplicate detection)
		if lead.MusteriID != "" {
			if existing, ok := byID[lead.MusteriID]; ok {
				match = existing
				matchType = "ID"
				duplicatesByID++
			}
		}

		// 2. Try Name match
		if match == nil && lead.MusteriAdiSoyadi != "" {
			norm := strings.ToLower(strings.TrimSpace(lead.MusteriAdiSoyadi))
			if existing, ok := byName[norm]; ok {
				match = existing
				matchType = "Name"
				duplicatesByName++
			}
		}

		if match != nil {
			// Duplicate detected - merge the data
			if matchType == "ID" {
				fmt.Printf("  [DUPLICATE by ID] Müşteri ID: %s - %s (updating existing record)\n", 
					lead.MusteriID, lead.MusteriAdiSoyadi)
			} else {
				fmt.Printf("  [DUPLICATE by Name] %s (updating existing record)\n", 
					lead.MusteriAdiSoyadi)
			}
			
			// Merge Logic
			match.GuncellenmeTarihi = time.Now()

			// Update explicit fields if present in new data and not empty
			if lead.SatisOfisiZiyareti != "" {
				match.SatisOfisiZiyareti = lead.SatisOfisiZiyareti
			}
			if lead.SonGorusmeSonucu != "" {
				match.SonGorusmeSonucu = lead.SonGorusmeSonucu
			}
			if lead.GeriDonusYapildiMi != "" {
				match.GeriDonusYapildiMi = lead.GeriDonusYapildiMi
			}
			if lead.ProjeAdi != "" && match.ProjeAdi == "" {
				match.ProjeAdi = lead.ProjeAdi
			}

			// Also merge other critical fields if they are missing in the original but present in the update
			if match.IletisimID == "" && lead.IletisimID != "" {
				match.IletisimID = lead.IletisimID
			}
			if match.AtananPersonel == "" && lead.AtananPersonel != "" {
				match.AtananPersonel = lead.AtananPersonel
			}
			if match.TalepGelisTarihi == "" && lead.TalepGelisTarihi != "" {
				match.TalepGelisTarihi = lead.TalepGelisTarihi
			}

			updatedCount++
		} else {
			// Add new
			lead.OlusturmaTarihi = time.Now()
			lead.GuncellenmeTarihi = time.Now()
			s.leads = append(s.leads, lead)

			// Add to index to handle duplicates within the same import batch
			newLead := &s.leads[len(s.leads)-1]
			if lead.MusteriAdiSoyadi != "" {
				norm := strings.ToLower(strings.TrimSpace(lead.MusteriAdiSoyadi))
				byName[norm] = newLead
			}
			// Also add to ID index for batch duplicate detection
			if lead.MusteriID != "" {
				byID[lead.MusteriID] = newLead
			}
			addedCount++
		}
	}

	fmt.Printf("\n╔════════════════════════════════════════════════════════════╗\n")
	fmt.Printf("║           LEAD IMPORT SUMMARY                              ║\n")
	fmt.Printf("╠════════════════════════════════════════════════════════════╣\n")
	fmt.Printf("║  ✓ Added new records:              %4d                   ║\n", addedCount)
	fmt.Printf("║  ↻ Updated existing records:       %4d                   ║\n", updatedCount)
	fmt.Printf("║  🔍 Duplicates detected by ID:     %4d                   ║\n", duplicatesByID)
	fmt.Printf("║  🔍 Duplicates detected by Name:   %4d                   ║\n", duplicatesByName)
	fmt.Printf("║  📊 Total leads in system:         %4d                   ║\n", len(s.leads))
	fmt.Printf("╚════════════════════════════════════════════════════════════╝\n\n")

	// Save to file after adding leads
	if err := s.saveToFileUnsafe(s.leadsFilePath); err != nil {
		fmt.Printf("Warning: Failed to save leads to file: %v\n", err)
	}

	return nil
}

// GetLeads returns paginated leads with optional filtering
func (s *LeadService) GetLeads(page, pageSize int, filters map[string]interface{}) ([]models.Lead, *models.Pagination, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	// Apply filters
	filteredLeads := s.filterLeads(s.leads, filters)

	// Calculate pagination
	total := len(filteredLeads)
	totalPages := (total + pageSize - 1) / pageSize

	// Calculate offset
	offset := (page - 1) * pageSize
	if offset > total {
		offset = total
	}

	// Calculate end
	end := offset + pageSize
	if end > total {
		end = total
	}

	// Get paginated results
	var result []models.Lead
	if offset < total {
		result = filteredLeads[offset:end]
	}

	pagination := &models.Pagination{
		Page:     page,
		PageSize: pageSize,
		Total:    total,
		Pages:    totalPages,
	}

	return result, pagination, nil
}

// GetLead returns a single lead by ID
func (s *LeadService) GetLead(id string) (*models.Lead, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	for _, lead := range s.leads {
		if lead.MusteriID == id {
			return &lead, nil
		}
	}

	return nil, errors.New("lead not found")
}

// UpdateLead updates an existing lead
func (s *LeadService) UpdateLead(id string, updatedLead models.Lead) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for i, lead := range s.leads {
		if lead.MusteriID == id {
			updatedLead.MusteriID = id
			updatedLead.OlusturmaTarihi = lead.OlusturmaTarihi
			updatedLead.GuncellenmeTarihi = time.Now()
			s.leads[i] = updatedLead

			// Save changes to file
			if err := s.saveToFileUnsafe(s.leadsFilePath); err != nil {
				fmt.Printf("Warning: Failed to save leads to file: %v\n", err)
			}
			return nil
		}
	}

	return errors.New("lead not found")
}

// DeleteLead removes a lead by ID
func (s *LeadService) DeleteLead(id string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for i, lead := range s.leads {
		if lead.MusteriID == id {
			s.leads = append(s.leads[:i], s.leads[i+1:]...)
			return nil
		}
	}

	return errors.New("lead not found")
}

// DeleteAllLeads deletes all leads
func (s *LeadService) DeleteAllLeads() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.leads = make([]models.Lead, 0)

	// Save the empty state to file
	if err := s.saveToFileUnsafe(s.leadsFilePath); err != nil {
		return fmt.Errorf("failed to save empty state: %v", err)
	}

	return nil
}

// GetKPIStats returns KPI statistics
func (s *LeadService) GetKPIStats(filters map[string]interface{}) (*models.StatsSummary, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	filteredLeads := s.filterLeads(s.leads, filters)

	if len(filteredLeads) == 0 {
		return &models.StatsSummary{}, nil
	}

	stats := &models.StatsSummary{
		TotalLeads: len(filteredLeads),
	}

	var activePersonnel = make(map[string]bool)
	var processedLeads int
	var activeCampaigns = make(map[string]bool)

	for _, lead := range filteredLeads {
		// Active personnel
		if lead.AtananPersonel != "" {
			activePersonnel[lead.AtananPersonel] = true
		}

		// Count processed leads (those with status "Evet")
		if lead.GeriDonusYapildiMi == "Evet" {
			processedLeads++
		}

		// Active campaigns (based on InfoFormGelisYeri2)
		if lead.InfoFormGelisYeri2 != "" {
			activeCampaigns[lead.InfoFormGelisYeri2] = true
		}
	}

	// Calculate metrics
	stats.AvgResponseTime = "N/A"
	if len(filteredLeads) > 0 {
		stats.ConversionRate = float64(processedLeads) / float64(len(filteredLeads)) * 100
	}

	stats.TotalSales = processedLeads
	stats.TotalRevenue = 0 // Will be calculated when we have sales data
	stats.AvgLeadScore = 0 // Will be calculated when we have lead scoring
	stats.ActiveCampaigns = len(activeCampaigns)
	stats.PendingFollowUps = 0 // Will be calculated when we have follow-up dates

	return stats, nil
}

// GetAudienceAnalysis returns audience analysis grouped by InfoFormGelisYeri2
func (s *LeadService) GetAudienceAnalysis(filters map[string]interface{}) ([]models.AudienceAnalysis, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	filteredLeads := s.filterLeads(s.leads, filters)
	audienceMap := make(map[string][]models.Lead)

	// Group by InfoFormGelisYeri2 (Target Audience)
	for _, lead := range filteredLeads {
		key := lead.InfoFormGelisYeri2
		if key == "" {
			key = "Belirtilmemiş"
		}
		audienceMap[key] = append(audienceMap[key], lead)
	}

	var results []models.AudienceAnalysis
	totalLeads := len(filteredLeads)

	for audience, leads := range audienceMap {
		analysis := models.AudienceAnalysis{
			InfoFormGelisYeri2: audience,
			TotalLeads:         len(leads),
			OutcomeBreakdown:   make(map[string]int),
		}

		var conversions int

		// Analyze each lead in this audience
		for _, lead := range leads {
			// Outcome breakdown based on GeriDonusYapildiMi
			outcome := lead.GeriDonusYapildiMi
			if outcome == "" {
				outcome = "Belirtilmemiş"
			}
			analysis.OutcomeBreakdown[outcome]++

			// Conversions (when contact was successful)
			if lead.GeriDonusYapildiMi == "Evet" {
				conversions++
			}
		}

		// Calculate metrics
		if len(leads) > 0 {
			analysis.ConversionRate = float64(conversions) / float64(len(leads)) * 100
		}

		analysis.AvgResponseTime = 0 // Will be calculated when we have timing data
		analysis.TotalRevenue = 0    // Will be calculated when we have revenue data

		if totalLeads > 0 {
			analysis.PercentageOfTotal = float64(len(leads)) / float64(totalLeads) * 100
		}

		results = append(results, analysis)
	}

	// Sort by total leads descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].TotalLeads > results[j].TotalLeads
	})

	return results, nil
}

// GetPersonnelAnalysis returns personnel performance analysis
func (s *LeadService) GetPersonnelAnalysis(filters map[string]interface{}) ([]models.PersonelAnalysis, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	filteredLeads := s.filterLeads(s.leads, filters)
	personnelMap := make(map[string][]models.Lead)

	// Group by personnel
	for _, lead := range filteredLeads {
		key := lead.AtananPersonel
		if key == "" {
			key = "Atanmamış"
		}
		personnelMap[key] = append(personnelMap[key], lead)
	}

	var results []models.PersonelAnalysis

	for personnel, leads := range personnelMap {
		analysis := models.PersonelAnalysis{
			PersonelAdi: personnel,
			TotalLeads:  len(leads),
		}

		var conversions int

		for _, lead := range leads {
			// Conversions (successful contacts)
			if lead.GeriDonusYapildiMi == "Evet" {
				conversions++
			}
		}

		// Calculate metrics
		analysis.ConvertedLeads = conversions
		if len(leads) > 0 {
			analysis.ConversionRate = float64(conversions) / float64(len(leads)) * 100
		}

		analysis.AvgResponseTime = 0 // Will be calculated when timing data is available
		analysis.TotalRevenue = 0    // Will be calculated when revenue data is available
		analysis.AvgFollowUpDays = 0 // Will be calculated when follow-up data is available
		analysis.PendingLeads = 0    // Will be calculated when follow-up dates are available

		results = append(results, analysis)
	}

	// Sort by conversion rate descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].ConversionRate > results[j].ConversionRate
	})

	return results, nil
}

// GetStatusAnalysis returns status breakdown analysis
func (s *LeadService) GetStatusAnalysis(filters map[string]interface{}) ([]models.StatusAnalysis, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	filteredLeads := s.filterLeads(s.leads, filters)
	statusMap := make(map[string][]models.Lead)

	// Group by status using GenerateStatus() for consistency
	for _, lead := range filteredLeads {
		status := lead.GenerateStatus()
		if status == "" {
			status = "Olumsuz"
		}
		statusMap[status] = append(statusMap[status], lead)
	}

	var results []models.StatusAnalysis
	totalLeads := len(filteredLeads)

	for status, leads := range statusMap {
		analysis := models.StatusAnalysis{
			Status:  status,
			Count:   len(leads),
			Revenue: 0, // Will be calculated when revenue data is available
		}

		if totalLeads > 0 {
			analysis.Percentage = float64(len(leads)) / float64(totalLeads) * 100
		}

		results = append(results, analysis)
	}

	// Sort by count descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].Count > results[j].Count
	})

	return results, nil
}

// GetSalesPersonReport returns detailed sales person performance analysis
func (s *LeadService) GetSalesPersonReport(filters map[string]interface{}) ([]models.SalesPersonReport, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	filteredLeads := s.filterLeads(s.leads, filters)
	salesPersonMap := make(map[string][]models.Lead)

	// Group leads by sales person
	for _, lead := range filteredLeads {
		personel := lead.AtananPersonel
		if personel == "" {
			personel = "Atanmamış"
		}
		salesPersonMap[personel] = append(salesPersonMap[personel], lead)
	}

	var reports []models.SalesPersonReport

	for personel, leads := range salesPersonMap {
		report := models.SalesPersonReport{
			PersonelAdi:      personel,
			TotalLeads:       len(leads),
			StatusBreakdown:  make(map[string]int),
			ProjectBreakdown: make(map[string]int),
			ProjectStats:     make([]models.ProjectPerformance, 0),
		}

		var convertedLeads int
		projectLeadsMap := make(map[string][]models.Lead)

		// Analyze each lead
		for _, lead := range leads {
			// Status breakdown - use the new real status field
			status := lead.GenerateStatus()
			if status == "" {
				status = "Belirtilmemiş"
			}
			report.StatusBreakdown[status]++

			// Project breakdown
			project := lead.ProjeAdi
			if project == "" {
				project = "Belirtilmemiş"
			}
			report.ProjectBreakdown[project]++

			// Group by project for detailed stats
			projectLeadsMap[project] = append(projectLeadsMap[project], lead)

			// Count conversions - sales are real conversions
			if status == "Satış Yapıldı" {
				convertedLeads++
			}
		}

		// Calculate overall conversion rate
		if len(leads) > 0 {
			report.ConversionRate = float64(convertedLeads) / float64(len(leads)) * 100
		}

		// Generate project-specific performance stats
		for projectName, projectLeads := range projectLeadsMap {
			projectPerf := models.ProjectPerformance{
				ProjeAdi:        projectName,
				TotalLeads:      len(projectLeads),
				StatusBreakdown: make(map[string]int),
			}

			var projectConversions int
			for _, lead := range projectLeads {
				status := lead.GenerateStatus()
				if status == "" {
					status = "Belirtilmemiş"
				}
				projectPerf.StatusBreakdown[status]++

				if status == "Satış Yapıldı" {
					projectConversions++
				}
			}

			projectPerf.ConvertedLeads = projectConversions
			if len(projectLeads) > 0 {
				projectPerf.ConversionRate = float64(projectConversions) / float64(len(projectLeads)) * 100
			}

			report.ProjectStats = append(report.ProjectStats, projectPerf)
		}

		// Sort project stats by total leads descending
		sort.Slice(report.ProjectStats, func(i, j int) bool {
			return report.ProjectStats[i].TotalLeads > report.ProjectStats[j].TotalLeads
		})

		reports = append(reports, report)
	}

	// Sort by total leads descending
	sort.Slice(reports, func(i, j int) bool {
		return reports[i].TotalLeads > reports[j].TotalLeads
	})

	return reports, nil
}

// GetAdvancedAudienceAnalysis returns comprehensive audience analysis with detailed breakdowns
func (s *LeadService) GetAdvancedAudienceAnalysis(filters map[string]interface{}) ([]models.AdvancedAudienceAnalysis, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	filteredLeads := s.filterLeads(s.leads, filters)
	audienceMap := make(map[string][]models.Lead)

	// Group leads by audience (InfoFormGelisYeri2)
	for _, lead := range filteredLeads {
		audience := lead.InfoFormGelisYeri2
		if audience == "" {
			audience = "Belirtilmemiş"
		}
		audienceMap[audience] = append(audienceMap[audience], lead)
	}

	var results []models.AdvancedAudienceAnalysis
	totalLeads := len(filteredLeads)

	for audienceName, audienceLeads := range audienceMap {
		analysis := models.AdvancedAudienceAnalysis{
			AudienceName:       audienceName,
			TotalLeads:         len(audienceLeads),
			StatusBreakdown:    make(map[string]int),
			ProjectBreakdown:   make(map[string]int),
			SourceBreakdown:    make(map[string]int),
			CreativeBreakdown:  make(map[string]int),
			PersonnelBreakdown: make(map[string]int),
			DailyTrend:         make([]models.DailyLeadCount, 0),
			TopPerformers:      make([]models.AudiencePersonnelStats, 0),
			ProjectPerformance: make([]models.AudienceProjectStats, 0),
			ConversionFunnel:   make([]models.ConversionStage, 0),
		}

		if totalLeads > 0 {
			analysis.PercentageOfTotal = float64(len(audienceLeads)) / float64(totalLeads) * 100
		}

		var convertedLeads int
		dailyCount := make(map[string]models.DailyLeadCount)
		personnelStats := make(map[string]*models.AudiencePersonnelStats)
		projectStats := make(map[string]*models.AudienceProjectStats)

		// Analyze each lead in this audience
		for _, lead := range audienceLeads {
			// Status breakdown
			status := lead.GeriDonusYapildiMi
			if status == "" {
				status = "Belirtilmemiş"
			}
			analysis.StatusBreakdown[status]++

			// Project breakdown
			project := lead.ProjeAdi
			if project == "" {
				project = "Belirtilmemiş"
			}
			analysis.ProjectBreakdown[project]++

			// Source breakdown
			source := lead.IlkMusteriKaynagi
			if source == "" {
				source = "Belirtilmemiş"
			}
			analysis.SourceBreakdown[source]++

			// Creative breakdown (InfoFormGelisYeri3)
			creative := lead.InfoFormGelisYeri3
			if creative == "" {
				creative = "Belirtilmemiş"
			}
			analysis.CreativeBreakdown[creative]++

			// Personnel breakdown
			personnel := lead.AtananPersonel
			if personnel == "" {
				personnel = "Atanmamış"
			}
			analysis.PersonnelBreakdown[personnel]++

			// Count conversions
			if status == "Evet" {
				convertedLeads++
			}

			// Daily trend analysis
			date := lead.TalepGelisTarihi
			if date == "" {
				date = "Bilinmiyor"
			}
			if daily, exists := dailyCount[date]; exists {
				daily.LeadCount++
				if status == "Evet" {
					daily.Converted++
				}
				dailyCount[date] = daily
			} else {
				converted := 0
				if status == "Evet" {
					converted = 1
				}
				dailyCount[date] = models.DailyLeadCount{
					Date:      date,
					LeadCount: 1,
					Converted: converted,
				}
			}

			// Personnel performance tracking
			if personnel != "Atanmamış" {
				if stats, exists := personnelStats[personnel]; exists {
					stats.LeadCount++
					if status == "Evet" {
						stats.ConvertedLeads++
					}
				} else {
					converted := 0
					if status == "Evet" {
						converted = 1
					}
					personnelStats[personnel] = &models.AudiencePersonnelStats{
						PersonnelName:  personnel,
						LeadCount:      1,
						ConvertedLeads: converted,
					}
				}
			}

			// Project performance tracking
			if project != "Belirtilmemiş" {
				if stats, exists := projectStats[project]; exists {
					stats.LeadCount++
					if status == "Evet" {
						stats.ConvertedLeads++
					}
					stats.StatusBreakdown[status]++
				} else {
					converted := 0
					if status == "Evet" {
						converted = 1
					}
					projectStats[project] = &models.AudienceProjectStats{
						ProjectName:     project,
						LeadCount:       1,
						ConvertedLeads:  converted,
						StatusBreakdown: map[string]int{status: 1},
					}
				}
			}
		}

		// Calculate conversion rate
		if len(audienceLeads) > 0 {
			analysis.ConversionRate = float64(convertedLeads) / float64(len(audienceLeads)) * 100
		}

		// Build daily trend
		for _, daily := range dailyCount {
			analysis.DailyTrend = append(analysis.DailyTrend, daily)
		}

		// Build top performers
		for _, stats := range personnelStats {
			if stats.LeadCount > 0 {
				stats.ConversionRate = float64(stats.ConvertedLeads) / float64(stats.LeadCount) * 100
			}
			analysis.TopPerformers = append(analysis.TopPerformers, *stats)
		}

		// Sort top performers by conversion rate
		sort.Slice(analysis.TopPerformers, func(i, j int) bool {
			return analysis.TopPerformers[i].ConversionRate > analysis.TopPerformers[j].ConversionRate
		})

		// Build project performance
		for _, stats := range projectStats {
			if stats.LeadCount > 0 {
				stats.ConversionRate = float64(stats.ConvertedLeads) / float64(stats.LeadCount) * 100
			}
			analysis.ProjectPerformance = append(analysis.ProjectPerformance, *stats)
		}

		// Sort project performance by lead count
		sort.Slice(analysis.ProjectPerformance, func(i, j int) bool {
			return analysis.ProjectPerformance[i].LeadCount > analysis.ProjectPerformance[j].LeadCount
		})

		// Build conversion funnel
		analysis.ConversionFunnel = s.buildConversionFunnel(analysis.StatusBreakdown, len(audienceLeads))

		results = append(results, analysis)
	}

	// Sort results by total leads descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].TotalLeads > results[j].TotalLeads
	})

	return results, nil
}

// buildConversionFunnel creates a conversion funnel from status breakdown
func (s *LeadService) buildConversionFunnel(statusBreakdown map[string]int, totalLeads int) []models.ConversionStage {
	// Define funnel stages in order
	stageOrder := []string{"Belirtilmemiş", "Hayır", "Evet"}

	var funnel []models.ConversionStage
	var previousCount int = totalLeads

	for i, stage := range stageOrder {
		count := statusBreakdown[stage]
		percentage := float64(count) / float64(totalLeads) * 100

		var dropoffRate float64
		if i > 0 && previousCount > 0 {
			dropoffRate = float64(previousCount-count) / float64(previousCount) * 100
		}

		funnel = append(funnel, models.ConversionStage{
			StageName:   stage,
			Count:       count,
			Percentage:  percentage,
			DropoffRate: dropoffRate,
		})

		if count > 0 {
			previousCount = count
		}
	}

	return funnel
}

// GetComprehensiveReport generates a complete analysis report
func (s *LeadService) GetComprehensiveReport(filters map[string]interface{}) (*models.ComprehensiveReport, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	filteredLeads := s.filterLeads(s.leads, filters)

	report := &models.ComprehensiveReport{
		GeneratedAt:  time.Now(),
		TotalLeads:   len(filteredLeads),
		TopSources:   make([]models.SourcePerformance, 0),
		TopProjects:  make([]models.ProjectPerformanceSummary, 0),
		TopPersonnel: make([]models.PersonnelPerformance, 0),
	}

	if len(filteredLeads) == 0 {
		return report, nil
	}

	// Get audience analysis
	audienceAnalysis, err := s.GetAdvancedAudienceAnalysis(filters)
	if err != nil {
		return nil, err
	}
	report.AudienceAnalysis = audienceAnalysis
	report.TotalAudiences = len(audienceAnalysis)

	// Calculate overall conversion
	var totalConverted int
	for _, lead := range filteredLeads {
		if lead.GeriDonusYapildiMi == "Evet" {
			totalConverted++
		}
	}
	if len(filteredLeads) > 0 {
		report.OverallConversion = float64(totalConverted) / float64(len(filteredLeads)) * 100
	}

	// Analyze sources
	sourceStats := make(map[string]*models.SourcePerformance)
	for _, lead := range filteredLeads {
		source := lead.IlkMusteriKaynagi
		if source == "" {
			source = "Belirtilmemiş"
		}

		if stats, exists := sourceStats[source]; exists {
			stats.TotalLeads++
			if lead.GeriDonusYapildiMi == "Evet" {
				stats.ConvertedLeads++
			}
		} else {
			converted := 0
			if lead.GeriDonusYapildiMi == "Evet" {
				converted = 1
			}
			sourceStats[source] = &models.SourcePerformance{
				SourceName:     source,
				TotalLeads:     1,
				ConvertedLeads: converted,
			}
		}
	}

	// Build top sources
	for _, stats := range sourceStats {
		if stats.TotalLeads > 0 {
			stats.ConversionRate = float64(stats.ConvertedLeads) / float64(stats.TotalLeads) * 100
		}
		report.TopSources = append(report.TopSources, *stats)
	}

	// Sort by conversion rate
	sort.Slice(report.TopSources, func(i, j int) bool {
		return report.TopSources[i].ConversionRate > report.TopSources[j].ConversionRate
	})

	return report, nil
}

// GetFilterOptions returns available filter options
func (s *LeadService) GetFilterOptions() (*models.FilterOptions, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	options := &models.FilterOptions{
		Projects:  make([]string, 0),
		Personnel: make([]string, 0),
		Platforms: make([]string, 0),
		Sources:   make([]string, 0),
		Audiences: make([]string, 0),
		Cities:    make([]string, 0),
		Campaigns: make([]string, 0),
		LeadTypes: make([]string, 0),
	}

	projectSet := make(map[string]bool)
	personnelSet := make(map[string]bool)
	platformSet := make(map[string]bool)
	sourceSet := make(map[string]bool)
	audienceSet := make(map[string]bool)
	leadTypeSet := make(map[string]bool)

	for _, lead := range s.leads {
		// Collect unique values
		if lead.ProjeAdi != "" {
			projectSet[lead.ProjeAdi] = true
		}
		if lead.AtananPersonel != "" {
			personnelSet[lead.AtananPersonel] = true
		}
		// Platforms are from IlkMusteriKaynagi
		if lead.IlkMusteriKaynagi != "" {
			platformSet[lead.IlkMusteriKaynagi] = true
		}
		// Sources/Campaigns are from InfoFormGelisYeri
		if lead.InfoFormGelisYeri != "" {
			sourceSet[lead.InfoFormGelisYeri] = true
		}
		// Audiences are from InfoFormGelisYeri2
		if lead.InfoFormGelisYeri2 != "" {
			audienceSet[lead.InfoFormGelisYeri2] = true
		}
		if lead.SatilikKiralik != "" {
			leadTypeSet[lead.SatilikKiralik] = true
		}
	}

	// Convert sets to slices
	for project := range projectSet {
		options.Projects = append(options.Projects, project)
	}
	for personnel := range personnelSet {
		options.Personnel = append(options.Personnel, personnel)
	}
	for platform := range platformSet {
		options.Platforms = append(options.Platforms, platform)
	}
	for source := range sourceSet {
		options.Sources = append(options.Sources, source)
		options.Campaigns = append(options.Campaigns, source)
	}
	for audience := range audienceSet {
		options.Audiences = append(options.Audiences, audience)
	}

	// Create LeadTypes slice from the set
	leadTypes := make([]string, 0)
	for leadType := range leadTypeSet {
		leadTypes = append(leadTypes, leadType)
	}

	// Assign leadTypes to options
	options.LeadTypes = leadTypes

	// Sort all slices
	sort.Strings(options.Projects)
	sort.Strings(options.Personnel)
	sort.Strings(options.Platforms)
	sort.Strings(options.Sources)
	sort.Strings(options.Audiences)
	sort.Strings(options.LeadTypes)
	sort.Strings(options.Campaigns)

	// Use current date for date range since dates are stored as strings
	now := time.Now()
	options.DateRange = models.DateRange{
		StartDate: now.AddDate(0, -1, 0), // Last month
		EndDate:   now,
	}

	return options, nil
}

// SaveToFile saves leads to a JSON file
func (s *LeadService) SaveToFile(filename string) error {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	return s.saveToFileUnsafe(filename)
}

// saveToFileUnsafe saves without acquiring mutex (for internal use)
func (s *LeadService) saveToFileUnsafe(filename string) error {
	data, err := json.Marshal(s.leads)
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// LoadFromFile loads leads from a JSON file
func (s *LeadService) LoadFromFile(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	return json.Unmarshal(data, &s.leads)
}

// PatchLead updates specific fields of a lead record (Partial Update)
func (s *LeadService) PatchLead(updatedLead models.Lead) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	found := false
	for i, l := range s.leads {
		// Match by ID if present, otherwise fallback to Name+Phone (risky but needed if no IDs)
		match := false
		if updatedLead.MusteriID != "" && l.MusteriID == updatedLead.MusteriID {
			match = true
		} else if updatedLead.MusteriID == "" && l.MusteriAdiSoyadi == updatedLead.MusteriAdiSoyadi {
			// Fallback match: Name only
			match = true
		}

		if match {
			if updatedLead.MusteriAdiSoyadi != "" {
				s.leads[i].MusteriAdiSoyadi = updatedLead.MusteriAdiSoyadi
			}
			if updatedLead.AtananPersonel != "" {
				s.leads[i].AtananPersonel = updatedLead.AtananPersonel
			}
			// Allow clearing notes if needed, but for now typical consistent behavior
			if updatedLead.SonGorusmeNotu != "" {
				s.leads[i].SonGorusmeNotu = updatedLead.SonGorusmeNotu
			}
			if updatedLead.SonGorusmeSonucu != "" {
				s.leads[i].SonGorusmeSonucu = updatedLead.SonGorusmeSonucu
			}

			s.leads[i].GuncellenmeTarihi = time.Now()
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("lead not found")
	}

	// Use the same saving mechanism as existing UpdateLead (which seems to use saveToFileUnsafe with hardcoded path)
	return s.saveToFileUnsafe("leads_data.json")
}

// Helper methods

func (s *LeadService) filterLeads(leads []models.Lead, filters map[string]interface{}) []models.Lead {
	if len(filters) == 0 {
		return leads
	}

	var filtered []models.Lead

	for _, lead := range leads {
		if s.matchesFilters(lead, filters) {
			filtered = append(filtered, lead)
		}
	}

	return filtered
}

func (s *LeadService) matchesFilters(lead models.Lead, filters map[string]interface{}) bool {
	for key, value := range filters {
		switch key {
		case "project":
			if v, ok := value.(string); ok && v != "" {
				// Support comma-separated values for multiple projects
				projectFilters := strings.Split(v, ",")
				matched := false
				for _, filter := range projectFilters {
					if strings.TrimSpace(filter) != "" && strings.EqualFold(lead.ProjeAdi, strings.TrimSpace(filter)) {
						matched = true
						break
					}
				}
				if !matched {
					return false
				}
			}
		case "personnel":
			if v, ok := value.(string); ok && v != "" {
				// Support comma-separated values for multiple personnel
				personnelFilters := strings.Split(v, ",")
				matched := false
				for _, filter := range personnelFilters {
					if strings.TrimSpace(filter) != "" && strings.EqualFold(lead.AtananPersonel, strings.TrimSpace(filter)) {
						matched = true
						break
					}
				}
				if !matched {
					return false
				}
			}
		case "platform":
			if v, ok := value.(string); ok && v != "" {
				if !strings.EqualFold(lead.IlkMusteriKaynagi, v) {
					return false
				}
			}
		case "source":
			if v, ok := value.(string); ok && v != "" {
				// Support comma-separated values for multiple sources (campaigns from InfoFormGelisYeri)
				sourceFilters := strings.Split(v, ",")
				matched := false
				for _, filter := range sourceFilters {
					if strings.TrimSpace(filter) != "" && strings.EqualFold(lead.InfoFormGelisYeri, strings.TrimSpace(filter)) {
						matched = true
						break
					}
				}
				if !matched {
					return false
				}
			}
		case "audience":
			if v, ok := value.(string); ok && v != "" {
				// Support comma-separated values for multiple audiences
				audienceFilters := strings.Split(v, ",")
				matched := false
				for _, filter := range audienceFilters {
					if strings.TrimSpace(filter) != "" && strings.EqualFold(lead.InfoFormGelisYeri2, strings.TrimSpace(filter)) {
						matched = true
						break
					}
				}
				if !matched {
					return false
				}
			}
		case "lead_type":
			if v, ok := value.(string); ok && v != "" {
				// Support comma-separated values for multiple lead types
				leadTypeFilters := strings.Split(v, ",")
				matched := false
				for _, filter := range leadTypeFilters {
					filter = strings.TrimSpace(strings.ToLower(filter))

					// Normalize lead type same as in report generation
					rawType := strings.TrimSpace(lead.SatilikKiralik)
					if rawType == "" || strings.Contains(strings.ToLower(rawType), "belirtilm") {
						rawType = "Satılık"
					}
					leadType := strings.ToLower(rawType)

					// Default fallback for any other non-kiralik values if needed,
					// but the above covers the main discrepancies.
					// Ensure we interpret 'sat' as Satılık even if it's implicit
					if !strings.Contains(leadType, "kir") && !strings.Contains(leadType, "sat") {
						leadType = "satılık"
					}

					// Check for "satilik" or "kiralik" specifically if filter matches
					if filter == "satılık" || filter == "satilik" {
						if strings.Contains(leadType, "sat") {
							matched = true
							break
						}
					} else if filter == "kiralık" || filter == "kiralik" {
						if strings.Contains(leadType, "kir") {
							matched = true
							break
						}
					} else {
						// Fallback to direct comparison
						if strings.EqualFold(lead.SatilikKiralik, filter) {
							matched = true
							break
						}
					}
				}
				if !matched {
					return false
				}
			}
		case "status":
			if v, ok := value.(string); ok && v != "" {
				leadStatus := strings.ToLower(strings.TrimSpace(lead.GenerateStatus()))
				filterStatus := strings.ToLower(strings.TrimSpace(v))

				// Map filter values to actual status patterns
				switch filterStatus {
				case "olumlu":
					if !strings.Contains(leadStatus, "olumlu") && leadStatus != "evet" {
						return false
					}
				case "takip":
					if !strings.Contains(leadStatus, "takip") {
						return false
					}
				case "satis":
					if !strings.Contains(leadStatus, "satış") && !strings.Contains(leadStatus, "satis") && !strings.Contains(leadStatus, "randevu") {
						return false
					}
				case "olumsuz":
					if !strings.Contains(leadStatus, "olumsuz") && leadStatus != "hayır" && leadStatus != "hayir" {
						return false
					}
				default:
					// Direct match
					if leadStatus != filterStatus {
						return false
					}
				}
			}
		case "date_from":
			if v, ok := value.(string); ok && v != "" {
				// Parse filter date (YYYY-MM-DD format)
				filterDate, err := time.Parse("2006-01-02", v)
				if err != nil {
					continue // Skip invalid date filter
				}

				// Parse lead date (DD.MM.YYYY format)
				leadDateStr := strings.TrimSpace(lead.TalepGelisTarihi)
				if leadDateStr != "" {
					leadDate, err := time.Parse("02.01.2006", leadDateStr)
					if err == nil && leadDate.Before(filterDate) {
						return false
					}
				}
			}
		case "date_to":
			if v, ok := value.(string); ok && v != "" {
				// Parse filter date (YYYY-MM-DD format)
				filterDate, err := time.Parse("2006-01-02", v)
				if err != nil {
					continue // Skip invalid date filter
				}

				// Parse lead date (DD.MM.YYYY format)
				leadDateStr := strings.TrimSpace(lead.TalepGelisTarihi)
				if leadDateStr != "" {
					leadDate, err := time.Parse("02.01.2006", leadDateStr)
					if err == nil && leadDate.After(filterDate) {
						return false
					}
				}
			}
		case "negative_reason":
			if v, ok := value.(string); ok && v != "" {
				if !strings.EqualFold(lead.DonusOlumsuzlukNedeni, v) {
					return false
				}
			}
		}
	}

	return true
}

// AddLead adds a new lead to the service
func (s *LeadService) AddLead(lead *models.Lead) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Generate ID
	lead.MusteriID = fmt.Sprintf("%d", len(s.leads)+1)
	lead.IletisimID = lead.MusteriID

	// Set timestamps
	lead.OlusturmaTarihi = time.Now()
	lead.GuncellenmeTarihi = time.Now()

	// Add to leads slice
	s.leads = append(s.leads, *lead)

	// Save to file after adding lead
	if err := s.saveToFileUnsafe("leads_data.json"); err != nil {
		fmt.Printf("Warning: Failed to save leads to file: %v\n", err)
	}

	return nil
}

// ClearAllLeads removes all leads from the service
func (s *LeadService) ClearAllLeads() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Clear the leads slice
	s.leads = make([]models.Lead, 0)

	// Save empty state to file
	if err := s.saveToFileUnsafe("leads_data.json"); err != nil {
		fmt.Printf("Warning: Failed to save empty state to file: %v\n", err)
		return err
	}

	fmt.Printf("Cleared all leads from service\n")
	return nil
}

// GetAllLeads returns all leads without pagination or filters
func (s *LeadService) GetAllLeads() ([]models.Lead, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	// Return a copy of all leads
	leadsCopy := make([]models.Lead, len(s.leads))
	copy(leadsCopy, s.leads)

	return leadsCopy, nil
}

// GetFilteredLeads returns filtered leads with pagination
func (s *LeadService) GetFilteredLeads(filters map[string]interface{}, offset, limit int) []models.Lead {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	filtered := s.filterLeads(s.leads, filters)

	// Apply pagination
	if offset > 0 || limit > 0 {
		start := offset
		if start > len(filtered) {
			start = len(filtered)
		}

		end := len(filtered)
		if limit > 0 && start+limit < len(filtered) {
			end = start + limit
		}

		return filtered[start:end]
	}

	return filtered
}

// GetCampaignAnalytics returns comprehensive campaign analytics data
func (s *LeadService) GetCampaignAnalytics(filters map[string]interface{}) (*models.CampaignAnalyticsReport, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	filteredLeads := s.filterLeads(s.leads, filters)

	if len(filteredLeads) == 0 {
		return &models.CampaignAnalyticsReport{
			Overview:            models.CampaignOverview{},
			PlatformPerformance: []models.PlatformPerformance{},
			AudiencePerformance: []models.AudiencePerformance{},
			TopCampaigns:        []models.TopCampaign{},
			SuccessDistribution: models.SuccessDistribution{},
			Trends:              []models.CampaignTrend{},
		}, nil
	}

	// Group data by platform (İlk Müşteri Kaynağı)
	platformStats := make(map[string]*models.PlatformPerformance)

	// Group data by audience (İnfo Form Geliş Yeri 2) + platform combination
	audienceStats := make(map[string]*models.AudiencePerformance)

	// Overall success counters
	var totalPositive, totalFollowUp, totalSales, totalNegative int
	var totalOfficeVisits int
	platformSet := make(map[string]bool)
	audienceSet := make(map[string]bool)

	for _, lead := range filteredLeads {
		platform := lead.IlkMusteriKaynagi
		if platform == "" {
			platform = "Belirtilmemiş"
		}
		platformSet[platform] = true

		audience := lead.InfoFormGelisYeri2
		if audience == "" {
			audience = "Belirtilmemiş"
		}
		audienceSet[audience] = true

		// Determine success category based on status - apply strict rules:
		// - Sales only when SonGorusmeSonucu equals exactly "Satış" (or common encoding variants)
		// - "Satış Ofisi Ziyareti" is a separate office-visit outcome
		// - Follow-ups are grouped by a defined set
		status := strings.TrimSpace(lead.GenerateStatus())
		var isPositive, isFollowUp, isSales, isNegative, isOfficeVisit bool

		// Normalize for comparisons (but keep exact-match intent for sales)
		lowerStatus := strings.ToLower(status)

		// Exact sales matching (handle a couple of likely encoding variants)
		if status == "Satış" || status == "SatÄ±ÅŸ" || strings.EqualFold(status, "Satis") {
			isSales = true
			totalSales++
		} else if status == "Satış Ofisi Ziyareti" || status == "SatÄ±ÅŸ Ofisi Ziyareti" || strings.EqualFold(status, "Satis Ofisi Ziyareti") || status == "Satış Ofisi Ziy." || status == "SatÄ±ÅŸ Ofisi Ziy." || strings.Contains(status, "Ziyaret") {
			// Office visit: track separately (do not count as 'Sales')
			isOfficeVisit = true
			totalOfficeVisits++
		} else {
			// Follow-up statuses (case-insensitive matches)
			followUpCandidates := []string{"randevu", "takip edilecek", "bilgi verildi - tekrar aranacak", "potansiyel takipte", "potansiyel takip"}
			matchedFollow := false
			for _, f := range followUpCandidates {
				if strings.Contains(lowerStatus, f) {
					matchedFollow = true
					break
				}
			}
			if matchedFollow {
				isFollowUp = true
				totalFollowUp++
			} else if strings.Contains(lowerStatus, "müsait") || strings.Contains(lowerStatus, "musait") || strings.Contains(lowerStatus, "olumlu") || strings.Contains(lowerStatus, "evet") {
				isPositive = true
				totalPositive++
			} else if strings.Contains(lowerStatus, "olumsuz") || strings.Contains(lowerStatus, "ulaşılam") || strings.Contains(lowerStatus, "ulasilam") || strings.Contains(lowerStatus, "yanlış") || strings.Contains(lowerStatus, "yanlis") {
				isNegative = true
				totalNegative++
			} else {
				// Unknown/other: classify as negative for now
				isNegative = true
				totalNegative++
			}
		}

		// Update platform stats
		if platformStats[platform] == nil {
			platformStats[platform] = &models.PlatformPerformance{
				PlatformName: platform,
				TotalLeads:   0,
				Positive:     0,
				FollowUp:     0,
				Sales:        0,
				OfficeVisits: 0,
				Negative:     0,
			}
		}
		platformStats[platform].TotalLeads++
		if isPositive {
			platformStats[platform].Positive++
		}
		if isFollowUp {
			platformStats[platform].FollowUp++
		}
		if isSales {
			platformStats[platform].Sales++
		}
		if isOfficeVisit {
			platformStats[platform].OfficeVisits++
		}
		if isNegative {
			platformStats[platform].Negative++
		}

		// Update audience stats (audience + platform combination)
		audienceKey := audience + ":" + platform
		if audienceStats[audienceKey] == nil {
			audienceStats[audienceKey] = &models.AudiencePerformance{
				AudienceName: audience,
				PlatformName: platform,
				TotalLeads:   0,
				Positive:     0,
				FollowUp:     0,
				Sales:        0,
				OfficeVisits: 0,
				Negative:     0,
				CostPerLead:  0, // Would need cost data to calculate
			}
		}
		audienceStats[audienceKey].TotalLeads++
		if isPositive {
			audienceStats[audienceKey].Positive++
		}
		if isFollowUp {
			audienceStats[audienceKey].FollowUp++
		}
		if isSales {
			audienceStats[audienceKey].Sales++
		}
		if isOfficeVisit {
			audienceStats[audienceKey].OfficeVisits++
		}
		if isNegative {
			audienceStats[audienceKey].Negative++
		}
	}

	// Calculate platform performance rates
	var platformPerformance []models.PlatformPerformance
	for _, platform := range platformStats {
		if platform.TotalLeads > 0 {
			// Success rate with weighted formula:
			// Olumlu (Positive) = 100%, Satış (Sales) = 100%, Takip (FollowUp) = 20%, Office Visits = 20%
			weightedSuccess := float64(platform.Positive) + float64(platform.Sales) + (float64(platform.FollowUp) * 0.2) + (float64(platform.OfficeVisits) * 0.2)
			platform.SuccessRate = weightedSuccess / float64(platform.TotalLeads) * 100

			// Quality Score - measures success quality independent of volume
			// This shows the % of high-quality outcomes (Olumlu + Sales) within this category
			highQualityCount := platform.Positive + platform.Sales
			platform.QualityScore = float64(highQualityCount) / float64(platform.TotalLeads) * 100

			// Conversion rate = Sales / Total
			platform.ConversionRate = float64(platform.Sales) / float64(platform.TotalLeads) * 100
		}
		platformPerformance = append(platformPerformance, *platform)
	}

	// Sort platform performance by success rate descending
	sort.Slice(platformPerformance, func(i, j int) bool {
		return platformPerformance[i].SuccessRate > platformPerformance[j].SuccessRate
	})

	// Calculate audience performance rates
	var audiencePerformance []models.AudiencePerformance
	for _, audience := range audienceStats {
		if audience.TotalLeads > 0 {
			// Success rate with weighted formula:
			// Olumlu (Positive) = 100%, Satış (Sales) = 100%, Takip (FollowUp) = 20%, Office Visits = 20%
			weightedSuccess := float64(audience.Positive) + float64(audience.Sales) + (float64(audience.FollowUp) * 0.2) + (float64(audience.OfficeVisits) * 0.2)
			audience.SuccessRate = weightedSuccess / float64(audience.TotalLeads) * 100

			// Quality Score - measures success quality independent of volume
			// This shows the % of high-quality outcomes (Olumlu + Sales) within this category
			highQualityCount := audience.Positive + audience.Sales
			audience.QualityScore = float64(highQualityCount) / float64(audience.TotalLeads) * 100
		}
		audiencePerformance = append(audiencePerformance, *audience)
	}

	// Sort audience performance by success rate descending
	sort.Slice(audiencePerformance, func(i, j int) bool {
		return audiencePerformance[i].SuccessRate > audiencePerformance[j].SuccessRate
	})

	// Generate top campaigns (best performing audience-platform combinations)
	var topCampaigns []models.TopCampaign
	for _, audience := range audiencePerformance {
		if len(topCampaigns) >= 10 { // Limit to top 10
			break
		}

		// Calculate success score (weighted metric)
		successScore := (audience.SuccessRate * 0.7) + (float64(audience.Sales) * 5.0) + (float64(audience.TotalLeads) * 0.1)

		topCampaign := models.TopCampaign{
			AudienceName:   audience.AudienceName,
			PlatformName:   audience.PlatformName,
			TotalLeads:     audience.TotalLeads,
			Sales:          audience.Sales,
			ConversionRate: float64(audience.Sales) / float64(audience.TotalLeads) * 100,
			SuccessScore:   successScore,
		}

		topCampaigns = append(topCampaigns, topCampaign)
	}

	// Sort top campaigns by success score
	sort.Slice(topCampaigns, func(i, j int) bool {
		return topCampaigns[i].SuccessScore > topCampaigns[j].SuccessScore
	})

	// Calculate overall success rate with weighted formula
	// Olumlu (Positive) = 100%, Satış (Sales) = 100%, Takip (FollowUp) = 20%, Office Visits = 20%
	totalLeads := len(filteredLeads)
	weightedSuccessful := float64(totalPositive) + float64(totalSales) + (float64(totalFollowUp) * 0.2) + (float64(totalOfficeVisits) * 0.2)
	overallSuccessRate := 0.0
	if totalLeads > 0 {
		overallSuccessRate = weightedSuccessful / float64(totalLeads) * 100
	}

	// Calculate overall quality score (only high-quality outcomes)
	overallQualityScore := 0.0
	if totalLeads > 0 {
		highQualityCount := totalPositive + totalSales
		overallQualityScore = float64(highQualityCount) / float64(totalLeads) * 100
	}

	// Build the response
	report := &models.CampaignAnalyticsReport{
		Overview: models.CampaignOverview{
			TotalPlatforms: len(platformSet),
			TotalAudiences: len(audienceSet),
			TotalLeads:     totalLeads,
			SuccessRate:    overallSuccessRate,
			QualityScore:   overallQualityScore,
		},
		PlatformPerformance: platformPerformance,
		AudiencePerformance: audiencePerformance,
		TopCampaigns:        topCampaigns,
		SuccessDistribution: models.SuccessDistribution{
			Positive:     totalPositive,
			FollowUp:     totalFollowUp,
			Sales:        totalSales,
			OfficeVisits: totalOfficeVisits,
			Negative:     totalNegative,
		},
		Trends: s.generateCampaignTrends(filteredLeads), // Generate trends data (includes office visits)
	}

	return report, nil
}

// GetCampaignVolume returns campaign analytics sorted by absolute success count (not percentage)
// This shows which campaigns produce the most total successful outcomes regardless of volume efficiency
func (s *LeadService) GetCampaignVolume(filters map[string]interface{}, expenses []models.Expense) (*models.CampaignAnalyticsReport, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	filteredLeads := s.filterLeads(s.leads, filters)

	if len(filteredLeads) == 0 {
		return &models.CampaignAnalyticsReport{
			Overview:            models.CampaignOverview{},
			PlatformPerformance: []models.PlatformPerformance{},
			AudiencePerformance: []models.AudiencePerformance{},
			TopCampaigns:        []models.TopCampaign{},
			SuccessDistribution: models.SuccessDistribution{},
			Trends:              []models.CampaignTrend{},
		}, nil
	}

	// Group data by platform (İlk Müşteri Kaynağı)
	platformStats := make(map[string]*models.PlatformPerformance)

	// Group data by audience (İnfo Form Geliş Yeri 2) + platform combination
	audienceStats := make(map[string]*models.AudiencePerformance)

	// Overall success counters
	var totalPositive, totalFollowUp, totalSales, totalNegative int
	var totalOfficeVisits int
	platformSet := make(map[string]bool)
	audienceSet := make(map[string]bool)

	for _, lead := range filteredLeads {
		platform := lead.IlkMusteriKaynagi
		if platform == "" {
			platform = "Belirtilmemiş"
		}
		platformSet[platform] = true

		audience := lead.InfoFormGelisYeri2
		if audience == "" {
			audience = "Belirtilmemiş"
		}
		audienceSet[audience] = true

		// Determine success category based on status
		status := strings.TrimSpace(lead.GenerateStatus())
		var isPositive, isFollowUp, isSales, isNegative, isOfficeVisit bool

		lowerStatus := strings.ToLower(status)

		// Exact sales matching
		if status == "Satış" || status == "SatÄ±ÅŸ" || strings.EqualFold(status, "Satis") {
			isSales = true
			totalSales++
		} else if status == "Satış Ofisi Ziyareti" || status == "SatÄ±ÅŸ Ofisi Ziyareti" || strings.EqualFold(status, "Satis Ofisi Ziyareti") || status == "Satış Ofisi Ziy." || status == "SatÄ±ÅŸ Ofisi Ziy." || strings.Contains(status, "Ziyaret") {
			isOfficeVisit = true
			totalOfficeVisits++
		} else {
			followUpCandidates := []string{"randevu", "takip edilecek", "bilgi verildi - tekrar aranacak", "potansiyel takipte", "potansiyel takip"}
			matchedFollow := false
			for _, f := range followUpCandidates {
				if strings.Contains(lowerStatus, f) {
					matchedFollow = true
					break
				}
			}
			if matchedFollow {
				isFollowUp = true
				totalFollowUp++
			} else if strings.Contains(lowerStatus, "müsait") || strings.Contains(lowerStatus, "musait") || strings.Contains(lowerStatus, "olumlu") || strings.Contains(lowerStatus, "evet") {
				isPositive = true
				totalPositive++
			} else if strings.Contains(lowerStatus, "olumsuz") || strings.Contains(lowerStatus, "ulaşılam") || strings.Contains(lowerStatus, "ulasilam") || strings.Contains(lowerStatus, "yanlış") || strings.Contains(lowerStatus, "yanlis") {
				isNegative = true
				totalNegative++
			} else {
				isNegative = true
				totalNegative++
			}
		}

		// Update platform stats
		if platformStats[platform] == nil {
			platformStats[platform] = &models.PlatformPerformance{
				PlatformName: platform,
				TotalLeads:   0,
				Positive:     0,
				FollowUp:     0,
				Sales:        0,
				OfficeVisits: 0,
				Negative:     0,
			}
		}
		platformStats[platform].TotalLeads++
		if isPositive {
			platformStats[platform].Positive++
		}
		if isFollowUp {
			platformStats[platform].FollowUp++
		}
		if isSales {
			platformStats[platform].Sales++
		}
		if isOfficeVisit {
			platformStats[platform].OfficeVisits++
		}
		if isNegative {
			platformStats[platform].Negative++
		}

		// Update audience stats
		audienceKey := audience + ":" + platform
		if audienceStats[audienceKey] == nil {
			audienceStats[audienceKey] = &models.AudiencePerformance{
				AudienceName: audience,
				PlatformName: platform,
				TotalLeads:   0,
				Positive:     0,
				FollowUp:     0,
				Sales:        0,
				OfficeVisits: 0,
				Negative:     0,
				CostPerLead:  0,
			}
		}
		audienceStats[audienceKey].TotalLeads++
		if isPositive {
			audienceStats[audienceKey].Positive++
		}
		if isFollowUp {
			audienceStats[audienceKey].FollowUp++
		}
		if isSales {
			audienceStats[audienceKey].Sales++
		}
		if isOfficeVisit {
			audienceStats[audienceKey].OfficeVisits++
		}
		if isNegative {
			audienceStats[audienceKey].Negative++
		}
	}

	// Calculate platform performance rates
	var platformPerformance []models.PlatformPerformance
	for _, platform := range platformStats {
		if platform.TotalLeads > 0 {
			// Calculate rates (same as original)
			weightedSuccess := float64(platform.Positive) + float64(platform.Sales) + (float64(platform.FollowUp) * 0.2) + (float64(platform.OfficeVisits) * 0.2)
			platform.SuccessRate = weightedSuccess / float64(platform.TotalLeads) * 100

			highQualityCount := platform.Positive + platform.Sales
			platform.QualityScore = float64(highQualityCount) / float64(platform.TotalLeads) * 100
			platform.ConversionRate = float64(platform.Sales) / float64(platform.TotalLeads) * 100
		}
		platformPerformance = append(platformPerformance, *platform)
	}

	// Sort by ABSOLUTE SUCCESS COUNT instead of success rate
	// Priority: (Positive + Sales + OfficeVisits) then FollowUp
	sort.Slice(platformPerformance, func(i, j int) bool {
		iTotal := platformPerformance[i].Positive + platformPerformance[i].Sales + platformPerformance[i].OfficeVisits
		jTotal := platformPerformance[j].Positive + platformPerformance[j].Sales + platformPerformance[j].OfficeVisits
		if iTotal != jTotal {
			return iTotal > jTotal
		}
		return platformPerformance[i].FollowUp > platformPerformance[j].FollowUp
	})

	// Calculate audience performance rates
	var audiencePerformance []models.AudiencePerformance
	for _, audience := range audienceStats {
		if audience.TotalLeads > 0 {
			weightedSuccess := float64(audience.Positive) + float64(audience.Sales) + (float64(audience.FollowUp) * 0.2) + (float64(audience.OfficeVisits) * 0.2)
			audience.SuccessRate = weightedSuccess / float64(audience.TotalLeads) * 100

			highQualityCount := audience.Positive + audience.Sales
			audience.QualityScore = float64(highQualityCount) / float64(audience.TotalLeads) * 100
		}
		audiencePerformance = append(audiencePerformance, *audience)
	}

	// Sort by ABSOLUTE SUCCESS COUNT instead of success rate
	sort.Slice(audiencePerformance, func(i, j int) bool {
		iTotal := audiencePerformance[i].Positive + audiencePerformance[i].Sales + audiencePerformance[i].OfficeVisits
		jTotal := audiencePerformance[j].Positive + audiencePerformance[j].Sales + audiencePerformance[j].OfficeVisits
		if iTotal != jTotal {
			return iTotal > jTotal
		}
		return audiencePerformance[i].FollowUp > audiencePerformance[j].FollowUp
	})

	// Generate top campaigns by absolute count
	var topCampaigns []models.TopCampaign
	for _, audience := range audiencePerformance {
		if len(topCampaigns) >= 10 {
			break
		}

		// Success score based on absolute counts
		absoluteSuccess := float64(audience.Positive + audience.Sales + audience.OfficeVisits)
		successScore := absoluteSuccess*10.0 + float64(audience.FollowUp)

		topCampaign := models.TopCampaign{
			AudienceName:   audience.AudienceName,
			PlatformName:   audience.PlatformName,
			TotalLeads:     audience.TotalLeads,
			Sales:          audience.Sales,
			ConversionRate: float64(audience.Sales) / float64(audience.TotalLeads) * 100,
			SuccessScore:   successScore,
		}

		topCampaigns = append(topCampaigns, topCampaign)
	}

	// Calculate overall metrics
	totalLeads := len(filteredLeads)
	weightedSuccessful := float64(totalPositive) + float64(totalSales) + (float64(totalFollowUp) * 0.2) + (float64(totalOfficeVisits) * 0.2)
	overallSuccessRate := 0.0
	if totalLeads > 0 {
		overallSuccessRate = weightedSuccessful / float64(totalLeads) * 100
	}

	overallQualityScore := 0.0
	if totalLeads > 0 {
		highQualityCount := totalPositive + totalSales
		overallQualityScore = float64(highQualityCount) / float64(totalLeads) * 100
	}

	// Calculate platform cost analysis
	costAnalysis := s.calculatePlatformCostAnalysis(filteredLeads, expenses)

	// Build the response
	report := &models.CampaignAnalyticsReport{
		Overview: models.CampaignOverview{
			TotalPlatforms: len(platformSet),
			TotalAudiences: len(audienceSet),
			TotalLeads:     totalLeads,
			SuccessRate:    overallSuccessRate,
			QualityScore:   overallQualityScore,
		},
		PlatformPerformance: platformPerformance,
		AudiencePerformance: audiencePerformance,
		TopCampaigns:        topCampaigns,
		SuccessDistribution: models.SuccessDistribution{
			Positive:     totalPositive,
			FollowUp:     totalFollowUp,
			Sales:        totalSales,
			OfficeVisits: totalOfficeVisits,
			Negative:     totalNegative,
		},
		Trends:       s.generateCampaignTrends(filteredLeads),
		CostAnalysis: costAnalysis,
	}

	return report, nil
}

// generateCampaignTrends creates trend data from leads (simplified)
func (s *LeadService) generateCampaignTrends(leads []models.Lead) []models.CampaignTrend {
	// Group leads by date and count
	dateGroups := make(map[string]*models.CampaignTrend)

	for _, lead := range leads {
		dateStr := lead.TalepGelisTarihi
		if dateStr == "" {
			continue
		}

		// Parse Turkish date format (DD.MM.YYYY)
		if parsedDate, err := time.Parse("02.01.2006", dateStr); err == nil {
			dateKey := parsedDate.Format("2006-01-02")

			if dateGroups[dateKey] == nil {
				dateGroups[dateKey] = &models.CampaignTrend{
					Date:         dateKey,
					Leads:        0,
					Positive:     0,
					FollowUp:     0,
					Sales:        0,
					OfficeVisits: 0,
				}
			}

			dateGroups[dateKey].Leads++

			status := strings.TrimSpace(lead.GenerateStatus())
			lowerStatus := strings.ToLower(status)

			// Exact sale match
			if status == "Satış" || status == "SatÄ±ÅŸ" || strings.EqualFold(status, "Satis") {
				dateGroups[dateKey].Sales++
			} else if status == "Satış Ofisi Ziyareti" || status == "SatÄ±ÅŸ Ofisi Ziyareti" || strings.EqualFold(status, "Satis Ofisi Ziyareti") {
				// Office visit match (track separately)
				dateGroups[dateKey].OfficeVisits++
			} else {
				// Check for follow-up
				followUpCandidates := []string{"randevu", "takip edilecek", "bilgi verildi - tekrar aranacak", "potansiyel takipte", "potansiyel takip"}
				isFollowUp := false
				for _, f := range followUpCandidates {
					if strings.Contains(lowerStatus, f) {
						isFollowUp = true
						break
					}
				}

				if isFollowUp {
					dateGroups[dateKey].FollowUp++
				} else if strings.Contains(lowerStatus, "müsait") || strings.Contains(lowerStatus, "musait") || strings.Contains(lowerStatus, "olumlu") || strings.Contains(lowerStatus, "evet") {
					// Positive outcome
					dateGroups[dateKey].Positive++
				}
			}
		}
	}

	// Convert to slice and sort by date
	var trends []models.CampaignTrend
	for _, trend := range dateGroups {
		trends = append(trends, *trend)
	}

	sort.Slice(trends, func(i, j int) bool {
		return trends[i].Date < trends[j].Date
	})

	return trends
}

// calculatePlatformCostAnalysis calculates cost per lead by platform (Meta/Google) and project (Sanayi/Kuyum)
func (s *LeadService) calculatePlatformCostAnalysis(leads []models.Lead, expenses []models.Expense) []models.PlatformCostAnalysis {
	// Map platforms to Meta or Google
	// Facebook, Instagram -> Meta
	// Website -> Google
	platformMapping := map[string]string{
		"facebook":  "Meta",
		"instagram": "Meta",
		"website":   "Google",
		"web":       "Google",
		"google":    "Google",
		"meta":      "Meta",
	}

	// Count leads by normalized platform and project
	type platformProjectKey struct {
		platform string
		project  string
	}

	leadCounts := make(map[platformProjectKey]int)
	platformTotals := make(map[string]int)

	for _, lead := range leads {
		// Normalize platform
		sourceLower := strings.ToLower(strings.TrimSpace(lead.IlkMusteriKaynagi))
		normalizedPlatform := ""

		for key, value := range platformMapping {
			if strings.Contains(sourceLower, key) {
				normalizedPlatform = value
				break
			}
		}

		if normalizedPlatform == "" {
			continue // Skip unmapped platforms
		}

		// Normalize project
		projectLower := strings.ToLower(strings.TrimSpace(lead.ProjeAdi))
		normalizedProject := ""

		if strings.Contains(projectLower, "sanayi") {
			normalizedProject = "Sanayi"
		} else if strings.Contains(projectLower, "kuyum") {
			normalizedProject = "Kuyum"
		}

		// Count total leads per platform
		platformTotals[normalizedPlatform]++

		// Count leads per platform-project combination
		if normalizedProject != "" {
			key := platformProjectKey{
				platform: normalizedPlatform,
				project:  normalizedProject,
			}
			leadCounts[key]++
		}
	}

	// Sum expenses by normalized platform and project
	type expenseKey struct {
		platform string
		project  string
	}

	expenseTotals := make(map[expenseKey]float64)
	platformExpenses := make(map[string]float64)

	for _, expense := range expenses {
		// Normalize platform from expense
		platformLower := strings.ToLower(strings.TrimSpace(expense.Platform))
		normalizedPlatform := ""

		for key, value := range platformMapping {
			if strings.Contains(platformLower, key) {
				normalizedPlatform = value
				break
			}
		}

		if normalizedPlatform == "" {
			// Try exact match
			if mapped, ok := platformMapping[platformLower]; ok {
				normalizedPlatform = mapped
			} else {
				continue // Skip unmapped platforms
			}
		}

		// Normalize project from expense
		projectLower := strings.ToLower(strings.TrimSpace(expense.Project))
		normalizedProject := ""

		if strings.Contains(projectLower, "sanayi") {
			normalizedProject = "Sanayi"
		} else if strings.Contains(projectLower, "kuyum") {
			normalizedProject = "Kuyum"
		}

		// Add to platform total
		platformExpenses[normalizedPlatform] += expense.AmountTL

		// Add to platform-project total
		if normalizedProject != "" {
			key := expenseKey{
				platform: normalizedPlatform,
				project:  normalizedProject,
			}
			expenseTotals[key] += expense.AmountTL
		}
	}

	// Build cost analysis results
	var results []models.PlatformCostAnalysis

	// Process Meta and Google
	for _, platform := range []string{"Meta", "Google"} {
		totalLeads := platformTotals[platform]
		totalCost := platformExpenses[platform]

		if totalLeads == 0 && totalCost == 0 {
			continue // Skip if no data
		}

		analysis := models.PlatformCostAnalysis{
			PlatformName: platform,
			TotalCost:    totalCost,
			TotalLeads:   totalLeads,
		}

		if totalLeads > 0 {
			analysis.CostPerLead = totalCost / float64(totalLeads)
		}

		// Sanayi project
		sanayiKey := platformProjectKey{platform: platform, project: "Sanayi"}
		sanayiLeads := leadCounts[sanayiKey]
		sanayiExpenseKey := expenseKey{platform: platform, project: "Sanayi"}
		sanayiCost := expenseTotals[sanayiExpenseKey]

		analysis.SanayiLeads = sanayiLeads
		analysis.SanayiCost = sanayiCost
		if sanayiLeads > 0 {
			analysis.SanayiCPL = sanayiCost / float64(sanayiLeads)
		}

		// Kuyum project
		kuyumKey := platformProjectKey{platform: platform, project: "Kuyum"}
		kuyumLeads := leadCounts[kuyumKey]
		kuyumExpenseKey := expenseKey{platform: platform, project: "Kuyum"}
		kuyumCost := expenseTotals[kuyumExpenseKey]

		analysis.KuyumLeads = kuyumLeads
		analysis.KuyumCost = kuyumCost
		if kuyumLeads > 0 {
			analysis.KuyumCPL = kuyumCost / float64(kuyumLeads)
		}

		results = append(results, analysis)
	}

	// Sort by total cost descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].TotalCost > results[j].TotalCost
	})

	return results
}

func formatDuration(d time.Duration) string {
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	if hours > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
	}
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

// GetPurchasePurposeReport returns purchase purpose analysis by project
func (s *LeadService) GetPurchasePurposeReport(filters map[string]interface{}) (*models.PurchasePurposeReport, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	filteredLeads := s.filterLeads(s.leads, filters)
	fmt.Printf("GetPurchasePurposeReport: Total leads: %d, Filtered leads: %d, Filters: %+v\n", len(s.leads), len(filteredLeads), filters)

	// Filter only to exclude office visits (same as frontend's isValidLeadForTotal)
	// Do NOT filter by marketing platform - count all leads with valid status
	var reportLeads []models.Lead
	for _, lead := range filteredLeads {
		// Exclude office visit leads (same as frontend's isValidLeadForTotal)
		if strings.EqualFold(lead.SatisOfisiZiyareti, "Evet") || 
		   strings.EqualFold(lead.SatisOfisiZiyareti, "1") ||
		   strings.EqualFold(lead.SonGorusmeSonucu, "Satış Ofisi Ziy.") {
			continue
		}
		reportLeads = append(reportLeads, lead)
	}

	fmt.Printf("GetPurchasePurposeReport: After filtering: %d leads (excluded %d visits)\n", len(reportLeads), len(filteredLeads)-len(reportLeads))

	// Group by project
	// IMPORTANT: Apply same project reporting logic as frontend
	// Sahibinden leads are always reassigned to MSM for reporting consistency
	projectMap := make(map[string][]models.Lead)
	for _, lead := range reportLeads {
		project := lead.ProjeAdi
		if project == "" {
			project = "Belirtilmemiş"
		}
		
		// Reassign Sahibinden leads to Model Sanayi Merkezi (same as frontend logic)
		source := strings.ToLower(lead.IlkMusteriKaynagi)
		if strings.Contains(source, "sahibinden") {
			project = "Model Sanayi Merkezi"
		}
		
		projectMap[project] = append(projectMap[project], lead)
	}

	report := &models.PurchasePurposeReport{
		ProjectBreakdown: make([]models.ProjectPurchasePurpose, 0),
		TimeFrame:        "All Time", // Default, can be updated if date filters are present
	}

	// Update TimeFrame string if filters exist
	if dateFrom, ok := filters["date_from"].(string); ok && dateFrom != "" {
		if dateTo, ok := filters["date_to"].(string); ok && dateTo != "" {
			report.TimeFrame = fmt.Sprintf("%s - %s", dateFrom, dateTo)
		} else {
			report.TimeFrame = fmt.Sprintf("From %s", dateFrom)
		}
	}

	for projectName, leads := range projectMap {
		// Skip unspecified projects
		if projectName == "Belirtilmemiş" || projectName == "" {
			continue
		}

		projectStat := models.ProjectPurchasePurpose{
			ProjectName: projectName,
			Purposes:    make([]models.PurposeStat, 0),
			Types:       make([]models.TypeStat, 0),
		}

		purposeCount := make(map[string]int)
		purposeSatilikCount := make(map[string]int)
		purposeKiralikCount := make(map[string]int)
		typeCount := make(map[string]int)
		totalLeads := len(leads)

		fmt.Printf("Processing Project: %s, Leads: %d\n", projectName, len(leads))

		for _, lead := range leads {
			// Type (Satılık/Kiralık) - Determine FIRST
			lType := strings.TrimSpace(lead.SatilikKiralik)
			// Robust check for Belirtilmemiş in Type
			if lType == "" || strings.Contains(strings.ToLower(lType), "belirtilm") {
				lType = "Satılık"
			}
			lTypeLower := strings.ToLower(lType)
			if strings.Contains(lTypeLower, "sat") {
				lType = "Satılık"
			} else if strings.Contains(lTypeLower, "kir") {
				lType = "Kiralık"
			} else {
				lType = "Satılık"
			}
			typeCount[lType]++

			// Purpose
			purpose := strings.TrimSpace(lead.SatinAlmaAmaci)
			// Fix common encoding/typo issues
			if strings.Contains(strings.ToLower(purpose), "di?ger") || strings.Contains(strings.ToLower(purpose), "diger") {
				purpose = "Diğer"
			}
			if strings.Contains(strings.ToLower(purpose), "imalati") || strings.Contains(strings.ToLower(purpose), "i?malati") {
				purpose = strings.Title(strings.ToLower(strings.ReplaceAll(purpose, "i?malati", "İmalatı")))
			}
			// Robust check for Belirtilmemiş
			if purpose == "" || strings.Contains(strings.ToLower(purpose), "belirtilm") {
				purpose = "Diğer"
			}
			purposeCount[purpose]++

			// Update Breakdown
			if lType == "Satılık" {
				purposeSatilikCount[purpose]++
			} else {
				purposeKiralikCount[purpose]++
			}
		}

		// Convert purpose map to slice
		for purpose, count := range purposeCount {
			stat := models.PurposeStat{
				Purpose:      purpose,
				Count:        count,
				SatilikCount: purposeSatilikCount[purpose],
				KiralikCount: purposeKiralikCount[purpose],
			}
			if totalLeads > 0 {
				stat.Percentage = float64(count) / float64(totalLeads) * 100
			}
			projectStat.Purposes = append(projectStat.Purposes, stat)
		}

		// Convert type map to slice
		for lType, count := range typeCount {
			stat := models.TypeStat{
				Type:  lType,
				Count: count,
			}
			if totalLeads > 0 {
				stat.Percentage = float64(count) / float64(totalLeads) * 100
			}
			projectStat.Types = append(projectStat.Types, stat)
		}

		// Sort purposes by count descending
		sort.Slice(projectStat.Purposes, func(i, j int) bool {
			return projectStat.Purposes[i].Count > projectStat.Purposes[j].Count
		})

		// Sort types by count descending
		sort.Slice(projectStat.Types, func(i, j int) bool {
			return projectStat.Types[i].Count > projectStat.Types[j].Count
		})

		report.ProjectBreakdown = append(report.ProjectBreakdown, projectStat)
	}

	// Calculate General (Tümü) Stats
	generalStat := models.ProjectPurchasePurpose{
		ProjectName: "Genel (Tümü)",
		Purposes:    make([]models.PurposeStat, 0),
		Types:       make([]models.TypeStat, 0),
	}

	genPurposeCount := make(map[string]int)
	genPurposeSatilikCount := make(map[string]int)
	genPurposeKiralikCount := make(map[string]int)
	genTypeCount := make(map[string]int)
	totalGenLeads := len(reportLeads)

	for _, lead := range reportLeads {
		// Type (Satılık/Kiralık) - Determine FIRST
		lType := strings.TrimSpace(lead.SatilikKiralik)
		if lType == "" || strings.Contains(strings.ToLower(lType), "belirtilm") {
			lType = "Satılık"
		}
		lTypeLower := strings.ToLower(lType)
		if strings.Contains(lTypeLower, "sat") {
			lType = "Satılık"
		} else if strings.Contains(lTypeLower, "kir") {
			lType = "Kiralık"
		} else {
			lType = "Satılık"
		}
		genTypeCount[lType]++

		// Purpose
		purpose := strings.TrimSpace(lead.SatinAlmaAmaci)
		if strings.Contains(strings.ToLower(purpose), "di?ger") || strings.Contains(strings.ToLower(purpose), "diger") {
			purpose = "Diğer"
		}
		if strings.Contains(strings.ToLower(purpose), "imalati") || strings.Contains(strings.ToLower(purpose), "i?malati") {
			purpose = strings.Title(strings.ToLower(strings.ReplaceAll(purpose, "i?malati", "İmalatı")))
		}
		if purpose == "" || strings.Contains(strings.ToLower(purpose), "belirtilm") {
			purpose = "Diğer"
		}
		genPurposeCount[purpose]++

		// Update Breakdown
		if lType == "Satılık" {
			genPurposeSatilikCount[purpose]++
		} else {
			genPurposeKiralikCount[purpose]++
		}
	}

	// Convert general purpose map to slice
	for purpose, count := range genPurposeCount {
		stat := models.PurposeStat{
			Purpose:      purpose,
			Count:        count,
			SatilikCount: genPurposeSatilikCount[purpose],
			KiralikCount: genPurposeKiralikCount[purpose],
		}
		if totalGenLeads > 0 {
			stat.Percentage = float64(count) / float64(totalGenLeads) * 100
		}
		generalStat.Purposes = append(generalStat.Purposes, stat)
	}

	// Convert general type map to slice
	for lType, count := range genTypeCount {
		stat := models.TypeStat{
			Type:  lType,
			Count: count,
		}
		if totalGenLeads > 0 {
			stat.Percentage = float64(count) / float64(totalGenLeads) * 100
		}
		generalStat.Types = append(generalStat.Types, stat)
	}

	// Sort general stats
	sort.Slice(generalStat.Purposes, func(i, j int) bool {
		return generalStat.Purposes[i].Count > generalStat.Purposes[j].Count
	})
	sort.Slice(generalStat.Types, func(i, j int) bool {
		return generalStat.Types[i].Count > generalStat.Types[j].Count
	})

	// Sort projects by total leads (sum of purposes) descending
	sort.Slice(report.ProjectBreakdown, func(i, j int) bool {
		countI := 0
		for _, p := range report.ProjectBreakdown[i].Purposes {
			countI += p.Count
		}
		countJ := 0
		for _, p := range report.ProjectBreakdown[j].Purposes {
			countJ += p.Count
		}
		return countI > countJ
	})

	// Prepend "Genel (Tümü)" to the list (so it's always first)
	report.ProjectBreakdown = append([]models.ProjectPurchasePurpose{generalStat}, report.ProjectBreakdown...)

	return report, nil
}

// ==========================================
// MANUAL SALES REPORT LOGIC
// ==========================================

const ManualSalesFile = "manual_sales.json"

// GetSalesPersonelReport returns performance stats by sales personnel with visit counts
func (s *LeadService) GetSalesPersonelReport(filters map[string]interface{}) (map[string]interface{}, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	// Apply filters
	filtered := s.filterLeads(s.leads, filters)

	// Group by personnel
	stats := make(map[string]map[string]interface{})

	for _, lead := range filtered {
		personnel := lead.AtananPersonel
		if personnel == "" {
			personnel = "Atanmamış"
		}

		if stats[personnel] == nil {
			stats[personnel] = map[string]interface{}{
				"total_leads": 0,
				"visits":      0,
				"statuses":    make(map[string]int),
			}
		}

		// Count total leads
		stats[personnel]["total_leads"] = stats[personnel]["total_leads"].(int) + 1

		// Count visits
		visitField := strings.ToLower(strings.TrimSpace(lead.SatisOfisiZiyareti))
		birebirField := strings.ToLower(strings.TrimSpace(lead.BirebirGorusmeYapildiMi))
		status := strings.ToLower(lead.SonGorusmeSonucu)

		isVisit := (visitField != "" && visitField != "0" && visitField != "hayır" && visitField != "hayir" && visitField != "belirtilmemiş" && visitField != "yok") ||
			(birebirField != "" && birebirField != "0" && birebirField != "hayır" && birebirField != "hayir" && birebirField != "belirtilmemiş" && birebirField != "yok") ||
			strings.Contains(status, "ziyaret") || strings.Contains(status, "ofis") ||
			visitField == "evet" || visitField == "1" || visitField == "var" ||
			birebirField == "evet" || birebirField == "1" || birebirField == "var"

		if isVisit {
			stats[personnel]["visits"] = stats[personnel]["visits"].(int) + 1
		}

		// Count by status
		statusMap := stats[personnel]["statuses"].(map[string]int)
		statusMap[lead.SonGorusmeSonucu]++
	}

	// Convert to response format
	result := make([]map[string]interface{}, 0)
	for personnel, data := range stats {
		result = append(result, map[string]interface{}{
			"personnel":   personnel,
			"total_leads": data["total_leads"],
			"visits":      data["visits"],
			"statuses":    data["statuses"],
		})
	}

	return map[string]interface{}{
		"success": true,
		"data":    result,
	}, nil
}
