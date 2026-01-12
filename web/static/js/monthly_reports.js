// Global variable for charts
let purchasePurposeChartInstances = {};
let salesPersonnelChartInstance = null;
let currentSalesData = null;

// Global to store expenses for CPL calculation
let currentExpenses = [];
let currentProjectStats = null; // Store for export
let currentMonthLeads = []; // Global store for raw leads of the month
let currentManualSales = []; // Global store for manual sales entries
let projectLeadCounts = {}; // Map of project -> total lead count (from backend Purchase Purpose Report)
let currentBudgets = []; // Store budget data

// Date filter state
let currentDateFrom = null;
let currentDateTo = null;

/**
 * Safely fetch JSON data, handling non-JSON responses (like login redirects)
 */
async function safeFetchJSON(url, options = {}) {
    const response = await fetch(url, options);
    const contentType = response.headers.get("content-type");
    if (contentType && contentType.indexOf("application/json") !== -1) {
        return await response.json();
    }
    // If not JSON, it's likely an HTML page (login redirect or error)
    if (contentType && contentType.indexOf("text/html") !== -1) {
        throw new SyntaxError(`Unexpected token '<', HTML received instead of JSON. You might need to log in.`);
    }
    throw new Error(`Unexpected content type: ${contentType}`);
}

document.addEventListener('DOMContentLoaded', function () {
    // Set default month to current month
    const monthSelect = document.getElementById('monthSelect');
    const yearSelect = document.getElementById('yearSelect');
    const dateFromPicker = document.getElementById('dateFromPicker');
    const dateToPicker = document.getElementById('dateToPicker');
    const today = new Date();
    const year = today.getFullYear();
    const month = today.getMonth() + 1;

    // Set month and year selects
    if (monthSelect) monthSelect.value = String(month);
    if (yearSelect) yearSelect.value = String(year);

    // Set default date range to current month
    const firstDay = new Date(year, today.getMonth(), 1);
    const lastDay = new Date(year, today.getMonth() + 1, 0);
    dateFromPicker.value = formatDateForInput(firstDay);
    dateToPicker.value = formatDateForInput(lastDay);

    // Initial load
    loadMonthlyReports();
});

function formatDateForInput(date) {
    const year = date.getFullYear();
    const month = String(date.getMonth() + 1).padStart(2, '0');
    const day = String(date.getDate()).padStart(2, '0');
    return `${year}-${month}-${day}`;
}

function applyDateFilter() {
    const dateFromPicker = document.getElementById('dateFromPicker');
    const dateToPicker = document.getElementById('dateToPicker');

    const fromVal = dateFromPicker.value.trim();
    const toVal = dateToPicker.value.trim();

    if (!fromVal || !toVal) {
        alert('Please select both from and to dates');
        console.warn('Date filter incomplete:', { from: fromVal, to: toVal });
        return;
    }

    currentDateFrom = fromVal;
    currentDateTo = toVal;

    console.log(`Applying date filter: ${currentDateFrom} to ${currentDateTo}`);
    loadMonthlyReports();
}

function resetDateFilter() {
    const dateFromPicker = document.getElementById('dateFromPicker');
    const dateToPicker = document.getElementById('dateToPicker');
    const today = new Date();
    const year = today.getFullYear();
    const month = String(today.getMonth() + 1).padStart(2, '0');

    console.log(`Resetting date filter to current month: ${year}-${month}`);

    // Clear custom date filter state
    currentDateFrom = null;
    currentDateTo = null;

    // Update UI
    const firstDay = new Date(year, today.getMonth(), 1);
    const lastDay = new Date(year, today.getMonth() + 1, 0);
    dateFromPicker.value = formatDateForInput(firstDay);
    dateToPicker.value = formatDateForInput(lastDay);

    // Update month/year selects
    const monthSelect = document.getElementById('monthSelect');
    const yearSelect = document.getElementById('yearSelect');
    if (monthSelect) monthSelect.value = String(today.getMonth() + 1);
    if (yearSelect) yearSelect.value = String(year);

    // Small delay to ensure DOM is ready
    setTimeout(() => {
        console.log('Calling loadMonthlyReports after reset');
        loadMonthlyReports();
    }, 100);
}

function changeMonth(direction) {
    const monthSelect = document.getElementById('monthSelect');
    const yearSelect = document.getElementById('yearSelect');

    let month = parseInt(monthSelect.value);
    let year = parseInt(yearSelect.value);

    month += direction;

    if (month > 12) {
        month = 1;
        year += 1;
    } else if (month < 1) {
        month = 12;
        year -= 1;
    }

    monthSelect.value = String(month);
    yearSelect.value = String(year);

    applyMonthSelection();
}

function applyMonthSelection() {
    const monthSelect = document.getElementById('monthSelect');
    const yearSelect = document.getElementById('yearSelect');
    const dateFromPicker = document.getElementById('dateFromPicker');
    const dateToPicker = document.getElementById('dateToPicker');

    const month = parseInt(monthSelect.value);
    const year = parseInt(yearSelect.value);

    // Calculate first and last day of selected month
    const firstDay = new Date(year, month - 1, 1);
    const lastDay = new Date(year, month, 0);

    // Update date pickers
    dateFromPicker.value = formatDateForInput(firstDay);
    dateToPicker.value = formatDateForInput(lastDay);

    // Set as custom range and reload
    currentDateFrom = formatDateForInput(firstDay);
    currentDateTo = formatDateForInput(lastDay);

    console.log(`Month selection applied: ${currentDateFrom} to ${currentDateTo}`);
    loadMonthlyReports();
}

async function loadMonthlyReports() {
    let dateFrom, dateTo;

    console.log(`loadMonthlyReports called. currentDateFrom=${currentDateFrom}, currentDateTo=${currentDateTo}`);

    // Use custom date range if set, otherwise use date pickers (which are set by month/year selects)
    if (currentDateFrom && currentDateTo) {
        dateFrom = currentDateFrom;
        dateTo = currentDateTo;
        console.log(`Using custom date range: ${dateFrom} to ${dateTo}`);
    } else {
        const dateFromPicker = document.getElementById('dateFromPicker');
        const dateToPicker = document.getElementById('dateToPicker');

        if (!dateFromPicker.value || !dateToPicker.value) {
            console.error('No date range set');
            return;
        }

        dateFrom = dateFromPicker.value;
        dateTo = dateToPicker.value;
        currentDateFrom = dateFrom;
        currentDateTo = dateTo;
        console.log(`Using date picker range: ${dateFrom} to ${dateTo}`);
    }

    const container = document.getElementById('projectReportsContainer');
    if (container) {
        container.innerHTML = `
            <div class="text-center p-5">
                <div class="spinner-border text-primary" role="status"><span class="visually-hidden">Loading...</span></div>
                <p class="mt-2 font-monospace">Raporlar hazırlanıyor... (${dateFrom} - ${dateTo})</p>
            </div>
        `;
    }

    try {
        console.log(`Loading reports for date range: ${dateFrom} to ${dateTo}`);

        // 0. Load Overrides
        await fetchOverrides();

        // 1. Load basic reports in parallel using the same date range for consistency
        await Promise.all([
            loadSalesReport(dateFrom, dateTo),
            // Use same date range as Sales Report for consistency
            loadPurchasePurposeReport(dateFrom, dateTo),
            loadExpensesReport(dateFrom, dateTo),
            loadManualSales(), // Load editable sales report
            loadBudgets(dateFrom, dateTo) // Load budget data
        ]);

        // 2. Load Platform Analysis (fetches leads and triggers unified render)
        await loadPlatformCostAnalysis(dateFrom, dateTo);

        console.log('All reports loaded successfully');

    } catch (e) {
        console.error('Monthly reports load failed:', e);
        if (container) container.innerHTML = '<div class="alert alert-danger">Raporlar yüklenirken bir hata oluştu: ' + e.message + '</div>';
    }
}

function formatDate(date) {
    const y = date.getFullYear();
    const m = String(date.getMonth() + 1).padStart(2, '0');
    const d = String(date.getDate()).padStart(2, '0');
    return `${y}-${m}-${d}`;
}

// ==========================================
// 1. SALES REPORT LOGIC
// ==========================================
async function loadSalesReport(dateFrom, dateTo) {
    try {
        const data = await safeFetchJSON(`/api/v1/reports/sales-personel?date_from=${dateFrom}&date_to=${dateTo}`);

        if (data.success) {
            renderSalesPersonnelTable(data.data);
            currentSalesData = data.data; // Store for global chart usage
            renderSalesPersonnelChart(data.data, 'pie');
        } else {
            console.error('Sales report error:', data.error);
        }
    } catch (e) {
        console.error('Sales report fetch failed:', e);
    }
}

function renderSalesPersonnelTable(data) {
    // Legacy function disabled. Charts still use 'data' but table is now Project-Based via renderProjectSalesPerformance
}

// ==========================================
// UNIFIED PROJECT-BASED RENDERER
// ==========================================
function renderAllProjectReportsUnified() {
    const container = document.getElementById('projectReportsContainer');
    if (!container) return;
    container.innerHTML = '';

    const projects = ['Model Sanayi Merkezi', 'Model Kuyum Merkezi'];

    projects.forEach(projectName => {
        const sectionId = `project-${projectName.replace(/\s+/g, '-').toLowerCase()}`;
        const projectSection = document.createElement('div');
        projectSection.className = 'project-report-section mb-5 p-4 bg-white rounded shadow-sm border-start border-4 ' +
            (projectName.includes('Kuyum') ? 'border-warning' : 'border-primary');
        projectSection.id = sectionId;

        projectSection.innerHTML = `
            <div class="project-main-header mb-4 d-flex justify-content-between align-items-center">
                <h2 class="fw-bold mb-0 text-dark">${projectName.toLocaleUpperCase('tr-TR')}</h2>
                <span class="badge ${projectName.includes('Kuyum') ? 'bg-warning text-dark' : 'bg-primary'} px-3 py-2">
                    <i class="fas ${projectName.includes('Kuyum') ? 'fa-gem' : 'fa-industry'} me-2"></i>Aylık Performans
                </span>
            </div>
            <div id="cpl-${sectionId}" class="report-block-cpl mb-5"></div>
            <div id="perf-${sectionId}" class="report-block-perf mb-5"></div>
            <div id="manual-sales-${sectionId}" class="report-block-manual-sales mb-5"></div>
            <div id="positive-${sectionId}" class="report-block-positive mb-5"></div>
            <div id="visits-${sectionId}" class="report-block-visits mb-5"></div>
            <div id="purpose-${sectionId}" class="report-block-purpose mb-2"></div>
        `;
        container.appendChild(projectSection);

        // 1. Harcama Raporu (CPL)
        renderSingleProjectCPL(projectName, document.getElementById(`cpl-${sectionId}`));

        // 2. Lead Dönüş Raporu (Performance)
        renderSingleProjectPerformance(projectName, document.getElementById(`perf-${sectionId}`));

        // 3. Satış Listesi (Moved Before Positive)
        const msContainer = document.getElementById(`manual-sales-${sectionId}`);
        if (msContainer) renderSingleProjectManualSales(projectName, msContainer);

        // 4. Olumlu Lead'lerin Detayları
        renderSingleProjectPositiveLeads(projectName, document.getElementById(`positive-${sectionId}`));

        // 5. Satış Ofisi Ziyaretleri
        const visitsContainer = document.getElementById(`visits-${sectionId}`);
        console.log(`[DEBUG] Visits container for ${projectName}:`, visitsContainer);
        if (visitsContainer) {
            renderSingleProjectOfficeVisits(projectName, visitsContainer);
        } else {
            console.error(`[ERROR] Visits container not found: visits-${sectionId}`);
        }

        // 6. Kullanım Amaçları
        renderSingleProjectPurchasePurpose(projectName, document.getElementById(`purpose-${sectionId}`));
    });

    // Final global updates
    updateExpensesTotal();
}

// Global Edit Mode State
let editMode = false;
let reportOverrides = {};

async function fetchOverrides() {
    try {
        const data = await safeFetchJSON('/api/v1/reports/overrides');
        if (data.success) {
            reportOverrides = data.data || {};
        }
    } catch (e) {
        console.error('Failed to load overrides:', e);
    }
}

async function toggleEditMode() {
    editMode = !editMode;
    const btn = document.getElementById('toggleEditModeBtn');
    if (btn) {
        if (editMode) {
            btn.innerHTML = '<i class="fas fa-check me-1"></i>Düzenlemeyi Bitir';
            btn.classList.remove('btn-warning');
            btn.classList.add('btn-success');
        } else {
            btn.innerHTML = '<i class="fas fa-edit me-1"></i>Tabloyu Düzenle';
            btn.classList.remove('btn-success');
            btn.classList.add('btn-warning');
        }
    }
    // Reload reports to re-render with/without inputs
    await loadMonthlyReports();
}

async function showSavingIndicator() {
    const btn = document.getElementById('toggleEditModeBtn');
    if (btn) {
        const original = btn.innerHTML;
        btn.innerHTML = '<i class="fas fa-spinner fa-spin me-1"></i>Kaydediliyor...';
        setTimeout(() => btn.innerHTML = original, 500);
    }
}

async function saveCell(reportType, rowKey, colKey, value) {
    if (!reportType || !rowKey || !colKey) return;

    const dateKey = (currentDateFrom && currentDateTo) ? `_${currentDateFrom}_${currentDateTo}` : '';
    const fullReportType = reportType + dateKey;

    // Optimistic update
    if (!reportOverrides[fullReportType]) reportOverrides[fullReportType] = {};
    if (!reportOverrides[fullReportType][rowKey]) reportOverrides[fullReportType][rowKey] = {};
    reportOverrides[fullReportType][rowKey][colKey] = value;

    showSavingIndicator();

    try {
        await safeFetchJSON('/api/v1/reports/overrides', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                report_type: fullReportType,
                row_key: rowKey,
                col_key: colKey,
                value: value
            })
        });
        // RE-RENDER to update totals immediately
        renderAllProjectReportsUnified();
    } catch (e) {
        console.error('Save failed:', e);
        alert('Kayıt başarısız: ' + e.message);
    }
}

window.parseVal = function (v) {
    if (v === undefined || v === null || v === '-') return 0;
    if (typeof v === 'number') return v;
    let s = v.toString().trim();
    if (!s) return 0;
    s = s.replace(/[^0-9,.]/g, '');
    if (s.includes(',')) {
        s = s.replace(/\./g, '').replace(',', '.');
    } else {
        s = s.replace(/\./g, '');
    }
    return parseFloat(s) || 0;
};

window.formatNumericInput = function (input) {
    let raw = input.value.replace(/\./g, '').replace(/[^0-9]/g, '');
    if (raw && !isNaN(raw)) {
        input.value = parseInt(raw).toLocaleString('tr-TR');
    }
};

function getEffectiveValue(reportType, rowKey, colKey, originalValue) {
    const dateKey = (currentDateFrom && currentDateTo) ? `_${currentDateFrom}_${currentDateTo}` : '';
    const fullReportType = reportType + dateKey;

    // Try date-specific override first
    if (reportOverrides[fullReportType] &&
        reportOverrides[fullReportType][rowKey] &&
        reportOverrides[fullReportType][rowKey][colKey] !== undefined) {
        return reportOverrides[fullReportType][rowKey][colKey];
    }

    // Fallback to global override
    if (reportOverrides[reportType] &&
        reportOverrides[reportType][rowKey] &&
        reportOverrides[reportType][rowKey][colKey] !== undefined) {
        return reportOverrides[reportType][rowKey][colKey];
    }

    return originalValue;
}

/**
 * Gets the authoritative lead total for a project across all report types.
 * Master source: Table 1 (Harcama Raporu / CPL).
 */
function getProjectAuthoritativeTotal(pName) {
    const key = normalizeProjectName(pName);
    const p = currentProjectStats ? currentProjectStats[key] : null;

    // Default calculated total from platform breakdown in CPL
    const gL = parseInt(getEffectiveValue('CPL', pName, 'google_leads', p ? p.googleLeads : 0)) || 0;
    const mL = parseInt(getEffectiveValue('CPL', pName, 'meta_leads', p ? p.metaLeads : 0)) || 0;
    const sL = parseInt(getEffectiveValue('CPL', pName, 'sahibinden_leads', p ? p.sahibindenLeads : 0)) || 0;
    const baseTotal = gL + mL + sL;

    // Check if the grand total itself is overridden in Table 1
    return parseInt(getEffectiveValue('CPL', pName, 'total_leads', baseTotal)) || 0;
}

