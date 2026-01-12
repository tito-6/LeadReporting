// API Communication Module
class APIClient {
    constructor(baseURL = '/api/v1') {
        this.baseURL = baseURL;
        this.defaultHeaders = {
            'Content-Type': 'application/json',
        };
    }

    async request(endpoint, options = {}) {
        const url = `${this.baseURL}${endpoint}`;
        const config = {
            headers: { ...this.defaultHeaders, ...options.headers },
            ...options
        };

        try {
            showLoading();
            const response = await fetch(url, config);
            const data = await response.json();
            
            if (!data.success) {
                throw new Error(data.error || 'API request failed');
            }
            
            return data;
        } catch (error) {
            console.error('API Request Error:', error);
            showToast('Hata: ' + error.message, 'error');
            throw error;
        } finally {
            hideLoading();
        }
    }

    async get(endpoint, params = {}) {
        const queryString = new URLSearchParams(params).toString();
        const url = queryString ? `${endpoint}?${queryString}` : endpoint;
        return this.request(url, { method: 'GET' });
    }

    async post(endpoint, data) {
        return this.request(endpoint, {
            method: 'POST',
            body: JSON.stringify(data)
        });
    }

    async put(endpoint, data) {
        return this.request(endpoint, {
            method: 'PUT',
            body: JSON.stringify(data)
        });
    }

    async delete(endpoint) {
        return this.request(endpoint, { method: 'DELETE' });
    }

    async uploadFile(endpoint, file, onProgress = null) {
        const formData = new FormData();
        formData.append('file', file);

        try {
            showLoading();
            
            const response = await fetch(`${this.baseURL}${endpoint}`, {
                method: 'POST',
                body: formData
            });
            
            const data = await response.json();
            
            if (!data.success) {
                throw new Error(data.error || 'File upload failed');
            }
            
            return data;
        } catch (error) {
            console.error('File Upload Error:', error);
            showToast('Dosya yükleme hatası: ' + error.message, 'error');
            throw error;
        } finally {
            hideLoading();
        }
    }
}

// Global API client instance
const api = new APIClient();

// Loading and UI utilities
function showLoading() {
    document.getElementById('loadingOverlay').style.display = 'block';
}

function hideLoading() {
    document.getElementById('loadingOverlay').style.display = 'none';
}

function showToast(message, type = 'info', duration = 5000) {
    const toastContainer = document.getElementById('toastContainer');
    const toastId = 'toast-' + Date.now();
    
    const bgClass = {
        'success': 'bg-success',
        'error': 'bg-danger',
        'warning': 'bg-warning text-dark',
        'info': 'bg-info'
    }[type] || 'bg-info';
    
    const icon = {
        'success': 'bi-check-circle-fill',
        'error': 'bi-x-circle-fill',
        'warning': 'bi-exclamation-triangle-fill',
        'info': 'bi-info-circle-fill'
    }[type] || 'bi-info-circle-fill';
    
    const toastHTML = `
        <div class="toast ${bgClass}" id="${toastId}" role="alert">
            <div class="toast-header">
                <i class="bi ${icon} me-2"></i>
                <strong class="me-auto">LeadTrackerPro</strong>
                <button type="button" class="btn-close" data-bs-dismiss="toast"></button>
            </div>
            <div class="toast-body">
                ${message}
            </div>
        </div>
    `;
    
    toastContainer.insertAdjacentHTML('beforeend', toastHTML);
    
    const toastElement = document.getElementById(toastId);
    const toast = new bootstrap.Toast(toastElement, { delay: duration });
    toast.show();
    
    // Remove element after it's hidden
    toastElement.addEventListener('hidden.bs.toast', () => {
        toastElement.remove();
    });
}

// Data loading functions
async function loadKPIStats(filters = {}) {
    try {
        const response = await api.get('/stats/kpi', filters);
        const stats = response.data;
        
        // Update KPI cards
        document.getElementById('totalLeads').textContent = formatNumber(stats.total_leads || 0);
        document.getElementById('conversionRate').textContent = formatPercentage(stats.conversion_rate || 0);
        document.getElementById('avgResponseTime').textContent = stats.avg_response_time || 'N/A';
        document.getElementById('totalRevenue').textContent = '₺' + formatCurrency(stats.total_revenue || 0);
        
        return stats;
    } catch (error) {
        console.error('Failed to load KPI stats:', error);
    }
}

