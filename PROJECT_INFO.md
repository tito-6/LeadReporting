# LeadTrackerPro - Project Documentation & System Summary

## 1. System Overview
LeadTrackerPro is a lead management and reporting application built with a **Go (Golang)** backend and a **Vanilla JS/HTML5** frontend. It is designed to track marketing performance, salesperson activity, and lead conversion metrics for real estate projects.

### Core Architecture
- **Backend**: Go (using `chi` for routing).
- **Frontend**: Single Page Application (SPA) principles using Vanilla JS.
- **Storage**: JSON-based flat files for simple, portable data management.
- **Data Import**: Supports importing data from standard Excel (.xlsx), Legacy Excel (.xls), and CSV files.

---

## 2. Key Reports & Functionality

### 1. Harcama Raporu (CPL Report)
- **Purpose**: Analyzes marketing spend and efficiency across platforms (Google, Meta, Sahibinden).
- **Metrics**: Budget vs. Actual Spend, Total Leads, and Cost Per Lead (CPL).
- **Data Source**: Integrated from `expenses_data.json`, `budgets_data.json`, and the lead database.
- **Editability**: Supports manual overrides for budget, costs, and leads which persist across sessions.

### 2. Lead Dönüş Raporu (Performance)
- **Purpose**: Tracks how individual sales personnel handle leads.
- **Metrics**: Total leads per person, status breakdowns (Olumlu, Bekleyen, etc.), and Office Visit counts.
- **Sync Logic**: The grand total is synchronized with the Harcama Raporu to maintain logical consistency.

### 3. Satış Listesi (Manual Sales)
- **Purpose**: A dedicated section for manually recording finalized sales or options.
- **Functionality**: Full CRUD (Create, Read, Update, Delete) for sales entries.
- **Storage**: Persisted in `manual_sales.json`.

### 4. Detailed Lead Lists (Positive & Visits)
- **Purpose**: Provides a drill-down view of high-intent leads and confirmed office visits.
- **Features**: 
  - **Visibility Toggle**: Ability to hide specific leads from the final report/PDF using the "Eye" icon.
  - **In-place Edits**: Customer names, personnel, and notes can be edited directly in 'Edit Mode'.

### 5. Kullanım Amaçları (Purchase Purpose)
- **Purpose**: Visual and tabular analysis of customer intent (Residence vs. Investment).
- **Sync**: "Genel" totals are forced to match the master lead count for accuracy.

---

## 3. Technical Processes

### Data Fetching
The frontend uses a robust `safeFetchJSON` wrapper to communicate with the Go API.
- **Endpoints**:
  - `GET /api/v1/leads`: Returns the primary lead database.
  - `GET /api/v1/reports/overrides`: Retrieves all manual modifications.
  - `GET /api/v1/manual-sales`: Returns manually entered sales data.

### Data Processing & Duplicate Detection
When new data is imported via the backend:
1. **Müşteri ID**: Primary check for duplicates. If an ID matches, the record is updated.
2. **Name Matching**: Fallback check using case-insensitive name matching.
3. **Smart Merge**: Existing fields are preserved unless the new data provides a more recent or missing value.

### Data Storage & Persistence
The system uses a single source of truth for all manual modifications:
- **`report_overrides.json`**: Stores every manual edit made via the "Tabloyu Düzenle" (Edit Table) interface. Overrides are grouped by `ReportType` (CPL, PERF, LEAD_DETAIL, etc.) and `RowKey`.
- **Persistence**: Any change made in the UI is immediately POSTed to the backend and saved to disk.

---

## 4. Setup & Commands

### Running Locally
- **Start Command**: `go run cmd/server/main.go` (Runs on `http://localhost:8083`)
- **Credentials**: 
  - **User**: `admin`
  - **Password**: `Innogy@2026!AhmetElhalit0#/a378164237p516973541`

### File Structure
- `cmd/server/`: Main entry point.
- `internal/api/`: REST API handlers.
- `internal/services/`: Business logic and data management.
- `web/static/`: CSS, JS, and Image assets.
- `web/templates/`: HTML templates.