/**
 * Standardizes lead identification for overrides and visibility.
 */
function getLeadKey(l) {
    if (!l) return '';
    return l.musteri_id || (l.musteri_adi_soyadi || l.MusteriAdiSoyadi || '') + (l.talep_gelis_tarihi || l.TalepGelisTarihi || '');
}

/**
 * Gets the authoritative lead total for a project across all report types.
 * It considers platform leads and manual overrides in the CPL report as the master.
 */
function getProjectAuthoritativeTotal(pName) {
    // 1. Check for manual override on the CPL total
    const manualTotal = getEffectiveValue('CPL', pName, 'total_leads', null);
    if (manualTotal !== null && manualTotal !== undefined && manualTotal !== '-') {
        return parseInt(manualTotal) || 0;
    }

    // 2. Fallback to calculating from CPL platform sums
    const key = normalizeProjectName(pName);
    const p = currentProjectStats ? currentProjectStats[key] : null;

    const gLeads = parseInt(getEffectiveValue('CPL', pName, 'google_leads', p ? p.googleLeads : 0)) || 0;
    const mLeads = parseInt(getEffectiveValue('CPL', pName, 'meta_leads', p ? p.metaLeads : 0)) || 0;
    const sLeads = parseInt(getEffectiveValue('CPL', pName, 'sahibinden_leads', p ? p.sahibindenLeads : 0)) || 0;

    return gLeads + mLeads + sLeads;
}