async function loadAudienceAnalysis(filters = {}) {
    try {
        const response = await api.get('/analysis/audience', filters);
        const analysis = response.data;
        
        const tbody = document.querySelector('#audienceTable tbody');
        tbody.innerHTML = '';
        
        analysis.forEach(item => {
            const row = createAudienceAnalysisRow(item);
            tbody.appendChild(row);
        });
        
        return analysis;
    } catch (error) {
        console.error('Failed to load audience analysis:', error);
    }
}

async function loadPersonnelAnalysis(filters = {}) {
    try {
        const response = await api.get('/analysis/personnel', filters);
        const analysis = response.data;
        
        const tbody = document.querySelector('#personnelTable tbody');
        tbody.innerHTML = '';
        
        analysis.forEach(item => {
            const row = createPersonnelAnalysisRow(item);
            tbody.appendChild(row);
        });
        
        return analysis;
    } catch (error) {
        console.error('Failed to load personnel analysis:', error);
    }
}

async function loadStatusAnalysis(filters = {}) {
    try {
        const response = await api.get('/analysis/status', filters);
        return response.data;
    } catch (error) {
        console.error('Failed to load status analysis:', error);
        return [];
    }
}

async function loadLeadData(page = 1, pageSize = 20, filters = {}) {
    try {
        const params = { page, page_size: pageSize, ...filters };
        const response = await api.get('/leads', params);
        
        const tbody = document.querySelector('#leadsTable tbody');
        tbody.innerHTML = '';
        
        if (response.data && response.data.length > 0) {
            response.data.forEach(lead => {
                const row = createLeadTableRow(lead);
                tbody.appendChild(row);
            });
        } else {
            tbody.innerHTML = '<tr><td colspan="7" class="text-center text-muted">Veri bulunamadı</td></tr>';
        }
        
        // Update pagination
        if (response.meta) {
            updatePagination(response.meta);
        }
        
        return response;
    } catch (error) {
        console.error('Failed to load lead data:', error);
    }
}

async function loadFilterOptions() {
    try {
        const response = await api.get('/filters/options');
        const options = response.data;
        
        // Populate filter dropdowns
        populateSelect('projectFilter', options.projects);
        populateSelect('personnelFilter', options.personnel);
        populateSelect('sourceFilter', options.sources);
        populateSelect('cityFilter', options.cities);
        
        return options;
    } catch (error) {
        console.error('Failed to load filter options:', error);
    }
}

// Helper functions for creating table rows
function createAudienceAnalysisRow(item) {
    const tr = document.createElement('tr');
    tr.className = 'fade-in-up';
    
    const outcomeBreakdown = Object.entries(item.outcome_breakdown || {})
        .map(([outcome, count]) => `<span class="outcome-badge">${outcome}: ${count}</span>`)
        .join(' ');
    
    tr.innerHTML = `
        <td class="fw-semibold">${item.info_form_gelis_yeri_2 || 'Belirtilmemiş'}</td>
        <td>
            <span class="badge bg-primary">${formatNumber(item.total_leads)}</span>
            <div class="progress-mini mt-1">
                <div class="progress-bar" style="width: ${item.percentage_of_total}%"></div>
            </div>
            <small class="text-muted">${formatPercentage(item.percentage_of_total)} of total</small>
        </td>
        <td>
            <span class="fw-bold text-${item.conversion_rate > 10 ? 'success' : item.conversion_rate > 5 ? 'warning' : 'danger'}">
                ${formatPercentage(item.conversion_rate)}
            </span>
        </td>
        <td>${formatDuration(item.avg_response_time) || 'N/A'}</td>
        <td class="text-success fw-semibold">₺${formatCurrency(item.total_revenue)}</td>
        <td>
            <div class="outcome-breakdown">
                ${outcomeBreakdown}
            </div>
        </td>
    `;
    
    return tr;
}

function createPersonnelAnalysisRow(item) {
    const tr = document.createElement('tr');
    tr.className = 'fade-in-up';
    
    tr.innerHTML = `
        <td class="fw-semibold">
            <i class="bi bi-person-circle me-2"></i>
            ${item.personel_adi || 'Atanmamış'}
        </td>
        <td><span class="badge bg-info">${formatNumber(item.total_leads)}</span></td>
        <td><span class="badge bg-success">${formatNumber(item.converted_leads)}</span></td>
        <td>
            <span class="fw-bold text-${item.conversion_rate > 15 ? 'success' : item.conversion_rate > 8 ? 'warning' : 'danger'}">
                ${formatPercentage(item.conversion_rate)}
            </span>
            <div class="progress-mini mt-1">
                <div class="progress-bar bg-success" style="width: ${Math.min(item.conversion_rate, 100)}%"></div>
            </div>
        </td>
        <td>${formatDuration(item.avg_response_time) || 'N/A'}</td>
        <td class="text-success fw-semibold">₺${formatCurrency(item.total_revenue)}</td>
        <td>
            <span class="badge ${item.pending_leads > 0 ? 'bg-warning text-dark' : 'bg-secondary'}">
                ${formatNumber(item.pending_leads)}
            </span>
        </td>
    `;
    
    return tr;
}

