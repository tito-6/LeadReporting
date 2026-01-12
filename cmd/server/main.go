package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/render"

	"leadtrackerpro/internal/api"
	"leadtrackerpro/internal/auth"
	"leadtrackerpro/internal/services"
)

func main() {
	// Get data directory from environment or default to current directory
	dataDir := getEnv("DATA_DIR", ".")

	// Define file paths
	leadsPath := filepath.Join(dataDir, "leads_data.json")
	manualSalesPath := filepath.Join(dataDir, "manual_sales.json")
	expensesPath := filepath.Join(dataDir, "expenses_data.json")
	offersPath := filepath.Join(dataDir, "offers.json")
	overridesPath := filepath.Join(dataDir, "report_overrides.json")
	
	// Try to use new CSV file first, then fallback to old CSV, then JSON
	visitsPath := `C:\Users\Net Mimar\Downloads\visits01.csv`
	if _, err := os.Stat(visitsPath); os.IsNotExist(err) {
		// Try old CSV file
		visitsPath = `C:\Users\Net Mimar\Downloads\visits.csv`
		if _, err := os.Stat(visitsPath); os.IsNotExist(err) {
			// Fallback to JSON if CSV doesn't exist
			visitsPath = filepath.Join(dataDir, "visits_data.json")
		}
	}
	log.Printf("Using visits file: %s", visitsPath)

	// Initialize services
	leadService := services.NewLeadService(leadsPath, manualSalesPath)
	expenseService := services.NewExpenseService(expensesPath)
	offerService := services.NewOfferService(offersPath)
	overrideService := services.NewOverrideService(overridesPath)
	visitService := services.NewVisitService(visitsPath)
	budgetService := services.NewBudgetService()
	
	// Load budget data
	if err := budgetService.LoadBudgets(); err != nil {
		log.Printf("Warning: Failed to load budgets: %v", err)
	}

	// Initialize API handlers
	leadHandler := api.NewLeadHandler(leadService, expenseService, offerService, overrideService, visitService)
	expenseHandler := api.NewExpenseHandler(expenseService)
	offerHandler := api.NewOfferHandler(offerService)
	budgetHandler := api.NewBudgetHandler(budgetService, expenseService)

	// Setup router
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(render.SetContentType(render.ContentTypeJSON))

	// CORS configuration
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Start session cleanup
	auth.CleanupSessions()

	// Public routes (no authentication required)
	r.Get("/login", auth.LoginHandler)
	r.Post("/login", auth.LoginHandler)
	r.Get("/logout", auth.LogoutHandler)

	// Protected routes group
	r.Group(func(r chi.Router) {
		// Apply authentication middleware to this group
		r.Use(auth.RequireAuth)

		// Direct API routes for backward compatibility
		r.Get("/api/sales-personel-report", leadHandler.GetSalesPersonelReport)
	r.Get("/api/negative-reason-report", leadHandler.GetNegativeReasonReport)

	r.Route("/api/v1", func(r chi.Router) {
		// Data import routes
		r.Post("/data/import", leadHandler.ImportData)
		r.Post("/leads/import", leadHandler.ImportData)
		r.Post("/offers/import", offerHandler.ImportOffers)
		r.Post("/visits/import", leadHandler.ImportVisits)

		// Overrides (Editable Reports)
		r.Get("/reports/overrides", leadHandler.GetOverrides)
		r.Post("/reports/overrides", leadHandler.SaveOverride)

		// Lead routes
		r.Get("/leads", leadHandler.GetAllLeads)
		r.Post("/leads", leadHandler.CreateLead)
		r.Get("/leads/{id}", leadHandler.GetLead)
		r.Put("/leads/{id}", leadHandler.UpdateLead)
		r.Delete("/leads/{id}", leadHandler.DeleteLead)
		r.Delete("/leads", leadHandler.DeleteAllLeads)

		// Statistics routes
		r.Get("/stats/summary", leadHandler.GetKPIStats)
		r.Get("/stats/timeseries", leadHandler.GetTimeSeriesData)

		// Analysis routes
		r.Get("/analysis/status", leadHandler.GetStatusAnalysis)
		r.Get("/analysis/audience", leadHandler.GetAudienceAnalysis)
		r.Get("/analysis/personnel", leadHandler.GetPersonnelAnalysis)
		r.Get("/analysis/sales-report", leadHandler.GetSalesPersonReport)
		r.Get("/analysis/audience-advanced", leadHandler.GetAdvancedAudienceAnalysis)
		r.Get("/analysis/comprehensive-report", leadHandler.GetComprehensiveReport)
		r.Get("/analysis/summary", leadHandler.GetSummaryMetrics)

		// Offers Routes
		r.Get("/offers", offerHandler.GetOffers)
		r.Route("/offers", func(r chi.Router) {
			r.Get("/", offerHandler.GetAllOffers)
			r.Get("/filtered", offerHandler.GetOffers)
			r.Post("/", offerHandler.AddOffer)
			r.Put("/", offerHandler.UpdateOffer)
			r.Delete("/", offerHandler.DeleteOffer)
		})

		// Campaign Analytics routes
		r.Get("/campaign-analytics", leadHandler.GetCampaignAnalytics)
		r.Get("/campaign-volume", leadHandler.GetCampaignVolume)

		// Reports API routes
		r.Get("/reports/sales-personel", leadHandler.GetSalesPersonelReport)
		r.Get("/reports/projects", leadHandler.GetProjectPerformanceReport)
		r.Get("/reports/project-performance", leadHandler.GetProjectPerformanceReport) // Alias for frontend compatibility
		r.Get("/reports/lead-sources", leadHandler.GetLeadSourceAnalysisReport)
		r.Get("/reports/daily-activity", leadHandler.GetDailyActivityReport)
		r.Get("/reports/response-time", leadHandler.GetResponseTimeReport)
		r.Get("/reports/purchase-purpose", leadHandler.GetPurchasePurposeReport)

		// Manual Sales Report (Editable)
		r.Get("/manual-sales", leadHandler.GetManualSales)
		r.Post("/manual-sales", leadHandler.SaveManualSale)
		r.Delete("/manual-sales/{id}", leadHandler.DeleteManualSale)
		// Additional routes to match frontend expectations
		r.Get("/reports/summary", leadHandler.GetSummaryMetrics)

		// Filter options
		r.Get("/filters/options", leadHandler.GetFilterOptions)

		// Export routes
		r.Get("/leads/export/excel", leadHandler.ExportToExcel)
		r.Get("/leads/export/csv", leadHandler.ExportToCSV)
		r.Get("/export/pdf", leadHandler.ExportToPDF)

		// Template downloads
		r.Get("/template/csv", leadHandler.DownloadCSVTemplate)
		r.Get("/template/excel", leadHandler.DownloadExcelTemplate)

		// Sample data
		r.Post("/data/load-sample", leadHandler.LoadSampleData)
		r.Post("/data/load-real-sample", leadHandler.LoadRealSampleData)
		// Expenses API
		r.Route("/expenses", func(r chi.Router) {
			r.Get("/summary", expenseHandler.GetSummary)
			r.Get("/", expenseHandler.GetExpenses)
			r.Post("/", expenseHandler.CreateExpense)
			r.Put("/", expenseHandler.UpdateExpense)
			r.Delete("/", expenseHandler.DeleteExpense)
		})
		
		// Budgets API
		r.Route("/budgets", func(r chi.Router) {
			r.Get("/", budgetHandler.GetAllBudgets)
			r.Get("/stats", budgetHandler.GetBudgetStats)
			r.Post("/", budgetHandler.AddBudget)
			r.Put("/{id}", budgetHandler.UpdateBudget)
			r.Delete("/{id}", budgetHandler.DeleteBudget)
		})
	})

	// Static files and templates
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static/"))))

	// Favicon
	r.Get("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/static/favicon.ico")
	})

	// Page routes - Using original SB Admin template
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/templates/index.html")
	})
	r.Get("/dashboard", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/templates/index.html")
	})
	r.Get("/reports", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/templates/tables.html")
	})
	r.Get("/monthly-reports", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/templates/monthly_reports.html")
	})
	r.Get("/campaign-analytics", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/templates/campaign-analytics.html")
	})
	r.Get("/campaign-volume", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/templates/campaign-volume.html")
	})
	r.Get("/expenses", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/templates/expenses.html")
	})
	r.Get("/budgets", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/templates/budgets.html")
	})
	r.Get("/offers", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/templates/offers.html")
	})
	r.Get("/leads-mgmt", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/templates/leads_mgmt.html")
	})
	r.Get("/negative-reason-report", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/templates/negative-reason-report.html")
	})
	r.Get("/purchase-purpose-report", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/templates/purchase-purpose-report.html")
	})

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		render.JSON(w, r, map[string]string{"status": "ok", "service": "LeadTrackerPro"})
	})
	
	}) // End of protected routes group

	// Server configuration
	port := getEnv("PORT", "8083")
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		log.Printf("🚀 LeadTrackerPro server starting on port %s", port)
		log.Printf("📊 Dashboard: http://localhost:%s", port)
		log.Printf("🔗 API: http://localhost:%s/api/v1", port)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Shutting down server...")

	// Give outstanding requests a deadline for completion
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("✅ Server shutdown complete")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