function getCellContent(reportType, rowKey, colKey, originalValue, formatFunc, isMoney = false) {
    let val = getEffectiveValue(reportType, rowKey, colKey, originalValue);

    if (editMode) {
        const safeVal = String(val).replace(/"/g, '&quot;');
        const onInput = isMoney ? 'oninput="formatNumericInput(this)"' : '';
        return `<input class="form-control form-control-sm d-inline-block text-center" 
                style="width:90px" 
                value="${safeVal}" 
                ${onInput}
                onchange="saveCell('${reportType}', '${rowKey}', '${colKey}', this.value)">`;
    }
    return formatFunc ? formatFunc(val) : val;
}

function renderSingleProjectCPL(pName, container) {
    if (!currentProjectStats) return;
    const key = normalizeProjectName(pName);
    const p = currentProjectStats[key];

    console.log(`renderSingleProjectCPL for ${pName}:`, p);
    console.log('currentExpenses:', currentExpenses);

    // DIRECT EXPENSE CALCULATION - Calculate expenses directly from currentExpenses
    let directGoogleCost = 0;
    let directMetaCost = 0;
    let directSahibindenCost = 0;

    if (currentExpenses && currentExpenses.length > 0) {
        currentExpenses.forEach(exp => {
            // Normalize project name
            let expProject = (exp.project || '').replace(/\s+\d+\.\s*Etap/i, '').trim();
            const platform = (exp.platform || '').toLowerCase();

            // Check if expense belongs to this project
            if (expProject.toLowerCase().includes(pName.split(' ')[1].toLowerCase())) {
                if (platform.includes('google')) {
                    directGoogleCost += exp.amount_tl;
                } else if (platform.includes('meta')) {
                    directMetaCost += exp.amount_tl;
                } else if (platform.includes('other') || platform.includes('sahibinden')) {
                    directSahibindenCost += exp.amount_tl;
                }
            }
        });
        console.log(`Direct expense calculation for ${pName}: Google=${directGoogleCost}, Meta=${directMetaCost}, Sahibinden=${directSahibindenCost}`);
    }

    // Helper formatters
    const fmtNoTL = (val) => {
        if (val === undefined || val === null || val === '-') return '-';
        const n = parseVal(val);
        if (n === 0) return '-';
        return Math.round(n).toLocaleString('tr-TR');
    };

    const fmtWithTL = (val) => {
        const s = fmtNoTL(val);
        return s === '-' ? '-' : s + ' TL';
    };

    // Helper function to get budget from currentBudgets array
    const getBudgetForProjectPlatform = (projectName, platform) => {
        if (!currentBudgets || currentBudgets.length === 0) {
            console.log(`No budgets available for ${projectName} ${platform}`);
            return '-';
        }

        // Normalize platform name
        const platformMap = {
            'google': 'Google',
            'meta': 'Meta',
            'sahibinden': 'Sahibinden',
            'other': 'Sahibinden'
        };
        const normalizedPlatform = platformMap[platform.toLowerCase()] || platform;

        // Find matching budget
        const budget = currentBudgets.find(b => {
            const projectMatch = b.project && b.project.toLowerCase().includes(projectName.split(' ')[1].toLowerCase());
            const platformMatch = b.platform && b.platform.toLowerCase() === normalizedPlatform.toLowerCase();
            return projectMatch && platformMatch;
        });

        if (budget) {
            console.log(`Found budget for ${projectName} ${platform}: ${budget.budget} TL (proportional)`);
            return Math.round(budget.budget);
        }

        console.log(`No budget found for ${projectName} ${platform}`);
        return '-';
    };

    // Get budgets from API data (proportional budgets based on date range)
    const gBudget = getBudgetForProjectPlatform(pName, 'google');
    const mBudget = getBudgetForProjectPlatform(pName, 'meta');
    const sBudget = getBudgetForProjectPlatform(pName, 'sahibinden');

    // Get actual expenses (Gerçekleşen) from currentBudgets API response
    const getActualForProjectPlatform = (projectName, platform) => {
        if (!currentBudgets || currentBudgets.length === 0) return 0;

        const platformMap = {
            'google': 'Google',
            'meta': 'Meta',
            'sahibinden': 'Sahibinden',
            'other': 'Sahibinden'
        };
        const normalizedPlatform = platformMap[platform.toLowerCase()] || platform;

        const budget = currentBudgets.find(b => {
            const projectMatch = b.project && b.project.toLowerCase().includes(projectName.split(' ')[1].toLowerCase());
            const platformMatch = b.platform && b.platform.toLowerCase() === normalizedPlatform.toLowerCase();
            return projectMatch && platformMatch;
        });

        return budget ? budget.actual : 0;
    };

    // Use actual from budget stats API (this is the true "Gerçekleşen")
    const rawGCost = getActualForProjectPlatform(pName, 'google') || directGoogleCost;
    const rawMCost = getActualForProjectPlatform(pName, 'meta') || directMetaCost;
    const rawSCost = getActualForProjectPlatform(pName, 'sahibinden') || directSahibindenCost;

    // APPLY OVERRIDES BEFORE MATH - This is critical for correct totals
    const gBudgetVal = getEffectiveValue('CPL', pName, 'google_budget', gBudget);
    const mBudgetVal = getEffectiveValue('CPL', pName, 'meta_budget', mBudget);
    const sBudgetVal = getEffectiveValue('CPL', pName, 'sahibinden_budget', sBudget);

    const gCostVal = getEffectiveValue('CPL', pName, 'google_cost', rawGCost);
    const mCostVal = getEffectiveValue('CPL', pName, 'meta_cost', rawMCost);
    const sCostVal = getEffectiveValue('CPL', pName, 'sahibinden_cost', rawSCost);

    const gLeadsVal = getEffectiveValue('CPL', pName, 'google_leads', p ? p.googleLeads : 0);
    const mLeadsVal = getEffectiveValue('CPL', pName, 'meta_leads', p ? p.metaLeads : 0);
    const sLeadsVal = getEffectiveValue('CPL', pName, 'sahibinden_leads', p ? p.sahibindenLeads : 0);

    // Parsing for arithmetic
    const gCost = parseVal(gCostVal);
    const gLeads = parseVal(gLeadsVal);
    const mCost = parseVal(mCostVal);
    const mLeads = parseVal(mLeadsVal);
    const sCost = parseVal(sCostVal);
    const sLeads = parseVal(sLeadsVal);

    const gCPL = gLeads > 0 ? (gCost / gLeads) : 0;
    const mCPL = mLeads > 0 ? (mCost / mLeads) : 0;
    const sCPL = sLeads > 0 ? (sCost / sLeads) : 0;

    const totalCost = gCost + mCost + sCost;
    const totalLeads = gLeads + mLeads + sLeads;

    // Calculate total budget
    const totalBudget = parseVal(gBudgetVal) + parseVal(mBudgetVal) + parseVal(sBudgetVal);

    const totalLeadsOverride = getEffectiveValue('CPL', pName, 'total_leads', totalLeads);
    const totalCostOverride = getEffectiveValue('CPL', pName, 'total_cost', totalCost);
    const totalBudgetOverride = getEffectiveValue('CPL', pName, 'total_budget', totalBudget);

    // Aggregate CPL calculation from effective totals
    const aggregateTotalLeads = parseVal(totalLeadsOverride);
    const aggregateTotalCost = parseVal(totalCostOverride);
    const aggregateCPL = aggregateTotalLeads > 0 ? (aggregateTotalCost / aggregateTotalLeads) : 0;

    container.innerHTML = `
        <h5 class="report-block-title"><i class="fas fa-chart-line me-2 text-muted"></i>1. Harcama Raporu (Google, Meta, Sahibinden)</h5>
        <div class="table-responsive">
            <table class="table table-bordered table-sm align-middle mb-0">
                <thead class="bg-light text-center">
                    <tr>
                        <th rowspan="2" class="align-middle" style="width: 120px">Mecra</th>
                        <th colspan="4">Veriler</th>
                    </tr>
                    <tr>
                        <th style="width: 140px">Bütçe</th>
                        <th style="width: 140px">Gerçekleşen</th>
                        <th style="width: 140px">Lead</th>
                        <th style="width: 140px">CPL</th>
                    </tr>
                </thead>
                <tbody class="text-start">
                    <tr>
                        <td class="fw-bold text-center">Google Ads</td>
                        <td class="text-start">${getCellContent('CPL', pName, 'google_budget', gBudget, fmtNoTL, true)}</td>
                        <td class="text-start">${getCellContent('CPL', pName, 'google_cost', rawGCost, fmtNoTL, true)}</td>
                        <td class="bg-light text-center">${getCellContent('CPL', pName, 'google_leads', p ? p.googleLeads : 0, (v) => v)}</td>
                        <td class="fw-bold text-start">${fmtNoTL(gCPL)}</td>
                    </tr>
                    <tr>
                        <td class="fw-bold text-center">Meta (FB/IG)</td>
                        <td class="text-start">${getCellContent('CPL', pName, 'meta_budget', mBudget, fmtNoTL, true)}</td>
                        <td class="text-start">${getCellContent('CPL', pName, 'meta_cost', rawMCost, fmtNoTL, true)}</td>
                        <td class="bg-light text-center">${getCellContent('CPL', pName, 'meta_leads', p ? p.metaLeads : 0, (v) => v)}</td>
                        <td class="fw-bold text-start">${fmtNoTL(mCPL)}</td>
                    </tr>
                    <tr>
                        <td class="fw-bold text-center">Sahibinden</td>
                        <td class="text-start">${getCellContent('CPL', pName, 'sahibinden_budget', sBudget, fmtNoTL, true)}</td>
                        <td class="text-start">${getCellContent('CPL', pName, 'sahibinden_cost', rawSCost, fmtNoTL, true)}</td>
                        <td class="bg-light text-center">${getCellContent('CPL', pName, 'sahibinden_leads', p ? p.sahibindenLeads : 0, (v) => v)}</td>
                        <td class="fw-bold text-start">${fmtNoTL(sCPL)}</td>
                    </tr>
                </tbody>
                <tfoot class="table-secondary text-center">
                    <tr class="fw-bold">
                        <td class="text-center">TOPLAM</td>
                        <td class="text-start">${getCellContent('CPL', pName, 'total_budget', totalBudget, fmtNoTL, true)}</td>
                        <td class="text-start">${getCellContent('CPL', pName, 'total_cost', totalCost, fmtNoTL, true)}</td>
                        <td class="text-center">${getCellContent('CPL', pName, 'total_leads', totalLeads, (v) => v)}</td>
                        <td class="text-center">${fmtNoTL(aggregateCPL)}</td>
                    </tr>
                </tfoot>
            </table>
        </div>
    `;
}

async function renderSingleProjectPerformance(pName, container) {
    if (!currentMonthLeads) {
        console.warn(`[Performance] No currentMonthLeads for ${pName}`);
        if (container) container.innerHTML = '<div class="alert alert-danger">Lead verisi yüklenemedi.</div>';
        return;
    }

    console.log(`[Performance] Rendering for ${pName} with ${currentMonthLeads.length} leads`);

    // Fetch project-specific sales data with visits
    let projectSalesData = null;
    try {
        const dateFrom = currentDateFrom || document.getElementById('dateFromPicker')?.value || '2024-01-01';
        const dateTo = currentDateTo || document.getElementById('dateToPicker')?.value || '2024-12-31';
        const apiUrl = `/api/sales-personel-report?date_from=${dateFrom}&date_to=${dateTo}&project=${encodeURIComponent(pName)}`;
        console.log(`[Performance] Fetching project-specific data: ${apiUrl}`);
        const response = await fetch(apiUrl);
        const data = await response.json();
        if (data.success && data.data) {
            projectSalesData = data.data;
            console.log(`[Performance] ${pName} - Received project-specific visit data:`, projectSalesData.personnel);
        }
    } catch (e) {
        console.error(`[Performance] Failed to fetch project-specific data for ${pName}:`, e);
    }
    // Filter for Performance Report - match backend exactly
    const pLeads = currentMonthLeads.filter(l => {
        // Exclude office visits (same as backend isValidLeadForTotal)
        // if (!isValidLeadForTotal(l)) return false; // DISABLED: We want to see visits in performance report
        // NOTE: Do NOT filter by platform here - count ALL leads with valid status
        // The backend counts all leads regardless of platform source
        const proj = getReportingProject(l);
        return proj.toLowerCase().includes(pName.split(' ')[1].toLowerCase());
    });

    if (pLeads.length === 0) {
        container.innerHTML = '<div class="alert alert-light">Bu proje için görüşme verisi bulunamadı.</div>';
        return;
    }
    // Reuse the existing grouping logic but for this one project
    const standardStatuses = ['Olumlu', 'Takip Edilecek', 'Olumsuz', 'Ulaşılamıyor', 'Yanlış - Hatalı Bilgi'];
    const stats = {};
    const foundStatuses = new Set();

    const seenLocal = new Set();

    pLeads.forEach(l => {
        const leadKey = l.musteri_id || (l.musteri_adi_soyadi || l.MusteriAdiSoyadi || '') + (l.talep_gelis_tarihi || l.TalepGelisTarihi || '');
        if (seenLocal.has(leadKey)) return;
        seenLocal.add(leadKey);

        const pers = (l.atanan_personel || 'Atanmamış').trim();
        let status = l.son_gorusme_sonucu || '';
        if (!status) {
            const gd = (l.geri_donus_yapildi_mi || '').toLowerCase();
            status = (gd === 'evet') ? 'Takip Edilecek' : 'Ulaşılamıyor';
        }
        if (status.toUpperCase() === 'RANDEVU' || status.toUpperCase() === 'OLUMLU') status = 'Olumlu';

        // Check for Visit - Enhanced logic to catch all visit cases
        const visitField = (l.satis_ofisi_ziyareti || '').toString().trim().toLowerCase();
        const birebirField = (l.birebir_gorusme_yapildi_mi || '').toString().trim().toLowerCase();

        const isVisit =
            // Direct visit field checks
            (visitField && visitField !== '0' && visitField !== 'hayır' && visitField !== 'hayir' && visitField !== 'belirtilmemiş' && visitField !== 'yok') ||
            // Birebir görüşme field checks
            (birebirField && birebirField !== '0' && birebirField !== 'hayır' && birebirField !== 'hayir' && birebirField !== 'belirtilmemiş' && birebirField !== 'yok') ||
            // Status-based checks
            (status && (status.toLowerCase().includes('ziyaret') || status.toLowerCase().includes('ofis'))) ||
            // Check for positive values like "Evet", "1", "Var", etc.
            visitField === 'evet' || visitField === '1' || visitField === 'var' ||
            birebirField === 'evet' || birebirField === '1' || birebirField === 'var';

        if (isVisit) {
            console.log(`[VISIT] ${pers}: visit="${l.satis_ofisi_ziyareti}", birebir="${l.birebir_gorusme_yapildi_mi}", status="${status}"`);
        }

        if (status.includes('Hatalı') || status.includes('Yanlış')) status = 'Yanlış - Hatalı Bilgi';
        if (status.includes('Ulaşılamıyor') || status.includes('Cevapsız')) status = 'Ulaşılamıyor';

        foundStatuses.add(status);
        if (!stats[pers]) stats[pers] = { total: 0, counts: {}, visitCount: 0 };
        stats[pers].total++;
        stats[pers].counts[status] = (stats[pers].counts[status] || 0) + 1;
        if (isVisit) {
            stats[pers].visitCount++;
        }
    });

    console.log(`${pName} Performance - Filtered Leads: ${pLeads.length}, Unique Counted: ${seenLocal.size}`);

    const displayStatuses = [...standardStatuses];
    foundStatuses.forEach(s => { if (!displayStatuses.includes(s)) displayStatuses.push(s); });

    let rows = '';
    let totalVisits = 0;
    const statusTotals = {};
    let rowTotalSum = 0; // Sum of all personnel row totals

    // SIMPLE: Total leads is just the count of filtered leads
    let totalLeads = pLeads.length;

    // Get visit counts from backend data if available
    const backendVisits = {};
    if (projectSalesData && projectSalesData.personnel) {
        console.log(`${pName} - Loading visit counts from projectSalesData:`, projectSalesData.personnel);
        projectSalesData.personnel.forEach(p => {
            if (p.personel_adi && p.visits !== undefined) {
                // Normalize personnel name for matching (handle Turkish characters)
                const normalizedName = p.personel_adi.trim();
                backendVisits[normalizedName] = p.visits;
                console.log(`  Backend visit: ${normalizedName} = ${p.visits}`);
            }
        });
    } else {
        console.warn(`${pName} - projectSalesData not available or has no personnel`);
    }
    console.log(`${pName} - backendVisits map:`, backendVisits);

    Object.keys(stats).sort().forEach(pers => {
        const normalizedPers = pers.trim();
        const pKey = normalizeProjectName(pName);

        // ALLOW OVERRIDE for Column Total (Toplam) or calculate from sum
        const originalRowTotal = stats[pers].total;
        const totalCellKey = `PERF_${pKey}_${pers}_TOTAL`;

        // Normalize personnel name and try to match with backend visits
        let visits = stats[pers].visitCount || 0;
        if (backendVisits[normalizedPers] !== undefined) {
            visits = backendVisits[normalizedPers];
        } else {
            const lowerPers = normalizedPers.toLowerCase();
            for (const [key, value] of Object.entries(backendVisits)) {
                if (key.toLowerCase() === lowerPers) {
                    visits = value; break;
                }
            }
        }

        let innerRowHTML = `<td class="text-start ps-3 fw-bold">${pers}</td>`;

        // We will calculate the row total based on individual cells unless overridden
        let currentRowTotal = 0;
        let rowStatusHTML = "";

        displayStatuses.forEach(s => {
            const c = stats[pers].counts[s] || 0;
            const cellKey = `PERF_${pKey}_${pers}_${s}`;
            const effectiveCount = parseInt(getEffectiveValue('PERF', cellKey, 'count', c)) || 0;

            // Add to totals
            statusTotals[s] = (statusTotals[s] || 0) + effectiveCount;
            currentRowTotal += effectiveCount;

            const formatContent = (val) => {
                const parsed = parseInt(val);
                return parsed > 0 ? parsed : '-';
            };
            const cellContent = getCellContent('PERF', cellKey, 'count', c, formatContent);
            rowStatusHTML += `<td>${cellContent}</td>`;

            // Handle special Visit column after Olumlu
            if (s === 'Olumlu') {
                const visitKey = `PERF_${pKey}_${pers}_VISIT`;
                const effectiveVisitCount = parseInt(getEffectiveValue('PERF', visitKey, 'count', visits > 0 ? visits : 0)) || 0;
                totalVisits += effectiveVisitCount;
                const visitVal = getCellContent('PERF', visitKey, 'count', visits > 0 ? visits : '-', (v) => v);
                rowStatusHTML = rowStatusHTML + `<td>${visitVal}</td>`;
            }
        });

        // Finally determine Row Total (either overridden or calculated sum)
        const rowTotalValue = parseInt(getEffectiveValue('PERF', totalCellKey, 'count', currentRowTotal)) || 0;
        rowTotalSum += rowTotalValue;

        const rowTotalContent = getCellContent('PERF', totalCellKey, 'count', currentRowTotal, (v) => v);
        let rowHTML = innerRowHTML + `<td class="bg-light fw-bold">${rowTotalContent}</td>` + rowStatusHTML;

        rows += `<tr>${rowHTML}</tr>`;
    });

    // MASTER TOTAL SYNC: Use the authoritative total from Table 1
    totalLeads = getProjectAuthoritativeTotal(pName);

    // Header generation
    let headerHTML = `<th class="text-start ps-3" style="width: 200px"></th><th style="width: 100px">Toplam</th>`;
    displayStatuses.forEach(s => {
        headerHTML += `<th style="width: 110px">${s}</th>`;
        if (s === 'Olumlu') {
            headerHTML += `<th style="width: 140px">Satış Ofisi Ziyareti</th>`;
        }
    });

    // Footer generation - GENEL TOPLAM
    // The "Toplam" column here always shows the authoritative Master Total
    let footerHTML = `<td class="text-start ps-3">GENEL TOPLAM</td><td class="fw-bold">${totalLeads}</td>`;
    displayStatuses.forEach(s => {
        footerHTML += `<td>${statusTotals[s] || 0}</td>`;
        if (s === 'Olumlu') {
            footerHTML += `<td>${totalVisits}</td>`;
        }
    });

    container.innerHTML = `
        <h5 class="report-block-title"><i class="fas fa-users me-2 text-muted"></i>2. Lead Dönüş Raporu (Satış Ekibi Performansı)</h5>
        <div class="table-responsive">
            <table class="table table-sm table-bordered text-center align-middle mb-0" style="font-size:0.85rem">
                <thead class="bg-light text-dark text-nowrap">
                    <tr>${headerHTML}</tr>
                </thead>
                <tbody>${rows}</tbody>
                <tfoot class="table-dark">
                    <tr class="fw-bold">${footerHTML}</tr>
                </tfoot>
            </table>
        </div>
    `;
}

function renderSingleProjectPositiveLeads(pName, container) {
    if (!currentMonthLeads) return;
    const pPositive = currentMonthLeads.filter(l => {
        // MUST use getReportingProject for consistency with CPL/Performance
        const reportingProj = getReportingProject(l);
        let projMatch = reportingProj.toLowerCase().includes(pName.split(' ')[1].toLowerCase());
        if (!projMatch) return false;

        let status = (l.son_gorusme_sonucu || '').toUpperCase();
        const visit = (l.satis_ofisi_ziyareti || '').toString().toLowerCase();
        const isVisit = visit && visit !== '0' && visit !== 'hayır' && visit !== 'hayir' && visit !== 'belirtilmemiş';

        if (status === 'RANDEVU' || status === 'OLUMLU' || isVisit) return true;
        return false;
    });

    pPositive.sort((a, b) => new Date(b.talep_gelis_tarihi) - new Date(a.talep_gelis_tarihi));

    let rows = '';
    const seenPos = new Set();

    // SYNC: Instead of counting rows, we'll calculate the Effective Olumlu Total 
    // to match the count shown in the Performance table (Table 2).
    let effectivePositiveCount = 0;
    const pKey = normalizeProjectName(pName);

    // We iterate through potential personnel to sum up lead counts (including overrides)
    const projectPersonnel = [...new Set(pPositive.map(l => (l.atanan_personel || 'Atanmamış').trim()))];
    projectPersonnel.forEach(pers => {
        const cellKey = `PERF_${pKey}_${pers}_Olumlu`;
        // Find natural count for this person
        const naturalCount = pPositive.filter(l => (l.atanan_personel || 'Atanmamış').trim() === pers).length;
        effectivePositiveCount += parseInt(getEffectiveValue('PERF', cellKey, 'count', naturalCount)) || 0;
    });

    if (pPositive.length === 0) {
        rows = '<tr><td colspan="5" class="text-center py-3 text-muted">Kayıt bulunamadı.</td></tr>';
    } else {
        pPositive.forEach(l => {
            const leadKey = getLeadKey(l);
            const isHidden = getEffectiveValue('LEAD_VISIBILITY', leadKey, 'hidden', 'false') === 'true';

            if (isHidden && !editMode) return; // Hide in view mode
            if (seenPos.has(leadKey)) return;
            seenPos.add(leadKey);

            // Editable portions for Detail Table
            const nameVal = getCellContent('LEAD_DETAIL', leadKey, 'name', l.musteri_adi_soyadi || '-');
            const persVal = getCellContent('LEAD_DETAIL', leadKey, 'personnel', l.atanan_personel || '-');
            const noteVal = getCellContent('LEAD_DETAIL', leadKey, 'note', (l.son_gorusme_notu || '').substring(0, 100));

            const date = l.randevu_tarihi || l.birebir_gorusme_tarihi || l.talep_gelis_tarihi || '-';
            const visit = (l.satis_ofisi_ziyareti || '').toString().toLowerCase();
            const isVisit = visit && visit !== '0' && visit !== 'hayır' && visit !== 'hayir' && visit !== 'belirtilmemiş';

            const rowStyle = isHidden ? 'style="opacity: 0.5; background-color: #f8f9fa;"' : '';
            const hideBtn = editMode ? `
                <td class="text-center">
                    <button class="btn btn-sm ${isHidden ? 'btn-success' : 'btn-outline-danger'} border-0" 
                            title="${isHidden ? 'Göster' : 'Gizle'}"
                            onclick="saveCell('LEAD_VISIBILITY', '${leadKey}', 'hidden', '${isHidden ? 'false' : 'true'}')">
                        <i class="fas ${isHidden ? 'fa-eye' : 'fa-eye-slash'}"></i>
                    </button>
                </td>` : '';

            rows += `
                <tr ${rowStyle}>
                    <td class="text-nowrap small">${date}</td>
                    <td class="fw-bold">${nameVal}</td>
                    <td><span class="badge bg-light text-dark border p-0" style="background:transparent !important">${persVal}</span></td>
                    <td>
                        ${isVisit ? '<span class="badge bg-info-subtle text-info border border-info-subtle me-1"><i class="fas fa-building me-1"></i>Ziyaret</span>' : ''}
                        <small class="text-muted">${noteVal}</small>
                    </td>
                    ${hideBtn}
                </tr>
            `;
        });
    }

    const masterTotal = getProjectAuthoritativeTotal(pName);

    container.innerHTML = `
        <h5 class="report-block-title"><i class="fas fa-thumbs-up me-2 text-muted"></i>4. Olumlu Lead'lerin Detayları</h5>
        <div class="table-responsive">
            <table class="table table-sm table-striped table-bordered mb-0" style="font-size:0.8rem">
                <thead class="bg-light text-dark">
                    <tr>
                        <th style="width: 120px">Tarih</th>
                        <th style="width: 220px">Müşteri</th>
                        <th style="width: 180px">Personel</th>
                        <th>Detay / Not</th>
                        ${editMode ? '<th style="width: 50px"></th>' : ''}
                    </tr>
                </thead>
                <tbody>${rows}</tbody>
                <tfoot class="bg-light">
                    <tr>
                        <td colspan="${editMode ? 5 : 4}" class="text-end fw-bold py-2 pe-3">
                            <span class="text-muted fw-normal me-3">Genel Toplam: ${masterTotal} Adet</span>
                            TOPLAM OLUMLU LEAD: ${effectivePositiveCount} Adet
                        </td>
                    </tr>
                </tfoot>
            </table>
        </div>
    `;
}

function renderSingleProjectOfficeVisits(pName, container) {
    console.log(`[VISITS] Rendering for ${pName}...`);
    if (!currentMonthLeads) {
        console.log('[VISITS] No currentMonthLeads data');
        return;
    }

    // Filter for office visits only
    const pVisits = currentMonthLeads.filter(l => {
        let projMatch = (l.proje_adi || '').toLowerCase().includes(pName.split(' ')[1].toLowerCase());
        if (!projMatch) return false;

        const status = (l.son_gorusme_sonucu || '').toLowerCase();
        const visit = (l.satis_ofisi_ziyareti || '').toString().toLowerCase();

        // Include if explicitly marked as visit OR status contains ziyaret
        return (visit && visit !== '0' && visit !== 'hayır' && visit !== 'hayir' && visit !== 'belirtilmemiş') ||
            status.includes('ziyaret') || status.includes('ofisi');
    });

    console.log(`[VISITS] ${pName} - Found ${pVisits.length} visits`);

    if (pVisits.length === 0) {
        container.innerHTML = ''; // Hide if no visits
        return;
    }

    // Sort by date
    pVisits.sort((a, b) => {
        const dateA = a.randevu_tarihi || a.birebir_gorusme_tarihi || a.talep_gelis_tarihi || '';
        const dateB = b.randevu_tarihi || b.birebir_gorusme_tarihi || b.talep_gelis_tarihi || '';
        return new Date(dateB) - new Date(dateA);
    });

    let rows = '';
    const seenVisits = new Set();
    let uniqueVisitCount = 0;

    pVisits.forEach(l => {
        const leadKey = getLeadKey(l);
        const isHidden = getEffectiveValue('LEAD_VISIBILITY', leadKey, 'hidden', 'false') === 'true';

        if (isHidden && !editMode) return; // Hide in view mode
        if (seenVisits.has(leadKey)) return;
        seenVisits.add(leadKey);

        if (!isHidden) uniqueVisitCount++;

        // Editable portions for Visit Table
        const nameVal = getCellContent('LEAD_DETAIL', leadKey, 'name', l.musteri_adi_soyadi || '-');
        const persVal = getCellContent('LEAD_DETAIL', leadKey, 'personnel', l.atanan_personel || '-');
        const noteVal = getCellContent('LEAD_DETAIL', leadKey, 'note', (l.son_gorusme_notu || '').substring(0, 100));

        const date = l.randevu_tarihi || l.birebir_gorusme_tarihi || l.talep_gelis_tarihi || '-';

        const rowStyle = isHidden ? 'style="opacity: 0.5; background-color: #f8f9fa;"' : '';
        const hideBtn = editMode ? `
            <td class="text-center">
                <button class="btn btn-sm ${isHidden ? 'btn-success' : 'btn-outline-danger'} border-0" 
                        title="${isHidden ? 'Göster' : 'Gizle'}"
                        onclick="saveCell('LEAD_VISIBILITY', '${leadKey}', 'hidden', '${isHidden ? 'false' : 'true'}')">
                    <i class="fas ${isHidden ? 'fa-eye' : 'fa-eye-slash'}"></i>
                </button>
            </td>` : '';

        rows += `
            <tr ${rowStyle}>
                <td class="text-nowrap small">${date}</td>
                <td class="fw-bold">${nameVal}</td>
                <td><span class="badge bg-light text-dark border p-0" style="background:transparent !important">${persVal}</span></td>
                <td><small class="text-muted">${noteVal}</small></td>
                ${hideBtn}
            </tr>
        `;
    });

    container.innerHTML = `
        <h5 class="report-block-title"><i class="fas fa-building me-2 text-muted"></i>3. Satış Ofisi Ziyaretleri</h5>
        <div class="table-responsive">
            <table class="table table-sm table-striped table-bordered mb-0" style="font-size:0.8rem">
                <thead class="bg-light text-dark">
                    <tr>
                        <th style="width: 120px">Ziyaret Tarihi</th>
                        <th style="width: 220px">Müşteri</th>
                        <th style="width: 180px">Personel</th>
                        <th>Notlar</th>
                        ${editMode ? '<th style="width: 50px"></th>' : ''}
                    </tr>
                </thead>
                <tbody>${rows}</tbody>
                <tfoot class="bg-light">
                    <tr>
                        <td colspan="${editMode ? 5 : 4}" class="text-end fw-bold py-2 pe-3">TOPLAM ZİYARET: ${uniqueVisitCount} Adet</td>
                    </tr>
                </tfoot>
            </table>
        </div>
    `;
}

/**
 * Renders the Purchase Purpose Analysis table/chart with TABS (Genel | Satılık | Kiralık).
 * Rewritten for robustness and better debugging.
 */
// Stores data for the reporting charts
// Stores data for the reporting charts
let purposeReportStore = {}; // Map of uniqueId -> {all, sale, rent}

function renderSingleProjectPurchasePurpose(pName, container) {
    if (!container) return;

    // 1. Data Availability Check
    if (!currentPurposeData || !currentPurposeData.all || !currentPurposeData.all.project_breakdown) {
        container.innerHTML = '<div class="alert alert-warning">Veri yüklenemedi.</div>';
        return;
    }

    const uniqueId = pName.replace(/\s+/g, '-').toLowerCase();

    // 2. Find Project Data in ALL 3 datasets
    const findData = (dataset) => {
        if (!dataset || !dataset.project_breakdown) return null;
        return dataset.project_breakdown.find(p => {
            const remote = (p.project_name || '').toLowerCase();
            const local = pName.toLowerCase();
            return remote === local || remote.includes(local) || local.includes(remote) ||
                (remote.includes('sanayi') && local.includes('sanayi')) ||
                (remote.includes('kuyum') && local.includes('kuyum'));
        });
    };

    const pAll = findData(currentPurposeData.all);
    const pSale = findData(currentPurposeData.sale);
    const pRent = findData(currentPurposeData.rent);

    if (!pAll && !pSale && !pRent) {
        container.innerHTML = '<div class="alert alert-info">Bu proje için kullanım amacı verisi bulunamadı.</div>';
        return;
    }

    // Store data for toggling
    purposeReportStore[uniqueId] = {
        all: pAll,
        sale: pSale,
        rent: pRent
    };

    // Helper to generate Card HTML
    const generateCard = (title, type, colorClass, icon) => {
        return `
            <div class="col-lg-4 mb-4">
                <div class="card h-100 border-0 shadow-sm">
                    <div class="card-header bg-white border-bottom-0">
                        <div class="d-flex justify-content-between align-items-center">
                            <h6 class="mb-0 text-dark fw-bold"><i class="fas ${icon} me-2 text-muted"></i>${title}</h6>
                            <div class="btn-group btn-group-sm" role="group">
                                <button type="button" class="btn btn-outline-secondary active" onclick="togglePurposeReportChartType('${uniqueId}', '${type}', 'pie')"><i class="fas fa-chart-pie"></i></button>
                                <button type="button" class="btn btn-outline-secondary" onclick="togglePurposeReportChartType('${uniqueId}', '${type}', 'bar')"><i class="fas fa-chart-bar"></i></button>
                            </div>
                        </div>
                    </div>
                    <div class="card-body">
                         <div class="chart-container mb-3" style="position: relative; height:250px; width:100%">
                            <canvas id="chart-${uniqueId}-${type}"></canvas>
                        </div>
                        <div class="table-responsive">
                            <table class="table table-bordered table-striped table-sm align-middle small" id="table-${uniqueId}-${type}">
                                <!-- Content will be injected -->
                            </table>
                        </div>
                    </div>
                </div>
            </div>`;
    };

    // 3. Render Structure (3 Columns)
    container.innerHTML = `
        <h5 class="report-block-title"><i class="fas fa-bullseye me-2 text-muted"></i>5. Kullanım Amaçları</h5>
        <div class="row">
            ${generateCard('Satılık', 'sale', 'text-success', 'fa-home')}
            ${generateCard('Kiralık', 'rent', 'text-warning', 'fa-key')}
            ${generateCard('Genel (Tümü)', 'all', 'text-primary', 'fa-globe')}
        </div>
    `;

    // 4. Initialize Content
    setTimeout(() => {
        // Sale
        initPurposeColumn(uniqueId, 'sale', pSale, 'Satılık Amaçlar', pName);
        // Rent
        initPurposeColumn(uniqueId, 'rent', pRent, 'Kiralık Amaçlar', pName);
        // All
        initPurposeColumn(uniqueId, 'all', pAll, 'Genel Amaçlar', pName);
    }, 0);
}

function initPurposeColumn(uniqueId, type, data, label, pName) {
    const tableId = `table-${uniqueId}-${type}`;
    const table = document.getElementById(tableId);

    // Empty State
    if (!data || !data.purposes || data.purposes.length === 0) {
        if (table) table.innerHTML = '<tr><td class="text-center text-muted p-3">Veri Yok</td></tr>';
        return;
    }

    // Sort by count desc
    const items = [...data.purposes].sort((a, b) => b.count - a.count);

    // MASTER TOTAL SYNC: Force 'all' view to match CPL/Performance
    let total = items.reduce((sum, i) => sum + i.count, 0);
    if (type === 'all' && pName) {
        total = getProjectAuthoritativeTotal(pName);
    }

    // Render Table
    let html = `
        <thead class="table-light"><tr><th>Amaç</th><th class="text-center">Adet</th><th class="text-end">Oran</th></tr></thead>
        <tbody>
    `;
    items.forEach(p => {
        const pKey = p.purpose.replace(/\s+/g, '_');
        const cellKey = `PURPOSE_${uniqueId}_${type}_${pKey}`;

        const countValue = getCellContent('PURPOSE', cellKey, 'count', p.count, (v) => v);

        html += `
            <tr>
                <td>${p.purpose}</td>
                <td class="text-center fw-bold">${countValue}</td>
                <td class="text-end">%${p.percentage.toFixed(1)}</td>
            </tr>
        `;
    });
    html += `
            <tr class="table-info fw-bold">
                <td>Toplam</td>
                <td class="text-center">${total}</td>
                <td class="text-end">%100.0</td>
            </tr>
        </tbody>
    `;
    if (table) table.innerHTML = html;

    // Render Chart
    createPurposeReportChart(`chart-${uniqueId}-${type}`, 'pie',
        items.map(p => p.purpose),
        items.map(p => p.count),
        label);
}

// Global Helper Functions for the new layout
window.togglePurposeReportChartType = function (uniqueId, type, chartType) {
    const rootData = purposeReportStore[uniqueId];
    if (!rootData) return;

    const dataObj = rootData[type];
    if (!dataObj || !dataObj.purposes) return;

    // Sort matching table
    const items = [...dataObj.purposes].sort((a, b) => b.count - a.count);

    let label = 'Amaçlar';
    if (type === 'rent') label = 'Kiralık Amaçlar';
    if (type === 'sale') label = 'Satılık Amaçlar';
    if (type === 'all') label = 'Genel Amaçlar';

    const canvasId = `chart-${uniqueId}-${type}`;
    createPurposeReportChart(canvasId, chartType,
        items.map(p => p.purpose),
        items.map(p => p.count),
        label);

    // Update button active state
    const canvas = document.getElementById(canvasId);
    if (canvas) {
        const cardBody = canvas.closest('.card-body');
        const card = cardBody.parentElement;
        const btnGroup = card.querySelector('.btn-group');
        if (btnGroup) {
            const btns = btnGroup.querySelectorAll('button');
            btns.forEach(btn => {
                if (btn.onclick.toString().includes(`'${chartType}'`)) {
                    btn.classList.add('active');
                } else {
                    btn.classList.remove('active');
                }
            });
        }
    }
}

function createPurposeReportChart(canvasId, type, labels, data, label) {
    const canvas = document.getElementById(canvasId);
    if (!canvas) return;

    // Destroy existing if any
    if (purchasePurposeChartInstances[canvasId]) {
        purchasePurposeChartInstances[canvasId].destroy();
        delete purchasePurposeChartInstances[canvasId];
    }

    const ctx = canvas.getContext('2d');
    const backgroundColors = [
        '#007bff', '#dc3545', '#ffc107', '#28a745', '#17a2b8', '#6610f2', '#fd7e14', '#20c997'
    ];

    try {
        purchasePurposeChartInstances[canvasId] = new Chart(ctx, {
            type: type,
            data: {
                labels: labels,
                datasets: [{
                    label: label,
                    data: data,
                    backgroundColor: backgroundColors.slice(0, data.length),
                    borderColor: '#ffffff',
                    borderWidth: 1
                }]
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                plugins: {
                    legend: {
                        position: type === 'pie' ? 'bottom' : 'none',
                        display: type === 'pie'
                    }
                },
                scales: type === 'bar' ? {
                    y: {
                        beginAtZero: true,
                        ticks: { precision: 0 }
                    }
                } : {}
            }
        });
    } catch (e) {
        console.error('Error creating chart:', e);
    }
}

/* End of renderSingleProjectPurchasePurpose rewrite */
// Placeholder to consume the rest of the old function body if needed
function _unused_placeholder() {
    return;


    // Internal helper to render rows with editable cells
    const generateRows = (items, contextStr) => {
        if (!items || items.length === 0) return '<tr><td colspan="3" class="text-center text-muted py-3">Veri yok</td></tr>';

        let totalCount = 0;
        items.forEach(i => totalCount += i.count);

        let rows = items.map(i => {
            const safePurpose = i.purpose.replace(/\s+/g, '_');
            const cellKey = `PURPOSE_${uniqueId}_${contextStr}_${safePurpose}`;

            // Format function for non-edit mode (shows value + percentage)
            const formatContent = (val) => {
                const numVal = parseInt(val) || 0;
                return `<span class="fw-bold">${numVal}</span> <small class="text-muted ms-1">(%${i.percentage.toFixed(1)})</small>`;
            };

            const cellContent = getCellContent('PURPOSE', cellKey, 'count', i.count, formatContent);

            return `
            <tr>
                <td>${i.purpose}</td>
                <td class="text-end">${cellContent}</td>
                <td class="text-end text-muted small">%${i.percentage.toFixed(1)}</td>
            </tr>
        `}).join('');

        rows += `
            <tr class="table-light fw-bold border-top">
                <td>TOPLAM</td>
                <td class="text-end text-primary">${totalCount}</td>
                <td class="text-end">100%</td>
            </tr>
        `;
        return rows;
    };

    // Helper to render specific view
    const renderView = (type) => {
        let data, chartId = `chart-${type}-${uniqueId}`, colorClass, title, contextStr;

        // Reset Buttons
        const btnAll = document.getElementById(`btn-all-${uniqueId}`);
        const btnSale = document.getElementById(`btn-sale-${uniqueId}`);
        const btnRent = document.getElementById(`btn-rent-${uniqueId}`);

        // Helper to toggle classes
        const setActive = (btn, cls, isActive) => {
            if (isActive) {
                btn.classList.add('active');
                btn.classList.remove('btn-outline-' + cls);
                btn.classList.add('btn-' + cls);
            } else {
                btn.classList.remove('active');
                btn.classList.add('btn-outline-' + cls);
                btn.classList.remove('btn-' + cls);
            }
        };

        if (type === 'sale') {
            data = targetSale;
            colorClass = 'success';
            title = 'Satılık Talepler';
            contextStr = 'SALE';
            setActive(btnSale, 'success', true);
            setActive(btnRent, 'warning', false);
            setActive(btnAll, 'primary', false);
        } else if (type === 'rent') {
            data = targetRent;
            colorClass = 'warning';
            title = 'Kiralık Talepler';
            contextStr = 'RENT';
            setActive(btnSale, 'success', false);
            setActive(btnRent, 'warning', true); // Warning is standard bootstrap yellow
            setActive(btnAll, 'primary', false);
        } else {
            data = targetAll;
            colorClass = 'primary';
            title = 'Genel Dağılım';
            contextStr = 'ALL';
            setActive(btnSale, 'success', false);
            setActive(btnRent, 'warning', false);
            setActive(btnAll, 'primary', true);
        }

        const contentDiv = document.getElementById(`content-${uniqueId}`);

        if (!data || !data.purposes || data.purposes.length === 0) {
            contentDiv.innerHTML = `
                <div class="row align-items-center" style="min-height: 200px;">
                    <div class="col-12 text-center text-muted">
                        <i class="fas fa-chart-pie fa-3x mb-3 opacity-25"></i>
                        <p>Bu kategoride veri bulunamadı.</p>
                    </div>
                </div>`;
            return;
        }

        const rows = generateRows(data.purposes, contextStr);

        contentDiv.innerHTML = `
            <div class="row g-4">
                <div class="col-md-5">
                     <div class="card shadow-sm border-0 h-100 bg-light">
                        <div class="card-body d-flex flex-column justify-content-center">
                             <h6 class="text-${colorClass === 'warning' ? 'dark' : colorClass} fw-bold text-center mb-3 text-uppercase small ls-1">${title}</h6>
                             <div style="height:220px; position:relative;"><canvas id="${chartId}"></canvas></div>
                        </div>
                     </div>
                </div>
                 <div class="col-md-7">
                     <div class="card shadow-sm border-0 h-100">
                        <div class="card-body p-0 overflow-hidden">
                             <div class="table-responsive h-100">
                                 <table class="table table-hover table-striped mb-0 align-middle">
                                     <thead class="bg-${colorClass} text-white">
                                        <tr>
                                            <th class="ps-3 border-0">Amaç</th>
                                            <th class="text-end border-0">Talep</th>
                                            <th class="text-end border-0 pe-3">Oran</th>
                                        </tr>
                                     </thead>
                                     <tbody>${rows}</tbody>
                                 </table>
                             </div>
                        </div>
                     </div>
                </div>
            </div>
        `;

        // Render Chart
        setTimeout(() => {
            createPurposeChart(chartId, 'doughnut', data.purposes, title);
        }, 50);
    };

    // Attach Listeners
    document.getElementById(`btn-all-${uniqueId}`).onclick = () => renderView('all');
    document.getElementById(`btn-sale-${uniqueId}`).onclick = () => renderView('sale');
    document.getElementById(`btn-rent-${uniqueId}`).onclick = () => renderView('rent');

    // Initial Load - Default to All
    renderView('all');
}

// REDECLARING TO KEEP GLOBAL SCOPE CLEAN IF NEEDED OR REMOVE OLD one
function generateRowsMinimal(items) { return ""; } // No-op as we moved logic inside

function updateExpensesTotal() {
    const totalEl = document.getElementById('expensesTotal');
    if (!totalEl) return;
    let total = 0;
    currentExpenses.forEach(e => total += e.amount_tl);
    totalEl.textContent = formatTL(total);
}

// ... EXISTING LOGIC BELOW ... (load functions will now call renderAllProjectReportsUnified)
async function loadPlatformCostAnalysis(dateFrom, dateTo) {
    const url = `/api/v1/leads?date_from=${dateFrom}&date_to=${dateTo}&limit=10000`;
    try {
        console.log(`Loading Platform Cost Analysis from: ${url}`);
        const json = await safeFetchJSON(url);
        let leads = [];
        if (json.success && json.data && json.data.leads) leads = json.data.leads;
        else if (Array.isArray(json.data)) leads = json.data;

        console.log(`Loaded ${leads.length} leads from API`);
        currentMonthLeads = leads;

        console.log('=== BUILDING PROJECT STATS ===');
        console.log('Leads count:', leads.length);
        console.log('currentExpenses:', currentExpenses);
        console.log('currentExpenses count:', currentExpenses ? currentExpenses.length : 0);

        if (!currentMonthLeads || currentMonthLeads.length === 0) {
            console.warn('No leads returned from API');
            const container = document.getElementById('projectReportsContainer');
            if (container) {
                container.innerHTML = '<div class="alert alert-warning">Seçilen tarih aralığı için veri bulunamadı.</div>';
            }
            return;
        }

        currentProjectStats = buildProjectStats(leads, currentExpenses);

        // CRITICAL: Load Purchase Purpose Report to get authoritative lead counts
        const ppUrl = `/api/v1/reports/purchase-purpose?date_from=${dateFrom}&date_to=${dateTo}`;
        console.log(`Loading Purchase Purpose Report from: ${ppUrl}`);
        const ppJson = await safeFetchJSON(ppUrl);

        // Map project names to their total lead counts from backend
        projectLeadCounts = {};
        if (ppJson.success && ppJson.data && ppJson.data.project_breakdown) {
            ppJson.data.project_breakdown.forEach(proj => {
                let totalCount = 0;
                if (proj.purposes) {
                    proj.purposes.forEach(p => {
                        totalCount += p.count || 0;
                    });
                }
                projectLeadCounts[proj.project_name] = totalCount;
                console.log(`Project ${proj.project_name}: ${totalCount} leads`);
            });
        }
        console.log('Project Lead Counts from Backend:', projectLeadCounts);

        // TRIGGER THE UNIFIED RENDERER
        console.log('Calling renderAllProjectReportsUnified');
        renderAllProjectReportsUnified();
        console.log('renderAllProjectReportsUnified completed');

    } catch (e) {
        console.error('Platform Analysis Error:', e);
        const container = document.getElementById('projectReportsContainer');
        if (container) {
            container.innerHTML = '<div class="alert alert-danger">Platform analizi yüklenirken hata oluştu: ' + e.message + '</div>';
        }
    }
}


function renderPositiveLeadsDetails(leads) {
    const container = document.getElementById('positiveLeadsContainer');
    if (!container) return;
    container.innerHTML = '';

    const positiveLeads = leads.filter(l => {
        let status = l.son_gorusme_sonucu || l.SonGorusmeSonucu || '';
        if (status.toUpperCase() === 'RANDEVU' || status.toUpperCase() === 'OLUMLU') return true;
        const visit = (l.satis_ofisi_ziyareti || l.SatisOfisiZiyareti || '').toString().toLowerCase();
        return visit && visit !== '0' && visit !== 'hayır' && visit !== 'hayir' && visit !== '';
    });

    if (positiveLeads.length === 0) {
        container.innerHTML = '<div class="alert alert-warning border-0 shadow-sm">Olumlu görüşme veya ziyaret bulunamadı.</div>';
        return;
    }

    const projects = {};
    positiveLeads.forEach(l => {
        let pName = normalizeProjectNameForGrouping(l.proje_adi || l.ProjeAdi);
        if (pName.toLowerCase().includes('sanayi')) pName = 'Model Sanayi Merkezi';
        if (pName.toLowerCase().includes('kuyum')) pName = 'Model Kuyum Merkezi';
        if (!projects[pName]) projects[pName] = [];
        projects[pName].push(l);
    });

    Object.keys(projects).sort().forEach(pName => {
        const pLower = pName.toLowerCase();
        if (pName === 'Diğer' || pLower === 'diğer' || pLower === 'diger' || pLower === 'belirtilmemiş') return;
        const pLeads = projects[pName];
        const isKuyum = pLower.includes('kuyum');
        const headerClass = isKuyum ? 'premium-header-kuyum' : 'premium-header-sanayi';

        pLeads.sort((a, b) => new Date(b.talep_gelis_tarihi) - new Date(a.talep_gelis_tarihi));

        let rows = '';
        pLeads.forEach(l => {
            const date = l.talep_gelis_tarihi || l.TalepGelisTarihi || '-';
            const name = l.musteri_adi_soyadi || l.MusteriAdiSoyadi || '-';
            const pers = l.atanan_personel || l.AtananPersonel || '-';
            const note = l.son_gorusme_notu || l.SonGorusmeNotu || '';
            const isVisit = (l.satis_ofisi_ziyareti || '').toString().toLowerCase() === 'evet';

            rows += `
                <tr>
                    <td class="text-nowrap"><i class="far fa-calendar-alt me-2 text-muted"></i>${date}</td>
                    <td class="fw-bold">${name}</td>
                    <td><span class="badge bg-light text-dark border"><i class="fas fa-user me-1"></i>${pers}</span></td>
                    <td>
                        ${isVisit ? '<span class="badge bg-info me-2"><i class="fas fa-building me-1"></i>Ziyaret</span>' : ''}
                        <small class="text-muted">${note}</small>
                    </td>
                </tr>
            `;
        });

        const card = document.createElement('div');
        card.className = 'premium-card fade-in';
        card.innerHTML = `
            <div class="${headerClass}">
                <i class="fas fa-thumbs-up me-3"></i>
                <span class="flex-grow-1">${pName} - Önemli Lead Detayları</span>
                <span class="badge bg-white text-dark rounded-pill">Toplam: ${pLeads.length}</span>
            </div>
            <div class="card-body p-0">
                <div class="table-responsive">
                    <table class="table premium-table">
                        <thead>
                            <tr>
                                <th>Tarih</th>
                                <th>Müşteri</th>
                                <th>Personel</th>
                                <th>Detay / Not</th>
                            </tr>
                        </thead>
                        <tbody>${rows}</tbody>
                    </table>
                </div>
            </div>
        `;
        container.appendChild(card);
    });
}

function normalizeProjectNameForGrouping(name) {
    if (!name) return 'Diğer';
    return name.trim();
}

function renderSalesPersonnelChart(data, type) {
    const ctx = document.getElementById('salesPersonnelChart');
    if (!ctx) return;

    if (salesPersonnelChartInstance) {
        salesPersonnelChartInstance.destroy();
    }

    const labels = [];
    const points = [];

    // Sort personnel by lead count desc
    const personnel = [...(data.personnel || [])].sort((a, b) => b.total_leads - a.total_leads);

    personnel.forEach(p => {
        if (p.total_leads > 0) {
            labels.push(p.personel_adi);
            points.push(p.total_leads);
        }
    });

    const backgroundColors = [
        '#007bff', '#dc3545', '#ffc107', '#28a745', '#17a2b8', '#6610f2', '#fd7e14', '#20c997', '#343a40'
    ];

    salesPersonnelChartInstance = new Chart(ctx, {
        type: type,
        data: {
            labels: labels,
            datasets: [{
                label: 'Toplam Lead',
                data: points,
                backgroundColor: backgroundColors.slice(0, points.length)
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: {
                    position: type === 'pie' ? 'bottom' : 'top',
                    display: type === 'pie'
                }
            }
        }
    });
}

function updateSalesChartType(type) {
    if (currentSalesData) {
        renderSalesPersonnelChart(currentSalesData, type);
    }
}


// ==========================================
// 2. PURCHASE PURPOSE LOGIC (Updated for 3 views: General, Satılık, Kiralık)
// ==========================================
async function loadPurchasePurposeReport(dateFrom, dateTo) {
    try {
        const baseUrl = `/api/v1/reports/purchase-purpose?date_from=${dateFrom}&date_to=${dateTo}`;

        // Fetch All, Satılık, and Kiralık data in parallel
        const [dataAll, dataSale, dataRent] = await Promise.all([
            safeFetchJSON(baseUrl), // General / All
            safeFetchJSON(baseUrl + '&lead_type=Satılık'), // Satılık
            safeFetchJSON(baseUrl + '&lead_type=Kiralık') // Kiralık
        ]);

        if (dataAll.success && dataSale.success && dataRent.success) {
            currentPurposeData = { all: dataAll.data, sale: dataSale.data, rent: dataRent.data };
            // Render the purchase purpose content to generate charts for Excel export
            renderPurchasePurposeContent(dataAll.data, dataSale.data, dataRent.data);
        } else {
            console.error('One or more purchase purpose reports failed');
        }

    } catch (e) {
        console.error('Purchase Purpose fetch failed:', e);
    }
}

// Global store to toggle charts within the 3 sections if needed
let currentPurposeDataSets = {};
let currentPurposeData = {}; // Store raw data for Excel export

function renderPurchasePurposeContent(dataAll, dataSale, dataRent) {
    const container = document.getElementById('purchasePurposeContent');
    if (!container) return;

    // Store globally for export
    currentPurposeData = { all: dataAll, sale: dataSale, rent: dataRent };

    container.innerHTML = '';

    // Clear existing charts
    Object.values(purchasePurposeChartInstances).forEach(chart => chart.destroy());
    purchasePurposeChartInstances = {};

    if (!dataAll.project_breakdown || dataAll.project_breakdown.length === 0) {
        container.innerHTML = '<div class="alert alert-info">Bu ay için görüntülenecek veri bulunamadı.</div>';
        return;
    }

    // Iterate through projects found in 'All' data
    dataAll.project_breakdown.forEach((projectAll, index) => {
        // Skip Test Project, Genel (Tümü) and Diğer
        const pNameLower = projectAll.project_name.toLowerCase();
        if (projectAll.project_name === 'Test Project' ||
            projectAll.project_name === 'Genel (Tümü)' ||
            pNameLower === 'diğer' ||
            pNameLower === 'diger' ||
            pNameLower === 'belirtilmemiş') return;

        // Find corresponding project data in other datasets
        const projectSale = dataSale.project_breakdown ? dataSale.project_breakdown.find(p => p.project_name === projectAll.project_name) : null;
        const projectRent = dataRent.project_breakdown ? dataRent.project_breakdown.find(p => p.project_name === projectAll.project_name) : null;

        const card = document.createElement('div');
        card.className = 'card mb-5 purchase-purpose-card'; // Add class for export selector
        card.setAttribute('data-project', projectAll.project_name);

        const header = document.createElement('div');
        header.className = 'card-header bg-dark text-white';
        header.innerHTML = `<h5 class="mb-0"><i class="fas fa-building me-2"></i>${projectAll.project_name}</h5>`;
        card.appendChild(header);

        const body = document.createElement('div');
        body.className = 'card-body';

        // Create 3 columns: Satılık, Kiralık, Genel
        const row = document.createElement('div');
        row.className = 'row';

        // 1. Satılık
        const colSale = createPurposeColumn('Satılık', projectSale, index, 'sale', 'bg-success text-white');
        row.appendChild(colSale);

        // 2. Kiralık
        const colRent = createPurposeColumn('Kiralık', projectRent, index, 'rent', 'bg-warning text-dark');
        row.appendChild(colRent);

        // 3. Genel (All)
        const colAll = createPurposeColumn('Genel (Tümü)', projectAll, index, 'all', 'bg-primary text-white');
        row.appendChild(colAll);

        body.appendChild(row);
        card.appendChild(body);
        container.appendChild(card);

        // Initialize Charts (use setTimeout to ensure DOM is ready)
        setTimeout(() => {
            if (projectSale) createPurposeChart(`chart-sale-${index}`, 'pie', projectSale.purposes, 'Kullanım Amacı');
            if (projectRent) createPurposeChart(`chart-rent-${index}`, 'pie', projectRent.purposes, 'Kullanım Amacı');
            if (projectAll) createPurposeChart(`chart-all-${index}`, 'pie', projectAll.purposes, 'Kullanım Amacı');
        }, 0);
    });
}

function createPurposeColumn(title, projectData, index, typeSuffix, headerClass) {
    const col = document.createElement('div');
    col.className = 'col-lg-4 mb-4';

    if (!projectData || !projectData.purposes || projectData.purposes.length === 0) {
        col.innerHTML = `
            <div class="card h-100 border-0 shadow-sm">
                <div class="card-header ${headerClass} py-2"><h6 class="mb-0 text-center">${title}</h6></div>
                <div class="card-body text-center text-muted d-flex align-items-center justify-content-center">
                    Veri Yok
                </div>
            </div>`;
        return col;
    }

    const canvasId = `chart-${typeSuffix}-${index}`;

    col.innerHTML = `
        <div class="card h-100 border-0 shadow-sm chart-card-container">
             <div class="card-header ${headerClass} py-2"><h6 class="mb-0 text-center">${title}</h6></div>
             <div class="card-body p-2">
                <div style="position: relative; height:200px; width:100%" class="mb-3 canvas-container">
                    <canvas id="${canvasId}"></canvas>
                </div>
                <div class="table-responsive">
                    <table class="table table-bordered table-striped table-sm" style="font-size:0.85rem">
                        <thead><tr><th>Amaç</th><th>Adet</th><th>%</th></tr></thead>
                        <tbody>${generateRows(projectData.purposes)}</tbody>
                    </table>
                </div>
             </div>
        </div>
    `;
    return col;
}


function generateRows(items) {
    if (!items || items.length === 0) return '';
    let html = items.map(item => `
        <tr>
            <td>${item.purpose}</td>
            <td>${item.count}</td>
            <td>%${item.percentage.toFixed(1)}</td>
        </tr>
    `).join('');
    // Total Row
    const total = items.reduce((sum, item) => sum + item.count, 0);
    html += `<tr class="table-info fw-bold"><td>Toplam</td><td>${total}</td><td>%100</td></tr>`;
    return html;
}

function createPurposeChart(canvasId, type, items, label) {
    const ctx = document.getElementById(canvasId);
    if (!ctx) return;

    if (purchasePurposeChartInstances[canvasId]) {
        purchasePurposeChartInstances[canvasId].destroy();
    }

    const labels = items.map(i => i.purpose);
    const data = items.map(i => i.count);
    const backgroundColors = ['#007bff', '#dc3545', '#ffc107', '#28a745', '#17a2b8', '#6610f2', '#fd7e14', '#20c997'];

    purchasePurposeChartInstances[canvasId] = new Chart(ctx, {
        type: type,
        data: {
            labels: labels,
            datasets: [{
                label: label,
                data: data,
                backgroundColor: backgroundColors.slice(0, data.length)
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: { position: 'bottom', labels: { boxWidth: 10, font: { size: 10 } } }
            }
        }
    });
}


// ==========================================
// 3. EXPENSES REPORT LOGIC
// ==========================================
async function loadExpensesReport(dateFrom, dateTo) {
    console.log('🔥🔥🔥 loadExpensesReport CALLED 🔥🔥🔥');
    console.log('Parameters - dateFrom:', dateFrom, 'dateTo:', dateTo);

    try {
        let url;
        if (dateFrom && dateTo) {
            // Use the passed parameters - this is more reliable
            url = `/api/v1/expenses?date_from=${dateFrom}&date_to=${dateTo}`;
            console.log(`📡 Loading expenses for date range: ${dateFrom} to ${dateTo}`);
        } else {
            // Fallback to month picker if it exists
            const monthPicker = document.getElementById('monthPicker');
            if (monthPicker && monthPicker.value) {
                const monthVal = monthPicker.value;
                url = `/api/v1/expenses?month=${monthVal}`;
                console.log(`📡 Loading expenses for month: ${monthVal}`);
            } else {
                console.warn('⚠️ No date range provided and monthPicker not found');
                return;
            }
        }

        console.log('🌐 Fetching expenses from:', url);
        const response = await fetch(url);

        // Check if response is JSON (not HTML login page)
        const contentType = response.headers.get("content-type");
        if (contentType && contentType.indexOf("application/json") !== -1) {
            const data = await response.json();
            console.log('✅ Expenses API response:', data);

            if (data.success) {
                currentExpenses = data.data.expenses || []; // Store for CPL analysis
                renderExpensesTable(currentExpenses);
            } else {
                console.error('❌ Expenses API returned success=false');
            }
        } else {
            console.error('❌ Expenses API returned non-JSON response (possibly redirect to login)');
        }
    } catch (e) {
        console.error('💥 Expenses fetch failed:', e);
    }
}

function renderExpensesTable(expenses) {
    console.log('🎯 renderExpensesTable CALLED with expenses:', expenses);
    const tbody = document.querySelector('#tblExpenses tbody');
    const totalEl = document.getElementById('expensesTotal');

    console.log('tbody element:', tbody);
    console.log('totalEl element:', totalEl);

    // If elements don't exist (e.g., on monthly_reports page), just skip rendering
    if (!tbody) {
        console.error('❌ Expenses table tbody not found on current page - skipping render');
        return;
    }

    console.log('✅ Found tbody element, proceeding with render');
    tbody.innerHTML = '';

    if (!expenses || expenses.length === 0) {
        console.log('⚠️ No expenses data to display');
        tbody.innerHTML = '<tr><td colspan="7" class="text-center">Bu ay için gider kaydı yok</td></tr>';
        if (totalEl) totalEl.textContent = '₺0,00';
        return;
    }

    console.log(`📊 Rendering ${expenses.length} expense records`);
    let total = 0;
    expenses.forEach(e => {
        total += e.amount_tl;
        const tr = document.createElement('tr');
        tr.innerHTML = `
            <td>${e.id}</td>
            <td>${e.month}</td>
            <td class="fw-bold">${e.platform}</td>
            <td>${e.project}</td>
            <td class="fw-bold">${formatTL(e.amount_tl)}</td>
            <td><small>${e.notes || ''}</small></td>
            <td class="small">${formatDateTime(e.created_at)}</td>
        `;
        tbody.appendChild(tr);
    });

    // Add Grand Total Row to table itself
    const totalRow = document.createElement('tr');
    totalRow.className = 'table-secondary fw-bold';
    totalRow.innerHTML = `
        <td colspan="4" class="text-end">GENEL HARCAMA TOPLAMI:</td>
        <td class="text-primary">${formatTL(total)}</td>
        <td colspan="2"></td>
    `;
    tbody.appendChild(totalRow);

    console.log(`✅ Expenses table rendered successfully. Total: ${formatTL(total)}`);

    if (totalEl) totalEl.textContent = formatTL(total);
}

// ==========================================
// BUDGET LOADING LOGIC
// ==========================================
async function loadBudgets(dateFrom, dateTo) {
    console.log('💰 loadBudgets CALLED');
    console.log('dateFrom:', dateFrom, 'dateTo:', dateTo);

    try {
        const url = `/api/v1/budgets/stats?start_date=${dateFrom}&end_date=${dateTo}`;
        console.log('🌐 Fetching budgets from:', url);
        const data = await safeFetchJSON(url);
        console.log('✅ Budgets API response:', data);

        if (Array.isArray(data)) {
            currentBudgets = data;
            console.log(`✅ Loaded ${currentBudgets.length} budget records`);
            console.log('💰 Budget stats:', currentBudgets);
        } else {
            console.error('❌ Budgets API did not return an array');
            currentBudgets = [];
        }
    } catch (e) {
        console.error('💥 Budgets fetch failed:', e);
        currentBudgets = [];
    }
}

// ==========================================
// 4. PLATFORM COST ANALYSIS (CPL) LOGIC
// ==========================================
// (Previous functions kept for redundancy or partial usage)
function renderPlatformAnalysisTable(stats) { /* No-op, replaced by Unified */ }
function renderOfficeVisitsTable(leads) { /* No-op, replaced by Unified */ }
function renderProjectSalesPerformance(leads) { /* No-op, replaced by Unified */ }
function renderPositiveLeadsDetails(leads) { /* No-op, replaced by Unified */ }

function renderOfficeVisitsTable(leads) {
    const container = document.getElementById('officeVisitsContainer');
    if (!container) return;
    container.innerHTML = '';

    const visitedLeads = leads.filter(l => {
        const val = (l.satis_ofisi_ziyareti || l.SatisOfisiZiyareti || '').toString().toLowerCase();
        return val && val !== '0' && val !== 'hayır' && val !== 'hayir' && val !== '' && val !== 'belirtilmemiş';
    });

    if (visitedLeads.length === 0) {
        container.innerHTML = '<div class="alert alert-info border-0 shadow-sm">Bu ay için Satış Ofisi Ziyareti bulunamadı.</div>';
        return;
    }

    const projects = {};
    visitedLeads.forEach(l => {
        let pName = normalizeProjectNameForGrouping(l.proje_adi || l.ProjeAdi);
        if (pName.toLowerCase().includes('sanayi')) pName = 'Model Sanayi Merkezi';
        if (pName.toLowerCase().includes('kuyum')) pName = 'Model Kuyum Merkezi';
        if (!projects[pName]) projects[pName] = [];
        projects[pName].push(l);
    });

    Object.keys(projects).sort().forEach(pName => {
        const pLower = pName.toLowerCase();
        if (pName === 'Diğer' || pLower === 'diğer' || pLower === 'diger' || pLower === 'belirtilmemiş') return;
        const pLeads = projects[pName];
        const isKuyum = pLower.includes('kuyum');
        const headerClass = isKuyum ? 'premium-header-kuyum' : 'premium-header-sanayi';

        pLeads.sort((a, b) => {
            const dateA = a.randevu_tarihi || a.RandevuTarihi || a.birebir_gorusme_tarihi || a.BirebirGorusmeTarihi || a.talep_gelis_tarihi || a.TalepGelisTarihi || '';
            const dateB = b.randevu_tarihi || b.RandevuTarihi || b.birebir_gorusme_tarihi || b.BirebirGorusmeTarihi || b.talep_gelis_tarihi || b.TalepGelisTarihi || '';
            return new Date(dateB) - new Date(dateA);
        });

        let rows = '';
        pLeads.forEach(l => {
            // Use Randevu Tarihi or Birebir Gorusme Tarihi if available for the visit date, instead of Lead creation date
            const date = l.randevu_tarihi || l.RandevuTarihi || l.birebir_gorusme_tarihi || l.BirebirGorusmeTarihi || l.talep_gelis_tarihi || l.TalepGelisTarihi || '-';
            const name = l.musteri_adi_soyadi || l.MusteriAdiSoyadi || '-';
            const pers = l.atanan_personel || l.AtananPersonel || '-';
            const source = l.ilk_musteri_kaynagi || l.IlkMusteriKaynagi || '-';
            const note = l.son_gorusme_notu || l.SonGorusmeNotu || '';

            rows += `
                <tr>
                    <td class="text-nowrap"><i class="far fa-calendar-check me-2 text-muted"></i>${date}</td>
                    <td class="fw-bold">${name}</td>
                    <td><span class="badge bg-light text-dark border">${pers}</span></td>
                    <td><span class="badge bg-secondary-soft text-secondary">${source}</span></td>
                    <td><small class="text-muted">${note.substring(0, 80)}${note.length > 80 ? '...' : ''}</small></td>
                </tr>
            `;
        });

        const card = document.createElement('div');
        card.className = 'premium-card fade-in';
        card.innerHTML = `
            <div class="${headerClass}">
                <i class="fas fa-building me-3"></i>
                <span class="flex-grow-1">${pName} - Satış Ofisi Ziyaretleri</span>
                <span class="badge bg-white text-dark rounded-pill">Toplam: ${pLeads.length}</span>
            </div>
            <div class="card-body p-0">
                <div class="table-responsive">
                    <table class="table premium-table">
                        <thead>
                            <tr>
                                <th>Ziyaret Tarihi</th>
                                <th>Müşteri</th>
                                <th>Personel</th>
                                <th>Kaynak</th>
                                <th>Notlar</th>
                            </tr>
                        </thead>
                        <tbody>${rows}</tbody>
                    </table>
                </div>
            </div>
        `;
        container.appendChild(card);
    });
}

// ==========================================
// HELPERS FOR DATA UNIFICATION
// ==========================================
function getReportingProject(lead) {
    let projName = lead.proje_adi || lead.ProjeAdi || lead.Proje || 'Diğer';
    const sourceVal = lead.ilk_musteri_kaynagi || lead.IlkMusteriKaynagi || '';
    const source = sourceVal.toLowerCase();

    // Sahibinden always goes to MSM for reporting consistency
    if (source.includes('sahibinden')) {
        return 'Model Sanayi Merkezi';
    }
    return projName;
}

function isValidLeadForTotal(lead) {
    // 1. Check Visibility (Hidden Leads)
    const leadKey = getLeadKey(lead);
    const isHidden = getEffectiveValue('LEAD_VISIBILITY', leadKey, 'hidden', 'false') === 'true';
    if (isHidden) return false;

    // 2. Original Filter Logic
    const status = (lead.son_gorusme_sonucu || '').toLowerCase();
    const visit = (lead.satis_ofisi_ziyareti || '').toString().toLowerCase();
    // Exclude visits/walk-ins from the "Marketing Lead" totals
    if (status.includes('ziyaret') || visit === '1' || visit === 'evet' || status === 'satış ofisi ziy.') {
        return false;
    }
    return true;
}

function getLeadPlatform(lead) {
    const sourceVal = lead.ilk_musteri_kaynagi || lead.IlkMusteriKaynagi || '';
    const source = sourceVal.toLowerCase();

    if (source.includes('instagram') || source.includes('facebook') || source.includes('whatsapp') || source.includes('ig/')) {
        return 'Meta';
    }
    if (source.includes('web') || source.includes('internet') || source.includes('google') || source.includes('site')) {
        return 'Google';
    }
    if (source.includes('sahibinden')) {
        return 'Sahibinden';
    }
    return null;
}

function normalizeProjectName(name) {
    if (!name) return 'diğer';
    let n = name.toLowerCase().trim();
    // Remove common suffixes to match expenses with leads
    n = n.replace(' merkezi', '')
        .replace(' merkez', '')
        .replace(' 1. etap', '')
        .replace(' 1.etap', '')
        .replace(' etap', '')
        .replace(' projesi', '');
    // Remove extraneous punctuation
    n = n.replace(/[.\-]/g, '');
    return n.trim();
}

function buildProjectStats(leads, expenses) {
    const stats = {};

    // Helper to init project stats - use normalized key for lookup but keep display name
    const getStats = (projName) => {
        const key = normalizeProjectName(projName);
        if (!stats[key]) {
            stats[key] = {
                name: projName,
                googleCost: 0,
                metaCost: 0,
                sahibindenCost: 0,
                googleLeads: 0,
                metaLeads: 0,
                sahibindenLeads: 0,
                totalLeads: 0,
                totalMonthlyLeads: {} // Track total leads per month per platform
            };
        }
        return stats[key];
    };

    // A. Process Expenses and calculate proportional costs
    // Group expenses by month and project
    console.log('=== buildProjectStats CALLED ===');
    console.log('Received leads:', leads ? leads.length : 0);
    console.log('Received expenses:', expenses ? expenses.length : 0);
    if (!expenses || expenses.length === 0) {
        console.error('⚠️⚠️⚠️ NO EXPENSES DATA in buildProjectStats! ⚠️⚠️⚠️');
    }

    const expensesByMonth = {};
    console.log('=== PROCESSING EXPENSES ===');
    console.log('Total expenses received:', expenses ? expenses.length : 0);

    if (!expenses || expenses.length === 0) {
        console.warn('No expenses to process, skipping expense calculation');
        expenses = []; // Ensure it's an array
    }

    expenses.forEach(exp => {
        const month = exp.month; // YYYY-MM format
        if (!expensesByMonth[month]) {
            expensesByMonth[month] = { google: {}, meta: {}, sahibinden: {} };
        }

        let pName = exp.project || 'Diğer';
        const originalPName = pName;

        // Normalize project name: Remove etap suffixes to match base project names
        // "Model Sanayi Merkezi 1. Etap" -> "Model Sanayi Merkezi"
        // "Model Kuyum Merkezi 4. Etap" -> "Model Kuyum Merkezi"
        pName = pName.replace(/\s+\d+\.\s*Etap/i, '').trim();

        const platform = (exp.platform || '').toLowerCase();

        console.log(`Expense: ${exp.amount_tl} TL, Platform: "${platform}", Project: "${originalPName}" → "${pName}", Month: ${month}`);

        // Map "Other" platform to Sahibinden for Model Sanayi
        if (platform.includes('other') || platform.includes('sahibinden')) {
            pName = 'Model Sanayi Merkezi';
            if (!expensesByMonth[month].sahibinden[pName]) expensesByMonth[month].sahibinden[pName] = 0;
            expensesByMonth[month].sahibinden[pName] += exp.amount_tl;
            console.log(`  → Added to SAHIBINDEN: ${pName} = ${expensesByMonth[month].sahibinden[pName]}`);
        } else if (platform.includes('google')) {
            if (!expensesByMonth[month].google[pName]) expensesByMonth[month].google[pName] = 0;
            expensesByMonth[month].google[pName] += exp.amount_tl;
            console.log(`  → Added to GOOGLE: ${pName} = ${expensesByMonth[month].google[pName]}`);
        } else if (platform.includes('meta') || platform.includes('facebook') || platform.includes('instagram')) {
            if (!expensesByMonth[month].meta[pName]) expensesByMonth[month].meta[pName] = 0;
            expensesByMonth[month].meta[pName] += exp.amount_tl;
            console.log(`  → Added to META: ${pName} = ${expensesByMonth[month].meta[pName]}`);
        }
    });

    console.log('=== FINAL EXPENSES BY MONTH ===');
    console.log(JSON.stringify(expensesByMonth, null, 2));

    // B. First pass: Count all leads by month AND by date range to get both monthly totals and filtered totals
    const monthlyLeadCounts = {}; // { "2025-12": { "Model Sanayi": { google: 50, meta: 30 } } }
    const filteredLeadCounts = {}; // Leads in the selected date range per project/platform

    const seenLeadsForMonthly = new Set();
    const seenLeadsForFiltered = new Set();

    leads.forEach(lead => {
        if (!isValidLeadForTotal(lead)) return;
        const leadKey = lead.musteri_id || (lead.MusteriAdiSoyadi + (lead.TalepGelisTarihi || ''));

        const leadDate = lead.TalepGelisTarihi || lead.talep_gelis_tarihi || '';
        if (!leadDate) return;

        const month = leadDate.substring(0, 7); // YYYY-MM
        const projName = getReportingProject(lead);
        const platform = getLeadPlatform(lead);

        // Count for monthly totals (for proportional calculation)
        if (!seenLeadsForMonthly.has(leadKey + '_monthly')) {
            seenLeadsForMonthly.add(leadKey + '_monthly');
            if (!monthlyLeadCounts[month]) monthlyLeadCounts[month] = {};
            if (!monthlyLeadCounts[month][projName]) {
                monthlyLeadCounts[month][projName] = { google: 0, meta: 0, sahibinden: 0 };
            }

            if (platform === 'Google') monthlyLeadCounts[month][projName].google++;
            else if (platform === 'Meta') monthlyLeadCounts[month][projName].meta++;
            else if (platform === 'Sahibinden') monthlyLeadCounts[month][projName].sahibinden++;
        }

        // Count for filtered date range
        if (!seenLeadsForFiltered.has(leadKey + '_filtered')) {
            seenLeadsForFiltered.add(leadKey + '_filtered');
            if (!filteredLeadCounts[projName]) {
                filteredLeadCounts[projName] = { google: 0, meta: 0, sahibinden: 0 };
            }

            if (platform === 'Google') filteredLeadCounts[projName].google++;
            else if (platform === 'Meta') filteredLeadCounts[projName].meta++;
            else if (platform === 'Sahibinden') filteredLeadCounts[projName].sahibinden++;
        }
    });

    console.log('Monthly lead counts (all leads in each month):', monthlyLeadCounts);
    console.log('Filtered lead counts (leads in selected date range):', filteredLeadCounts);

    // C. Calculate proportional expenses for filtered date range
    // NEW LOGIC: Only include expenses from months where we have filtered leads
    // Calculate based on lead proportion in the filtered date range
    const proportionalExpenses = {}; // { "Model Sanayi": { google: 1234.56, meta: 5678.90 } }

    // Build a map of which months have filtered leads
    const monthsWithFilteredLeads = new Set();
    leads.forEach(lead => {
        if (!isValidLeadForTotal(lead)) return;
        const leadDate = lead.TalepGelisTarihi || lead.talep_gelis_tarihi || '';
        if (!leadDate) return;
        const month = leadDate.substring(0, 7); // YYYY-MM
        monthsWithFilteredLeads.add(month);
    });

    console.log('Months with filtered leads:', Array.from(monthsWithFilteredLeads));

    Object.keys(filteredLeadCounts).forEach(projName => {
        proportionalExpenses[projName] = { google: 0, meta: 0, sahibinden: 0 };

        // Only process expenses for months that have filtered leads
        Object.keys(expensesByMonth).forEach(month => {
            // SKIP this month if it has no filtered leads
            if (!monthsWithFilteredLeads.has(month)) {
                console.log(`Skipping ${month} - no filtered leads in this month`);
                return;
            }

            const monthExpenses = expensesByMonth[month];
            const monthLeads = monthlyLeadCounts[month]?.[projName];
            const filteredLeads = filteredLeadCounts[projName];

            if (!monthLeads) return; // No leads in this month for this project

            // Google
            if (monthExpenses.google[projName] && monthLeads.google > 0 && filteredLeads.google > 0) {
                const proportion = filteredLeads.google / monthLeads.google;
                const proportionalCost = monthExpenses.google[projName] * proportion;
                proportionalExpenses[projName].google += proportionalCost;
                console.log(`${projName} Google ${month}: ${filteredLeads.google}/${monthLeads.google} leads = ${(proportion * 100).toFixed(1)}% of ${monthExpenses.google[projName]} = ${proportionalCost.toFixed(2)}`);
            }

            // Meta
            if (monthExpenses.meta[projName] && monthLeads.meta > 0 && filteredLeads.meta > 0) {
                const proportion = filteredLeads.meta / monthLeads.meta;
                const proportionalCost = monthExpenses.meta[projName] * proportion;
                proportionalExpenses[projName].meta += proportionalCost;
                console.log(`${projName} Meta ${month}: ${filteredLeads.meta}/${monthLeads.meta} leads = ${(proportion * 100).toFixed(1)}% of ${monthExpenses.meta[projName]} = ${proportionalCost.toFixed(2)}`);
            }

            // Sahibinden
            if (monthExpenses.sahibinden[projName] && monthLeads.sahibinden > 0 && filteredLeads.sahibinden > 0) {
                const proportion = filteredLeads.sahibinden / monthLeads.sahibinden;
                const proportionalCost = monthExpenses.sahibinden[projName] * proportion;
                proportionalExpenses[projName].sahibinden += proportionalCost;
                console.log(`${projName} Sahibinden ${month}: ${filteredLeads.sahibinden}/${monthLeads.sahibinden} leads = ${(proportion * 100).toFixed(1)}% of ${monthExpenses.sahibinden[projName]} = ${proportionalCost.toFixed(2)}`);
            }
        });
    });

    console.log('Proportional expenses for filtered date range:', proportionalExpenses);

    // D. Process Leads in selected date range and assign proportional costs
    const seenLeads = new Set();

    leads.forEach(lead => {
        // Skip invalid leads (visits) for the main counting
        if (!isValidLeadForTotal(lead)) return;

        // UNIQUE CHECK: avoid double counting
        const leadKey = lead.musteri_id || (lead.MusteriAdiSoyadi + (lead.TalepGelisTarihi || ''));
        if (seenLeads.has(leadKey)) return;
        seenLeads.add(leadKey);

        const projName = getReportingProject(lead);
        const p = getStats(projName);

        if ((!p.name || p.name === 'Diğer' || p.name.length < projName.length) && projName !== 'Diğer') {
            p.name = projName;
        }

        const platform = getLeadPlatform(lead);

        // Assign proportional cost per lead based on platform
        const filteredCounts = filteredLeadCounts[projName];
        const propExpenses = proportionalExpenses[projName];

        if (filteredCounts && propExpenses) {
            if (platform === 'Meta' && filteredCounts.meta > 0) {
                const costPerLead = propExpenses.meta / filteredCounts.meta;
                p.metaCost += costPerLead;
                p.metaLeads++;
                p.totalLeads++;
            } else if (platform === 'Google' && filteredCounts.google > 0) {
                const costPerLead = propExpenses.google / filteredCounts.google;
                p.googleCost += costPerLead;
                p.googleLeads++;
                p.totalLeads++;
            } else if (platform === 'Sahibinden' && filteredCounts.sahibinden > 0) {
                const costPerLead = propExpenses.sahibinden / filteredCounts.sahibinden;
                p.sahibindenCost += costPerLead;
                p.sahibindenLeads++;
                p.totalLeads++;
            } else {
                // No cost data, just count the lead
                if (platform === 'Meta') { p.metaLeads++; p.totalLeads++; }
                else if (platform === 'Google') { p.googleLeads++; p.totalLeads++; }
                else if (platform === 'Sahibinden') { p.sahibindenLeads++; p.totalLeads++; }
            }
        } else {
            // No expense data for this project, just count the lead
            if (platform === 'Meta') { p.metaLeads++; p.totalLeads++; }
            else if (platform === 'Google') { p.googleLeads++; p.totalLeads++; }
            else if (platform === 'Sahibinden') { p.sahibindenLeads++; p.totalLeads++; }
        }
    });

    console.log('Project Stats Built (Unique):', stats);
    return stats;
}

function renderPlatformAnalysisTable(stats) {
    const tbody = document.getElementById('projectSpendingTableBody');
    const tfoot = document.getElementById('projectSpendingTableFooter');

    tbody.innerHTML = '';
    tfoot.innerHTML = '';

    const projects = Object.values(stats).filter(p => {
        const name = (p.name || '').toLowerCase();
        return p.name !== 'Test Project' &&
            p.name !== 'Genel (Tümü)' &&
            p.name !== 'Diğer' &&
            name !== 'diğer' &&
            name !== 'diger' &&
            name !== 'belirtilmemiş';
    });

    // Calculate Totals
    let tGoogleCost = 0, tGoogleLeads = 0;
    let tMetaCost = 0, tMetaLeads = 0;
    let tSahibindenCost = 0, tSahibindenLeads = 0;
    let tTotalLeads = 0;

    // Sort by Total Leads desc
    // Calculate effective totals for each project for sorting and display
    const processedProjects = projects.map(p => {
        const pName = p.name;
        const gCost = parseVal(getEffectiveValue('CPL', pName, 'google_cost', p.googleCost));
        const gLeads = parseVal(getEffectiveValue('CPL', pName, 'google_leads', p.googleLeads));
        const mCost = parseVal(getEffectiveValue('CPL', pName, 'meta_cost', p.metaCost));
        const mLeads = parseVal(getEffectiveValue('CPL', pName, 'meta_leads', p.metaLeads));
        const sCost = parseVal(getEffectiveValue('CPL', pName, 'sahibinden_cost', p.sahibindenCost));
        const sLeads = parseVal(getEffectiveValue('CPL', pName, 'sahibinden_leads', p.sahibindenLeads));
        const totalLeads = gLeads + mLeads + sLeads;

        return {
            ...p,
            googleCost: gCost,
            googleLeads: gLeads,
            metaCost: mCost,
            metaLeads: mLeads,
            sahibindenCost: sCost,
            sahibindenLeads: sLeads,
            totalLeads: totalLeads
        };
    });

    processedProjects.sort((a, b) => b.totalLeads - a.totalLeads);

    processedProjects.forEach(p => {
        tGoogleCost += p.googleCost;
        tMetaCost += p.metaCost;
        tSahibindenCost += p.sahibindenCost;
        tGoogleLeads += p.googleLeads;
        tMetaLeads += p.metaLeads;
        tSahibindenLeads += p.sahibindenLeads;
        tTotalLeads += p.totalLeads;

        const googleCPL = p.googleLeads > 0 ? (p.googleCost / p.googleLeads) : 0;
        const metaCPL = p.metaLeads > 0 ? (p.metaCost / p.metaLeads) : 0;
        const sahibindenCPL = p.sahibindenLeads > 0 ? (p.sahibindenCost / p.sahibindenLeads) : 0;

        const tr = document.createElement('tr');
        tr.innerHTML = `
            <td><strong>${p.name}</strong></td>
            <td class="text-end small">${formatTL(p.googleCost)}</td>
            <td class="text-center bg-light font-monospace small">${p.googleLeads}</td>
            <td class="text-end fw-bold small">${formatTL(googleCPL)}</td>
            
            <td class="text-end small">${formatTL(p.metaCost)}</td>
            <td class="text-center bg-light font-monospace small">${p.metaLeads}</td>
            <td class="text-end fw-bold small">${formatTL(metaCPL)}</td>

            <td class="text-end small">${formatTL(p.sahibindenCost)}</td>
            <td class="text-center bg-light font-monospace small">${p.sahibindenLeads}</td>
            <td class="text-end fw-bold small">${formatTL(sahibindenCPL)}</td>
            
            <td class="text-center bg-warning bg-opacity-10"><strong>${p.totalLeads}</strong></td>
        `;
        tbody.appendChild(tr);
    });

    // Footer
    const tr = document.createElement('tr');
    tr.className = 'table-info fw-bold';

    // Total CPL = Total Cost / Total Leads of that channel
    const totalGoogleCPL = tGoogleLeads > 0 ? (tGoogleCost / tGoogleLeads) : 0;
    const totalMetaCPL = tMetaLeads > 0 ? (tMetaCost / tMetaLeads) : 0;
    const totalSahibindenCPL = tSahibindenLeads > 0 ? (tSahibindenCost / tSahibindenLeads) : 0;

    tr.innerHTML = `
        <td>TOPLAM</td>
        <td class="text-end small">${formatTL(tGoogleCost)}</td>
        <td class="text-center small">${tGoogleLeads}</td>
        <td class="text-end small">${formatTL(totalGoogleCPL)}</td>
        
        <td class="text-end small">${formatTL(tMetaCost)}</td>
        <td class="text-center small">${tMetaLeads}</td>
        <td class="text-end small">${formatTL(totalMetaCPL)}</td>

        <td class="text-end small">${formatTL(tSahibindenCost)}</td>
        <td class="text-center small">${tSahibindenLeads}</td>
        <td class="text-end small">${formatTL(totalSahibindenCPL)}</td>
        
        <td class="text-center fw-bold">${tTotalLeads}</td>
    `;
    tfoot.appendChild(tr);
}

function formatTL(v) {
    if (v === undefined || v === null || v === '-') return '-';
    let n = parseVal(v);
    return Math.round(n).toLocaleString('tr-TR') + ' TL';
}

function formatDateTime(s) {
    if (!s) return '';
    try {
        const d = new Date(s);
        return d.toLocaleDateString('tr-TR');
    } catch { return s; }
}

// ==========================================
// 6. OFFERS REPORT LOGIC
// ==========================================
async function loadOffersReport() {
    const monthVal = document.getElementById('monthPicker').value;
    try {
        const response = await fetch(`/api/v1/offers?month=${monthVal}`);
        const json = await response.json();

        if (json.success) {
            renderOffersTable(json.data);
            currentOffersData = json.data; // Store for export
        }
    } catch (e) {
        console.error('Offers fetch failed:', e);
    }
}
let currentOffersData = [];

function renderOffersTable(offers) {
    const container = document.getElementById('offersContainer');
    if (!container) return;
    container.innerHTML = '<h4>Teklif Analizi (Yapılan Teklifler)</h4>';

    if (!offers || offers.length === 0) {
        container.innerHTML += '<div class="alert alert-info">Bu ay için teklif bulunamadı.</div>';
        return;
    }

    // 1. Group offers by Project
    const projects = {};
    offers.forEach(o => {
        const pName = normalizeProjectName(o.proje || o.Proje || 'Diğer');
        if (!projects[pName]) projects[pName] = [];
        projects[pName].push(o);
    });

    const projectNames = Object.keys(projects).sort();
    projectNames.forEach(pName => {
        const pOffers = projects[pName];
        let totalAmount = 0;
        pOffers.forEach(o => totalAmount += (o.tutar || 0));

        const card = document.createElement('div');
        card.className = 'card mb-4';
        const displayName = pOffers[0].proje || pOffers[0].Proje || pName;
        card.innerHTML = `
            <div class="card-header bg-light"><strong>Proje: ${displayName}</strong></div>
            <div class="card-body">
                <div class="table-responsive">
                    <table class="table table-sm table-striped table-bordered small">
                        <thead>
                            <tr>
                                <th>Tarih</th>
                                <th>Müşteri</th>
                                <th>Personel</th>
                                <th>Tutar</th>
                                <th>Durum</th>
                            </tr>
                        </thead>
                        <tbody></tbody>
                    </table>
                </div>
                <div class="text-start fw-bold">Toplam Teklif Tutarı (Bu Proje): ${formatTL(totalAmount)}</div>
            </div>
        `;
        const tbody = card.querySelector('tbody');
        pOffers.sort((a, b) => new Date(b.tarih) - new Date(a.tarih));
        pOffers.forEach(o => {
            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td>${formatDateSimple(o.tarih)}</td>
                <td>${o.musteri_adi || '-'}</td>
                <td>${o.atanan_personel || '-'}</td>
                <td>${formatTL(o.tutar)} ${o.para_birimi || ''}</td>
                <td>${o.durum || '-'}</td>
            `;
            tbody.appendChild(tr);
        });
        container.appendChild(card);
    });
}

function formatDateSimple(s) {
    if (!s) return '';
    try {
        return new Date(s).toLocaleDateString('tr-TR');
    } catch { return s; }
}


// ==========================================
// 5. EXPORT FUNCTIONS
// ==========================================

// Helper
const turkishToAscii = (text) => {
    if (!text) return text;
    const map = {
        'ç': 'c', 'Ç': 'C', 'ğ': 'g', 'Ğ': 'G', 'ı': 'i', 'İ': 'I',
        'ö': 'o', 'Ö': 'O', 'ş': 's', 'Ş': 'S', 'ü': 'u', 'Ü': 'U'
    };
    return String(text).replace(/[çÇğĞıİöÖşŞüÜ]/g, match => map[match] || match);
};

// Export to Excel with High Quality (Embedded Images)
async function exportMonthlyReportsToExcel() {
    const btn = document.getElementById('exportReportsToExcelBtn');
    const originalContent = btn.innerHTML;
    btn.innerHTML = '<i class="fas fa-spinner fa-spin me-1"></i>Hazırlanıyor...';
    btn.disabled = true;

    try {
        const workbook = new ExcelJS.Workbook();
        workbook.creator = 'LeadTrackerPro';
        workbook.created = new Date();

        const month = document.getElementById('monthPicker').value;

        // 1. Sales Personnel Report
        if (currentSalesData && currentSalesData.personnel) {
            const sheet = workbook.addWorksheet('Satis Personeli');

            // Title
            sheet.mergeCells('A1:E1');
            sheet.getCell('A1').value = `Satış Personeli Raporu - ${month}`;
            sheet.getCell('A1').font = { size: 14, bold: true };

            sheet.addRow([]);

            // Headers - Add 'Ziyaret' column
            const statuses = currentSalesData.statuses || [];
            const headers = ['Personel', 'Toplam Lead', ...statuses, 'Satış Ofisi Ziyareti'];
            const headerRow = sheet.addRow(headers);
            headerRow.font = { bold: true };

            // Data
            currentSalesData.personnel.forEach(p => {
                const row = [p.personel_adi, p.total_leads];
                statuses.forEach(s => {
                    row.push((p.status && p.status[s]) ? p.status[s] : 0);
                });
                // Add visit count
                row.push(p.visits || 0);
                sheet.addRow(row);
            });

            // Adjust widths
            sheet.columns.forEach(col => { col.width = 15; });
            sheet.getColumn(1).width = 25;

            // Chart
            const chartCanvas = document.getElementById('salesPersonnelChart');
            if (chartCanvas) {
                const img = workbook.addImage({
                    base64: chartCanvas.toDataURL('image/jpeg', 0.4),
                    extension: 'jpeg',
                });
                sheet.addImage(img, {
                    tl: { col: 0, row: sheet.lastRow.number + 2 },
                    ext: { width: 400, height: 240 }
                });
            }
        }

        // 1b. Project-Based Performance Report with Visits
        const projects = ['Model Sanayi Merkezi', 'Model Kuyum Merkezi'];
        for (const projectName of projects) {
            const sheetName = projectName.includes('Sanayi') ? 'Sanayi Performans' : 'Kuyum Performans';
            const sheet = workbook.addWorksheet(sheetName);

            // Title
            sheet.mergeCells('A1:H1');
            sheet.getCell('A1').value = `${projectName} - Lead Dönüş Raporu`;
            sheet.getCell('A1').font = { size: 14, bold: true };
            sheet.addRow([]);

            // Get the performance table from DOM
            const sectionId = `project-${projectName.replace(/\s+/g, '-').toLowerCase()}`;
            const perfTable = document.querySelector(`#perf-${sectionId} table`);

            if (perfTable) {
                // Extract headers
                const headerCells = perfTable.querySelectorAll('thead tr th');
                const headers = Array.from(headerCells).map(th => turkishToAscii(th.textContent.trim()));
                const headerRow = sheet.addRow(headers);
                headerRow.font = { bold: true };

                // Extract data rows
                const dataRows = perfTable.querySelectorAll('tbody tr');
                dataRows.forEach(tr => {
                    const cells = tr.querySelectorAll('td');
                    const rowData = Array.from(cells).map(td => {
                        const text = td.textContent.trim();
                        // Try to parse as number if possible
                        const num = parseInt(text);
                        return isNaN(num) ? text : num;
                    });
                    sheet.addRow(rowData);
                });

                // Extract footer
                const footerRow = perfTable.querySelector('tfoot tr');
                if (footerRow) {
                    const cells = footerRow.querySelectorAll('td');
                    const footerData = Array.from(cells).map(td => {
                        const text = td.textContent.trim();
                        const num = parseInt(text);
                        return isNaN(num) ? text : num;
                    });
                    const excelFooterRow = sheet.addRow(footerData);
                    excelFooterRow.font = { bold: true };
                }

                // Adjust column widths
                sheet.columns.forEach((col, idx) => {
                    if (idx === 0) col.width = 25; // Personnel name
                    else col.width = 15;
                });
            }
        }

        // 2. Platform Cost Analysis
        if (currentProjectStats) {
            const sheet = workbook.addWorksheet('Platform Maliyet Analizi');
            // ... (existing code) ...
            sheet.mergeCells('A1:H1');
            sheet.getCell('A1').value = `Platform Harcama Analizi (CPL) - ${month}`;
            sheet.getCell('A1').font = { size: 14, bold: true };
            sheet.addRow([]);
            const headerRow = sheet.addRow(['Proje', 'Google Harcama', 'Google Lead', 'Google CPL', 'Meta Harcama', 'Meta Lead', 'Meta CPL', 'Sahibinden Harcama', 'Sahibinden Lead', 'Sahibinden CPL', 'Diğer Lead', 'Toplam Lead']);
            headerRow.font = { bold: true };
            Object.values(currentProjectStats).forEach(p => {
                const googleCPL = p.googleLeads > 0 ? (p.googleCost / p.googleLeads) : 0;
                const metaCPL = p.metaLeads > 0 ? (p.metaCost / p.metaLeads) : 0;
                const sahibindenCPL = p.sahibindenLeads > 0 ? (p.sahibindenCost / p.sahibindenLeads) : 0;
                sheet.addRow([p.name, p.googleCost, p.googleLeads, googleCPL, p.metaCost, p.metaLeads, metaCPL, p.sahibindenCost, p.sahibindenLeads, sahibindenCPL, p.otherLeads, p.totalLeads]);
            });
            sheet.columns.forEach(col => { col.width = 15; });
            sheet.getColumn(1).width = 30;
        }

        // 2b. Offers Report (Removed per user request)
        /*
        if (currentOffersData && currentOffersData.length > 0) {
            const sheet = workbook.addWorksheet('Teklifler');
            sheet.mergeCells('A1:F1');
            sheet.getCell('A1').value = `Teklif Analizi - ${month}`;
            sheet.getCell('A1').font = { size: 14, bold: true };
            sheet.addRow([]);

            const headers = ['Tarih', 'Müşteri', 'Proje', 'Personel', 'Tutar', 'Durum'];
            const headerRow = sheet.addRow(headers);
            headerRow.font = { bold: true };

            currentOffersData.forEach(o => {
                sheet.addRow([
                    formatDateSimple(o.tarih),
                    o.musteri_adi,
                    o.proje,
                    o.atanan_personel,
                    o.tutar,
                    o.durum
                ]);
            });

            sheet.columns.forEach(col => { col.width = 20; });
        }
        */

        // 3. Purchase Purposes (Charts)
        const purposeSheet = workbook.addWorksheet('Kullanim Amaci Analizi');
        purposeSheet.mergeCells('A1:D1');
        purposeSheet.getCell('A1').value = `Kullanım Amacı Analizi - ${month}`;
        purposeSheet.getCell('A1').font = { size: 14, bold: true };

        // Ensure purpose data is loaded
        if (!currentPurposeData || !currentPurposeData.all) {
            console.warn('Purpose data not available, refreshing...');
            await loadPurchasePurposeReport(currentDateFrom, currentDateTo);
        }

        // Find all charts in purpose section
        const chartCards = document.querySelectorAll('.purchase-purpose-card');
        let currentRow = 2;

        // We will process charts one by one. since we can't easily wait for canvas rendering here (already rendered), 
        // we just grab them

        for (let i = 0; i < chartCards.length; i++) {
            const card = chartCards[i];
            const projectName = card.getAttribute('data-project');

            purposeSheet.getCell(`A${currentRow}`).value = projectName;
            purposeSheet.getCell(`A${currentRow}`).font = { bold: true, size: 12 };
            currentRow += 2;

            const canvases = card.querySelectorAll('canvas');

            // Charts
            let colIndex = 0;
            const cardImgRow = currentRow;
            for (let j = 0; j < canvases.length; j++) {
                const canvas = canvases[j];
                const imgId = workbook.addImage({
                    base64: canvas.toDataURL('image/jpeg', 0.4),
                    extension: 'jpeg',
                });

                purposeSheet.addImage(imgId, {
                    tl: { col: colIndex * 5, row: currentRow },
                    ext: { width: 240, height: 160 }
                });
                colIndex++;
            }

            currentRow += 12; // Space for charts

            // Add Data Tables below charts
            // We need to match the project name from card to our global data
            if (currentPurposeData && currentPurposeData.all) {
                const pAll = currentPurposeData.all.project_breakdown.find(p => p.project_name === projectName);
                const pSale = currentPurposeData.sale && currentPurposeData.sale.project_breakdown ? currentPurposeData.sale.project_breakdown.find(p => p.project_name === projectName) : null;
                const pRent = currentPurposeData.rent && currentPurposeData.rent.project_breakdown ? currentPurposeData.rent.project_breakdown.find(p => p.project_name === projectName) : null;

                // Headers Row for 3 tables
                const tableHeaderRow = purposeSheet.addRow([
                    'Satılık Amaç', 'Adet', '%', '', '',
                    'Kiralık Amaç', 'Adet', '%', '', '',
                    'Genel Amaç', 'Adet', '%'
                ]);
                tableHeaderRow.font = { bold: true };
                tableHeaderRow.eachCell(c => c.border = { bottom: { style: 'thin' } });

                // Determine max rows needed
                const lenSale = pSale ? pSale.purposes.length : 0;
                const lenRent = pRent ? pRent.purposes.length : 0;
                const lenAll = pAll ? pAll.purposes.length : 0;
                const maxRows = Math.max(lenSale, lenRent, lenAll);

                for (let r = 0; r < maxRows; r++) {
                    const rowData = [];

                    // Sale Data
                    if (pSale && pSale.purposes[r]) {
                        rowData.push(pSale.purposes[r].purpose);
                        rowData.push(pSale.purposes[r].count);
                        rowData.push((pSale.purposes[r].percentage).toFixed(1) + '%');
                    } else {
                        rowData.push('', '', '');
                    }
                    rowData.push('', ''); // Spacers

                    // Rent Data
                    if (pRent && pRent.purposes[r]) {
                        rowData.push(pRent.purposes[r].purpose);
                        rowData.push(pRent.purposes[r].count);
                        rowData.push((pRent.purposes[r].percentage).toFixed(1) + '%');
                    } else {
                        rowData.push('', '', '');
                    }
                    rowData.push('', ''); // Spacers

                    // All Data
                    if (pAll && pAll.purposes[r]) {
                        rowData.push(pAll.purposes[r].purpose);
                        rowData.push(pAll.purposes[r].count);
                        rowData.push((pAll.purposes[r].percentage).toFixed(1) + '%');
                    } else {
                        rowData.push('', '', '');
                    }

                    purposeSheet.addRow(rowData);
                }
                currentRow += maxRows + 2;
            }

            currentRow += 4; // Margin between projects
        }


        // Save
        const buffer = await workbook.xlsx.writeBuffer();
        const blob = new Blob([buffer], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' });
        saveAs(blob, `Aylik_Rapor_${month}.xlsx`);

    } catch (error) {
        console.error('Excel Export Error:', error);
        alert('Excel oluşturulurken bir hata oluştu: ' + error.message);
    } finally {
        btn.innerHTML = originalContent;
        btn.disabled = false;
    }
}

// Export to PDF with High Quality
async function exportMonthlyReportsToPDF() {
    const btn = document.getElementById('exportReportsToPdfBtn');
    const originalContent = btn.innerHTML;
    btn.innerHTML = '<i class="fas fa-spinner fa-spin me-1"></i>Hazırlanıyor...';
    btn.disabled = true;

    try {
        const { jsPDF } = window.jspdf;
        const doc = new jsPDF('p', 'mm', 'a4');
        const pageWidth = doc.internal.pageSize.getWidth();
        const pageHeight = doc.internal.pageSize.getHeight();
        let yPos = 15;

        // Get current date range
        const dateFromPicker = document.getElementById('dateFromPicker');
        const dateToPicker = document.getElementById('dateToPicker');
        const dateFrom = dateFromPicker.value || '';
        const dateTo = dateToPicker.value || '';
        const dateRange = `${dateFrom}_${dateTo}`;

        // Title Header
        doc.setFontSize(22);
        doc.setTextColor(33, 37, 41);
        doc.text('LeadTrackerPro', 15, yPos);
        doc.setFontSize(14);
        doc.setTextColor(108, 117, 125);
        doc.text(`Aylik Performans Raporu - ${dateFrom} / ${dateTo}`, 15, yPos + 7);
        yPos += 20;

        // Capture Helper
        const capture = async (element, customY = null) => {
            if (!element) {
                console.warn('PDF capture: Element not found, skipping');
                return;
            }

            try {
                const canvas = await html2canvas(element, {
                    scale: 1.5,
                    useCORS: true,
                    backgroundColor: '#ffffff',
                    logging: false
                });

                if (!canvas || canvas.width === 0 || canvas.height === 0) {
                    console.warn('PDF capture: Invalid canvas dimensions, skipping');
                    return;
                }

                const imgData = canvas.toDataURL('image/jpeg', 0.3);
                const imgW = 160;
                const imgH = (canvas.height * imgW) / canvas.width;

                // Check for invalid dimensions
                if (!isFinite(imgH) || imgH <= 0 || imgH > 1000) {
                    console.warn('PDF capture: Invalid image height, skipping');
                    return;
                }

                let currentY = customY !== null ? customY : yPos;

                // Page break check
                if (currentY + imgH > pageHeight - 15) {
                    doc.addPage();
                    currentY = 15;
                }

                doc.addImage(imgData, 'JPEG', 15, currentY, imgW, imgH);
                yPos = currentY + imgH + 10;
            } catch (err) {
                console.warn('PDF capture error:', err.message);
            }
        };

        // 1. Unified Project Reports
        const projects = ['Model Sanayi Merkezi', 'Model Kuyum Merkezi'];
        for (let pName of projects) {
            const sectionId = `project-${pName.replace(/\s+/g, '-').toLowerCase()}`;

            // Add Project Header
            if (yPos > pageHeight - 40) { doc.addPage(); yPos = 15; }
            doc.setDrawColor(200, 200, 200);
            doc.line(15, yPos, 195, yPos);
            yPos += 10;
            doc.setFontSize(16);
            doc.setTextColor(0, 0, 0);
            doc.text(turkishToAscii(pName.toUpperCase()), 15, yPos);
            yPos += 10;

            // Capture sub-blocks
            await capture(document.getElementById(`cpl-${sectionId}`));
            await capture(document.getElementById(`perf-${sectionId}`));
            await capture(document.getElementById(`manual-sales-${sectionId}`));
            await capture(document.getElementById(`positive-${sectionId}`));
            await capture(document.getElementById(`purpose-${sectionId}`));
        }

        doc.save(`Aylik_Rapor_${dateRange}.pdf`);

    } catch (error) {
        console.error('PDF Export Error:', error);
        alert('PDF oluşturulurken bir hata oluştu.');
    } finally {
        btn.innerHTML = originalContent;
        btn.disabled = false;
    }
}

// ==========================================
// MANUAL SALES REPORT LOGIC (Editable)
// ==========================================

async function loadManualSales() {
    try {
        const json = await safeFetchJSON('/api/v1/manual-sales');
        if (json.success) currentManualSales = json.data || [];
    } catch (e) { console.error("Manual Sales Load Failed", e); }
}

function renderSingleProjectManualSales(project, container) {
    if (!container) return;

    // Create Modal if not exists
    if (!document.getElementById('manualSaleModal')) {
        const modalHtml = `
            <div class="modal fade" id="manualSaleModal" tabindex="-1">
                <div class="modal-dialog">
                    <div class="modal-content">
                        <div class="modal-header">
                            <h5 class="modal-title">Satış/Opsiyon Ekle / Düzenle</h5>
                            <button type="button" class="btn-close" data-bs-dismiss="modal"></button>
                        </div>
                        <div class="modal-body">
                            <input type="hidden" id="modal-id">
                            <input type="hidden" id="modal-project">
                            <div class="mb-2"><label class="form-label fw-bold">Müşteri Adı - Soyadı</label><input class="form-control" id="modal-customer"></div>
                            <div class="mb-2"><label class="form-label fw-bold">Şirket Adı</label><input class="form-control" id="modal-company"></div>
                            <div class="mb-2"><label class="form-label fw-bold">Bağımsız Bölüm Bilgisi</label><input class="form-control" id="modal-unit"></div>
                            <div class="mb-2"><label class="form-label fw-bold">Satış Fiyatı</label><input class="form-control" id="modal-price" placeholder="15.500.000 TL" oninput="formatNumericInput(this)"></div>
                            <div class="mb-2"><label class="form-label fw-bold">Ödeme Şekli</label><input class="form-control" id="modal-payment" placeholder="Vadeli / Peşin"></div>
                            <div class="mb-2"><label class="form-label fw-bold">Notlar</label><textarea class="form-control" id="modal-notes" rows="3"></textarea></div>
                        </div>
                        <div class="modal-footer">
                            <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">İptal</button>
                            <button type="button" class="btn btn-primary" onclick="saveManualSale()">Kaydet</button>
                        </div>
                    </div>
                </div>
            </div>`;
        document.body.insertAdjacentHTML('beforeend', modalHtml);
    }

    const pLower = project.toLowerCase();
    const isSanayi = pLower.includes('sanayi');
    const isKuyum = pLower.includes('kuyum');

    const projectSales = currentManualSales.filter(s => {
        const sLower = (s.project_name || '').toLowerCase();
        if (!sLower) return false;
        if (isSanayi && sLower.includes('sanayi')) return true;
        if (isKuyum && sLower.includes('kuyum')) return true;
        return sLower === pLower;
    });

    container.innerHTML = `
        <div class="card border-0 shadow-none">
             <div class="d-flex justify-content-between align-items-center mb-3">
                 <h5 class="report-block-title mb-0">
                    <i class="fas fa-file-contract me-2 text-muted"></i>3. Satış Listesi
                 </h5>
                 <button class="btn btn-sm btn-outline-primary" onclick="showAddManualSaleModal('${project}')">
                    <i class="fas fa-plus me-1"></i> Ekle
                 </button>
            </div>
            <div class="table-responsive">
                <table class="table table-bordered table-hover align-middle">
                    <thead class="table-light">
                        <tr>
                            <th>Proje</th>
                            <th>Müşteri Adı</th>
                            <th>Şirket Adı</th>
                            <th>Bağımsız Bölüm Bilgisi</th>
                            <th>Satış Fiyatı</th>
                            <th>Ödeme Şekli</th>
                            <th>Notlar</th>
                            <th style="width:50px"></th>
                        </tr>
                    </thead>
                    <tbody id="manual-sales-body-${project.replace(/\s/g, '')}">
                        ${projectSales.length > 0 ? projectSales.map(item => `
                            <tr>
                                <td>${project}</td>
                                <td class="fw-bold text-dark">${item.customer_name || '-'}</td>
                                <td>${item.company_name || '-'}</td>
                                <td>${item.unit_info || '-'}</td>
                                <td>${item.sales_price || '-'}</td>
                                <td><span class="badge bg-light text-dark border">${item.payment_method || '-'}</span></td>
                                <td class="small text-muted">${item.notes || ''}</td>
                                <td class="text-end">
                                    <button class="btn btn-sm text-primary p-0 me-2" onclick="editManualSale('${item.id}')"><i class="fas fa-edit"></i></button>
                                    <button class="btn btn-sm text-danger p-0" onclick="deleteManualSale('${item.id}')"><i class="fas fa-trash"></i></button>
                                </td>
                            </tr>
                        `).join('') : '<tr><td colspan="8" class="text-center py-3 text-muted">Kayıt bulunamadı.</td></tr>'}
                    </tbody>
                </table>
            </div>
        </div>
    `;
}

window.showAddManualSaleModal = function (project) {
    document.getElementById('modal-project').value = project;
    // Clear inputs
    ['id', 'customer', 'company', 'unit', 'price', 'payment', 'notes'].forEach(id => {
        const el = document.getElementById('modal-' + id);
        if (el) el.value = '';
    });
    const modal = new bootstrap.Modal(document.getElementById('manualSaleModal'));
    modal.show();
}

window.editManualSale = function (id) {
    const item = currentManualSales.find(s => s.id === id);
    if (!item) return;

    document.getElementById('modal-id').value = item.id;
    document.getElementById('modal-project').value = item.project_name || '';
    document.getElementById('modal-customer').value = item.customer_name || '';
    document.getElementById('modal-company').value = item.company_name || '';
    document.getElementById('modal-unit').value = item.unit_info || '';
    document.getElementById('modal-price').value = item.sales_price || '';
    document.getElementById('modal-payment').value = item.payment_method || '';
    document.getElementById('modal-notes').value = item.notes || '';

    const modal = new bootstrap.Modal(document.getElementById('manualSaleModal'));
    modal.show();
}

window.saveManualSale = async function () {
    const data = {
        id: document.getElementById('modal-id').value,
        project_name: document.getElementById('modal-project').value,
        customer_name: document.getElementById('modal-customer').value,
        company_name: document.getElementById('modal-company').value,
        unit_info: document.getElementById('modal-unit').value,
        sales_price: document.getElementById('modal-price').value,
        payment_method: document.getElementById('modal-payment').value,
        notes: document.getElementById('modal-notes').value
    };

    if (!data.customer_name && !data.company_name) {
        alert("Müşteri veya Şirket adı giriniz."); return;
    }

    try {
        await fetch('/api/v1/manual-sales', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });
        // Reload
        const modalEl = document.getElementById('manualSaleModal');
        const modal = bootstrap.Modal.getInstance(modalEl);
        if (modal) modal.hide();
        loadMonthlyReports();
    } catch (e) {
        alert("Hata: " + e);
    }
}

window.deleteManualSale = async function (id) {
    if (!confirm("Silmek istediğinize emin misiniz?")) return;
    try {
        await fetch('/api/v1/manual-sales/' + id, { method: 'DELETE' });
        loadMonthlyReports();
    } catch (e) { alert("Hata: " + e); }
}