function createLeadTableRow(lead) {
    const tr = document.createElement('tr');
    
    const statusClass = getStatusClass(lead.donus_gorusme_sonucu);
    const statusBadge = `<span class="status-badge ${statusClass}">${lead.donus_gorusme_sonucu || 'Belirtilmemiş'}</span>`;
    
    tr.innerHTML = `
        <td>${lead.musteri_id}</td>
        <td class="editable-field" data-field="musteri_adi_soyadi" data-id="${lead.musteri_id}">
            ${lead.musteri_adi_soyadi || 'N/A'}
        </td>
        <td>${lead.proje || 'N/A'}</td>
        <td class="editable-field" data-field="atanan_personel" data-id="${lead.musteri_id}">
            ${lead.atanan_personel || 'Atanmamış'}
        </td>
        <td>${statusBadge}</td>
        <td>${formatDate(lead.talep_gelis_tarihi)}</td>
        <td>
            <div class="btn-group btn-group-sm">
                <button class="btn btn-outline-info" onclick="viewLead(${lead.musteri_id})" title="Görüntüle">
                    <i class="bi bi-eye"></i>
                </button>
                <button class="btn btn-outline-warning" onclick="editLead(${lead.musteri_id})" title="Düzenle">
                    <i class="bi bi-pencil"></i>
                </button>
                <button class="btn btn-outline-danger" onclick="deleteLead(${lead.musteri_id})" title="Sil">
                    <i class="bi bi-trash"></i>
                </button>
            </div>
        </td>
    `;
    
    return tr;
}

// Utility functions
function populateSelect(selectId, options) {
    const select = document.getElementById(selectId);
    if (!select) return;
    
    // Keep the first option (usually "All" option)
    const firstOption = select.querySelector('option');
    select.innerHTML = '';
    if (firstOption) {
        select.appendChild(firstOption);
    }
    
    if (options && options.length > 0) {
        options.forEach(option => {
            const optionElement = document.createElement('option');
            optionElement.value = option;
            optionElement.textContent = option;
            select.appendChild(optionElement);
        });
    }
}

function formatNumber(num) {
    return new Intl.NumberFormat('tr-TR').format(num || 0);
}

function formatCurrency(amount) {
    return new Intl.NumberFormat('tr-TR', { 
        minimumFractionDigits: 2,
        maximumFractionDigits: 2 
    }).format(amount || 0);
}

function formatPercentage(value) {
    return new Intl.NumberFormat('tr-TR', { 
        style: 'percent',
        minimumFractionDigits: 1,
        maximumFractionDigits: 1 
    }).format((value || 0) / 100);
}

function formatDate(dateString) {
    if (!dateString) return 'N/A';
    try {
        const date = new Date(dateString);
        return new Intl.DateTimeFormat('tr-TR', {
            year: 'numeric',
            month: '2-digit',
            day: '2-digit'
        }).format(date);
    } catch {
        return 'N/A';
    }
}

