package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"strings"
)

// Corrected Normalization logic matching the recent JS fix
func normalizeProjectName(name string) string {
	if name == "" {
		return "diğer"
	}
	n := strings.ToLower(strings.TrimSpace(name))
	// Order Matters! Longest match first.
	n = strings.ReplaceAll(n, " merkezi", "")
	n = strings.ReplaceAll(n, " merkez", "")
	n = strings.ReplaceAll(n, " 1. etap", "")
	n = strings.ReplaceAll(n, " 1.etap", "")
	n = strings.ReplaceAll(n, " etap", "")
	n = strings.ReplaceAll(n, " projesi", "")
	n = strings.ReplaceAll(n, ".", "")
	n = strings.ReplaceAll(n, "-", "")
	return strings.TrimSpace(n)
}

func main() {
	// 1. Define Correct Counts
	manualVisits := []struct {
		ProjOriginal string
		Pers         string
		Count        int
	}{
		{"Model Sanayi Merkezi", "Yasemin Kaya", 19},
		{"Model Sanayi Merkezi", "Can Uysal", 7},
		{"Model Sanayi Merkezi", "Duygu Salbaş", 8},
		{"Model Sanayi Merkezi", "İpek Ak", 6},
	}

	// 2. Read
	overridesPath := `c:/D/leadreportfınal/leadgo/report_overrides.json`
	var overrides map[string]interface{}
	if _, err := os.Stat(overridesPath); err == nil {
		content, _ := ioutil.ReadFile(overridesPath)
		json.Unmarshal(content, &overrides)
	} else {
		overrides = make(map[string]interface{})
	}

	// 3. Inject
	for _, v := range manualVisits {
		normProj := normalizeProjectName(v.ProjOriginal) // Now should be "model sanayi"

		overrideKey := fmt.Sprintf("PERF_%s_%s_VISIT", normProj, v.Pers)
		overrides[overrideKey] = v.Count

		fmt.Printf("Injecting %s = %d\n", overrideKey, v.Count)
	}

	// 4. Save
	outBytes, _ := json.MarshalIndent(overrides, "", "  ")
	ioutil.WriteFile(overridesPath, outBytes, 0644)
	fmt.Println("Successfully fixed report_overrides.json")
}
