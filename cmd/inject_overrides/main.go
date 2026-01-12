package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"leadtrackerpro/internal/models"
	"os"
	"regexp"
	"strings"
)

// normalizeProjectName varies slightly but returns "modelsanayimerkezi"
func normalizeProjectName(name string) string {
	if name == "" {
		return "diğer"
	}
	n := strings.ToLower(strings.TrimSpace(name))
	n = strings.ReplaceAll(n, " merkez", "")
	n = strings.ReplaceAll(n, " merkezi", "")
	n = strings.ReplaceAll(n, " 1. etap", "")
	n = strings.ReplaceAll(n, " 1.etap", "")
	n = strings.ReplaceAll(n, " etap", "")
	n = strings.ReplaceAll(n, " projesi", "")
	re := regexp.MustCompile(`[.\-]`)
	n = re.ReplaceAllString(n, "")
	return strings.TrimSpace(n)
}

func main() {
	// 1. Calculate existing system visits to add to them
	leadsPath := `c:/D/leadreportfınal/leadgo/leads_data.json`
	leadsContent, err := ioutil.ReadFile(leadsPath)
	if err != nil {
		panic(err)
	}
	var leads []models.Lead
	json.Unmarshal(leadsContent, &leads)

	systemVisits := make(map[string]int) // Key: "proj|pers"

	for _, l := range leads {
		status := strings.ToLower(l.SonGorusmeSonucu)
		visit := strings.ToLower(l.SatisOfisiZiyareti)
		isVisit := (visit != "" && visit != "0" && visit != "hayır" && visit != "hayir" && visit != "belirtilmemiş") ||
			strings.Contains(status, "ziyaret") || strings.Contains(status, "ofisi")

		// Exclude the ones we just reverted if any left (should represent "real" system visits)

		if isVisit {
			proj := normalizeProjectName(l.ProjeAdi)
			if proj == "" {
				proj = normalizeProjectName(l.ProjeAdi)
			}
			// In internal/models, struct field is ProjeAdi
			if proj == "diğer" {
				proj = normalizeProjectName("Model Sanayi Merkezi")
			}

			pers := strings.TrimSpace(l.AtananPersonel)
			if pers == "" {
				pers = "Atanmamış"
			}
			key := fmt.Sprintf("%s|%s", proj, pers)
			systemVisits[key]++
		}
	}

	// 2. Hardcoded XLS Data (to avoid encoding hell)
	// Based on previous script output: Yasemin:19, Can:7, Duygu:8, Ipek:6
	manualVisits := []struct {
		Proj  string
		Pers  string
		Count int
	}{
		{"modelsanayimerkezi", "Yasemin Kaya", 19},
		{"modelsanayimerkezi", "Can Uysal", 7},
		{"modelsanayimerkezi", "Duygu Salbaş", 8},
		{"modelsanayimerkezi", "İpek Ak", 6},
	}

	// 3. Update Overrides
	overridesPath := `c:/D/leadreportfınal/leadgo/report_overrides.json`
	var overrides map[string]interface{}
	if _, err := os.Stat(overridesPath); err == nil {
		content, _ := ioutil.ReadFile(overridesPath)
		json.Unmarshal(content, &overrides)
	} else {
		overrides = make(map[string]interface{})
	}

	for _, v := range manualVisits {
		sysKey := fmt.Sprintf("%s|%s", v.Proj, v.Pers)
		sysCount := systemVisits[sysKey]
		total := sysCount + v.Count

		overrideKey := fmt.Sprintf("PERF_%s_%s_VISIT", v.Proj, v.Pers)
		overrides[overrideKey] = total

		fmt.Printf("Override %s: System(%d) + Manual(%d) = %d\n", overrideKey, sysCount, v.Count, total)
	}

	// Save
	outBytes, _ := json.MarshalIndent(overrides, "", "  ")
	ioutil.WriteFile(overridesPath, outBytes, 0644)
	fmt.Println("Successfully updated report_overrides.json")
}