function formatDuration(duration) {
    if (!duration) return null;
    
    // If duration is in nanoseconds (Go's duration format)
    if (typeof duration === 'number') {
        const seconds = Math.floor(duration / 1000000000);
        const hours = Math.floor(seconds / 3600);
        const minutes = Math.floor((seconds % 3600) / 60);
        const secs = seconds % 60;
        
        if (hours > 0) {
            return `${hours.toString().padStart(2, '0')}:${minutes.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
        } else {
            return `${minutes.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
        }
    }
    
    return duration;
}

function getStatusClass(status) {
    if (!status) return 'status-neutral';
    
    const lowerStatus = status.toLowerCase();
    if (lowerStatus.includes('olumlu') || lowerStatus.includes('satış') || lowerStatus.includes('başarılı')) {
        return 'status-positive';
    } else if (lowerStatus.includes('olumsuz') || lowerStatus.includes('ret') || lowerStatus.includes('hayır')) {
        return 'status-negative';
    } else if (lowerStatus.includes('bekle') || lowerStatus.includes('takip') || lowerStatus.includes('randevu')) {
        return 'status-pending';
    }
    return 'status-neutral';
}

function updatePagination(meta) {
    const pagination = document.getElementById('pagination');
    if (!pagination || !meta) return;
    
    pagination.innerHTML = '';
    
    const { page, pages, total } = meta;
    
    // Previous button
    const prevLi = document.createElement('li');
    prevLi.className = `page-item ${page <= 1 ? 'disabled' : ''}`;
    prevLi.innerHTML = `
        <a class="page-link" href="#" onclick="loadLeadData(${page - 1}); return false;">
            <i class="bi bi-chevron-left"></i>
        </a>
    `;
    pagination.appendChild(prevLi);
    
    // Page numbers
    const startPage = Math.max(1, page - 2);
    const endPage = Math.min(pages, page + 2);
    
    if (startPage > 1) {
        const firstLi = document.createElement('li');
        firstLi.className = 'page-item';
        firstLi.innerHTML = `<a class="page-link" href="#" onclick="loadLeadData(1); return false;">1</a>`;
        pagination.appendChild(firstLi);
        
        if (startPage > 2) {
            const ellipsisLi = document.createElement('li');
            ellipsisLi.className = 'page-item disabled';
            ellipsisLi.innerHTML = '<span class="page-link">...</span>';
            pagination.appendChild(ellipsisLi);
        }
    }
    
    for (let i = startPage; i <= endPage; i++) {
        const pageLi = document.createElement('li');
        pageLi.className = `page-item ${i === page ? 'active' : ''}`;
        pageLi.innerHTML = `<a class="page-link" href="#" onclick="loadLeadData(${i}); return false;">${i}</a>`;
        pagination.appendChild(pageLi);
    }
    
    if (endPage < pages) {
        if (endPage < pages - 1) {
            const ellipsisLi = document.createElement('li');
            ellipsisLi.className = 'page-item disabled';
            ellipsisLi.innerHTML = '<span class="page-link">...</span>';
            pagination.appendChild(ellipsisLi);
        }
        
        const lastLi = document.createElement('li');
        lastLi.className = 'page-item';
        lastLi.innerHTML = `<a class="page-link" href="#" onclick="loadLeadData(${pages}); return false;">${pages}</a>`;
        pagination.appendChild(lastLi);
    }
    
    // Next button
    const nextLi = document.createElement('li');
    nextLi.className = `page-item ${page >= pages ? 'disabled' : ''}`;
    nextLi.innerHTML = `
        <a class="page-link" href="#" onclick="loadLeadData(${page + 1}); return false;">
            <i class="bi bi-chevron-right"></i>
        </a>
    `;
    pagination.appendChild(nextLi);
}

// CRUD operations
async function viewLead(id) {
    try {
        const response = await api.get(`/leads/${id}`);
        const lead = response.data;
        
        // Show lead details in a modal or detailed view
        showLeadModal(lead);
    } catch (error) {
        console.error('Failed to load lead details:', error);
    }
}

async function editLead(id) {
    try {
        const response = await api.get(`/leads/${id}`);
        const lead = response.data;
        
        // Show edit modal
        showEditLeadModal(lead);
    } catch (error) {
        console.error('Failed to load lead for editing:', error);
    }
}

async function deleteLead(id) {
    if (!confirm('Bu lead\'i silmek istediğinizden emin misiniz?')) {
        return;
    }
    
    try {
        await api.delete(`/leads/${id}`);
        showToast('Lead başarıyla silindi', 'success');
        
        // Refresh the table
        await loadLeadData();
    } catch (error) {
        console.error('Failed to delete lead:', error);
    }
}

// Export functions
async function exportData(format) {
    try {
        const filters = getFilterValues();
        
        if (format === 'excel') {
            window.open(`/api/v1/export/excel?${new URLSearchParams(filters).toString()}`);
        } else if (format === 'pdf') {
            window.open(`/api/v1/export/pdf?${new URLSearchParams(filters).toString()}`);
        }
        
        showToast(`${format.toUpperCase()} dışa aktarma başlatıldı`, 'info');
    } catch (error) {
        console.error('Export failed:', error);
        showToast('Dışa aktarma başarısız', 'error');
    }
}

// Global functions for HTML onclick handlers
window.loadLeadData = loadLeadData;
window.viewLead = viewLead;
window.editLead = editLead;
window.deleteLead = deleteLead;
window.exportData = exportData;