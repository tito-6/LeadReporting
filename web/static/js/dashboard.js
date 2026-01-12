// Dashboard Main Module
class Dashboard {
    constructor() {
        this.currentFilters = {};
        this.currentPage = 1;
        this.pageSize = 20;
        this.charts = {};
        
        this.init();
    }

    async init() {
        this.setupEventListeners();
        await this.loadInitialData();
        this.initializeCharts();
    }

    setupEventListeners() {
        // Filter form submission
        const filterForm = document.getElementById('filterForm');
        if (filterForm) {
            filterForm.addEventListener('submit', (e) => {
                e.preventDefault();
                this.applyFilters();
            });
        }

        // File upload form
        const uploadForm = document.getElementById('uploadForm');
        if (uploadForm) {
            uploadForm.addEventListener('submit', (e) => {
                e.preventDefault();
                this.handleFileUpload();
            });
        }

        // Tab change event
        const tabTriggers = document.querySelectorAll('[data-bs-toggle="tab"]');
        tabTriggers.forEach(trigger => {
            trigger.addEventListener('shown.bs.tab', (e) => {
                this.handleTabChange(e.target.getAttribute('href'));
            });
        });

        // Real-time filter updates
        const filterSelects = document.querySelectorAll('#filterForm select, #filterForm input');
        filterSelects.forEach(element => {
            element.addEventListener('change', () => {
                // Debounce the filter application
                clearTimeout(this.filterTimeout);
                this.filterTimeout = setTimeout(() => {
                    this.applyFilters();
                }, 500);
            });
        });

        // Inline editing
        this.setupInlineEditing();

        // Drag and drop file upload
        this.setupDragAndDrop();
    }

    async loadInitialData() {
        try {
            // Load filter options first
            await loadFilterOptions();
            
            // Load dashboard data
            await this.refreshDashboard();
            
            showToast('Dashboard başarıyla yüklendi', 'success');
        } catch (error) {
            console.error('Failed to load initial data:', error);
            showToast('Dashboard yükleme hatası', 'error');
        }
    }

    async refreshDashboard() {
        // Load KPI stats
        await loadKPIStats(this.currentFilters);
        
        // Load status analysis for charts
        const statusData = await loadStatusAnalysis(this.currentFilters);
        if (statusData && this.charts.statusChart) {
            this.updateStatusChart(statusData);
        }
        
        // Update other charts if they exist
        this.updateCharts();
    }

    async applyFilters() {
        this.currentFilters = this.getFilterValues();
        this.currentPage = 1; // Reset to first page
        
        // Update all components with new filters
        await this.refreshDashboard();
        
        // Update the active tab content
        const activeTab = document.querySelector('.tab-pane.active');
        if (activeTab) {
            await this.updateTabContent(activeTab.id);
        }
        
        showToast('Filtreler uygulandı', 'info');
    }

    getFilterValues() {
        const form = document.getElementById('filterForm');
        const formData = new FormData(form);
        const filters = {};
        
        for (const [key, value] of formData.entries()) {
            if (value.trim()) {
                filters[key] = value.trim();
            }
        }
        
        return filters;
    }

    async handleTabChange(tabId) {
        // Remove # from tab ID
        const cleanTabId = tabId.replace('#', '');
        await this.updateTabContent(cleanTabId);
    }

    async updateTabContent(tabId) {
        switch (tabId) {
            case 'dashboard':
                await this.refreshDashboard();
                break;
            case 'audience-analysis':
                await loadAudienceAnalysis(this.currentFilters);
                break;
            case 'personnel-analysis':
                await loadPersonnelAnalysis(this.currentFilters);
                break;
            case 'data-management':
                await loadLeadData(this.currentPage, this.pageSize, this.currentFilters);
                break;
        }
    }

    async handleFileUpload() {
        const fileInput = document.getElementById('fileInput');
        const file = fileInput.files[0];
        
        if (!file) {
            showToast('Lütfen bir dosya seçin', 'warning');
            return;
        }

        // Validate file type
        const allowedTypes = [
            'text/csv',
            'application/csv',
            'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
            'application/vnd.ms-excel'
        ];
        
        const fileExtension = file.name.toLowerCase().split('.').pop();
        const validExtensions = ['csv', 'xlsx', 'xls'];
        
        if (!allowedTypes.includes(file.type) && !validExtensions.includes(fileExtension)) {
            showToast('Geçersiz dosya türü. Sadece CSV ve Excel dosyaları desteklenir.', 'error');
            return;
        }

        try {
            this.showUploadProgress();
            
            const response = await api.uploadFile('/data/import', file);
            
            this.hideUploadProgress();
            
            if (response.success) {
                showToast(`${response.data.imported_count} lead başarıyla yüklendi`, 'success');
                
                // Reset form
                fileInput.value = '';
                
                // Refresh data
                await this.refreshDashboard();
                await loadFilterOptions(); // Reload filter options
                
                // Switch to data management tab
                const dataTab = document.querySelector('[href="#data-management"]');
                if (dataTab) {
                    new bootstrap.Tab(dataTab).show();
                }
            }
        } catch (error) {
            this.hideUploadProgress();
            console.error('File upload failed:', error);
        }
    }

    showUploadProgress() {
        const progressContainer = document.getElementById('uploadProgress');
        if (progressContainer) {
            progressContainer.style.display = 'block';
            const progressBar = progressContainer.querySelector('.progress-bar');
            if (progressBar) {
                progressBar.style.width = '100%';
            }
        }
    }

    hideUploadProgress() {
        const progressContainer = document.getElementById('uploadProgress');
        if (progressContainer) {
            progressContainer.style.display = 'none';
            const progressBar = progressContainer.querySelector('.progress-bar');
            if (progressBar) {
                progressBar.style.width = '0%';
            }
        }
    }

    setupInlineEditing() {
        document.addEventListener('click', async (e) => {
            if (e.target.classList.contains('editable-field')) {
                await this.handleInlineEdit(e.target);
            }
        });
    }

    async handleInlineEdit(element) {
        const field = element.dataset.field;
        const id = element.dataset.id;
        const currentValue = element.textContent.trim();
        
        // Create input element
        const input = document.createElement('input');
        input.type = 'text';
        input.value = currentValue;
        input.className = 'form-control form-control-sm';
        input.style.width = '100%';
        
        // Replace content with input
        element.innerHTML = '';
        element.appendChild(input);
        element.classList.add('editing');
        
        input.focus();
        input.select();
        
        // Handle save on blur or enter
        const save = async () => {
            const newValue = input.value.trim();
            
            if (newValue !== currentValue) {
                try {
                    // Prepare update data
                    const updateData = {};
                    updateData[field] = newValue;
                    
                    await api.put(`/leads/${id}`, updateData);
                    
                    element.textContent = newValue;
                    element.classList.remove('editing');
                    
                    showToast('Lead güncellendi', 'success');
                } catch (error) {
                    element.textContent = currentValue;
                    element.classList.remove('editing');
                    console.error('Failed to update lead:', error);
                }
            } else {
                element.textContent = currentValue;
                element.classList.remove('editing');
            }
        };
        
        const cancel = () => {
            element.textContent = currentValue;
            element.classList.remove('editing');
        };
        
        input.addEventListener('blur', save);
        input.addEventListener('keydown', (e) => {
            if (e.key === 'Enter') {
                e.preventDefault();
                save();
            } else if (e.key === 'Escape') {
                e.preventDefault();
                cancel();
            }
        });
    }

    setupDragAndDrop() {
        const uploadArea = document.querySelector('.card-body');
        if (!uploadArea) return;

        ['dragenter', 'dragover', 'dragleave', 'drop'].forEach(eventName => {
            uploadArea.addEventListener(eventName, this.preventDefaults, false);
        });

        ['dragenter', 'dragover'].forEach(eventName => {
            uploadArea.addEventListener(eventName, () => {
                uploadArea.classList.add('dragover');
            }, false);
        });

        ['dragleave', 'drop'].forEach(eventName => {
            uploadArea.addEventListener(eventName, () => {
                uploadArea.classList.remove('dragover');
            }, false);
        });

        uploadArea.addEventListener('drop', this.handleDrop.bind(this), false);
    }

    preventDefaults(e) {
        e.preventDefault();
        e.stopPropagation();
    }

    handleDrop(e) {
        const dt = e.dataTransfer;
        const files = dt.files;

        if (files.length > 0) {
            const fileInput = document.getElementById('fileInput');
            fileInput.files = files;
            
            // Trigger upload
            this.handleFileUpload();
        }
    }

    initializeCharts() {
        // Status chart will be initialized in charts.js
        // This is a placeholder for chart initialization
    }

    updateCharts() {
        // Update charts with current filter data
        if (window.updateAllCharts) {
            window.updateAllCharts(this.currentFilters);
        }
    }

    updateStatusChart(data) {
        if (window.updateStatusChart) {
            window.updateStatusChart(data);
        }
    }
}

// Global utility functions
function resetFilters() {
    const form = document.getElementById('filterForm');
    if (form) {
        form.reset();
        dashboard.currentFilters = {};
        dashboard.applyFilters();
    }
}

function refreshData() {
    dashboard.refreshDashboard();
    showToast('Veriler yenilendi', 'info');
}

// Modal functions
function showLeadModal(lead) {
    // Create and show lead details modal
    const modalHTML = `
        <div class="modal fade" id="leadModal" tabindex="-1">
            <div class="modal-dialog modal-lg">
                <div class="modal-content bg-dark">
                    <div class="modal-header bg-primary">
                        <h5 class="modal-title">Lead Detayları - ${lead.musteri_adi_soyadi}</h5>
                        <button type="button" class="btn-close btn-close-white" data-bs-dismiss="modal"></button>
                    </div>
                    <div class="modal-body">
                        ${createLeadDetailsHTML(lead)}
                    </div>
                    <div class="modal-footer">
                        <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">Kapat</button>
                        <button type="button" class="btn btn-primary" onclick="editLead(${lead.musteri_id})">Düzenle</button>
                    </div>
                </div>
            </div>
        </div>
    `;
    
    // Remove existing modal if any
    const existingModal = document.getElementById('leadModal');
    if (existingModal) {
        existingModal.remove();
    }
    
    // Add new modal to DOM
    document.body.insertAdjacentHTML('beforeend', modalHTML);
    
    // Show modal
    const modal = new bootstrap.Modal(document.getElementById('leadModal'));
    modal.show();
    
    // Clean up after modal is hidden
    document.getElementById('leadModal').addEventListener('hidden.bs.modal', () => {
        document.getElementById('leadModal').remove();
    });
}

function createLeadDetailsHTML(lead) {
    return `
        <div class="row">
            <div class="col-md-6">
                <h6 class="text-primary">Temel Bilgiler</h6>
                <table class="table table-dark table-sm">
                    <tr><th>Müşteri ID:</th><td>${lead.musteri_id}</td></tr>
                    <tr><th>İletişim ID:</th><td>${lead.iletisim_id || 'N/A'}</td></tr>
                    <tr><th>Müşteri Adı:</th><td>${lead.musteri_adi_soyadi || 'N/A'}</td></tr>
                    <tr><th>Telefon:</th><td>${lead.telefon || 'N/A'}</td></tr>
                    <tr><th>E-posta:</th><td>${lead.eposta || 'N/A'}</td></tr>
                    <tr><th>Şehir:</th><td>${lead.sehir || 'N/A'}</td></tr>
                    <tr><th>İlçe:</th><td>${lead.ilce || 'N/A'}</td></tr>
                </table>
            </div>
            <div class="col-md-6">
                <h6 class="text-success">Proje ve Takip</h6>
                <table class="table table-dark table-sm">
                    <tr><th>Proje:</th><td>${lead.proje || 'N/A'}</td></tr>
                    <tr><th>Atanan Personel:</th><td>${lead.atanan_personel || 'Atanmamış'}</td></tr>
                    <tr><th>Kaynak:</th><td>${lead.ilk_musteri_kaynagi || 'N/A'}</td></tr>
                    <tr><th>Durum:</th><td>${lead.donus_gorusme_sonucu || 'Belirtilmemiş'}</td></tr>
                    <tr><th>Talep Tarihi:</th><td>${formatDate(lead.talep_gelis_tarihi)}</td></tr>
                    <tr><th>Satış Yapıldı:</th><td>${lead.satis_yapildi_mi ? 'Evet' : 'Hayır'}</td></tr>
                    <tr><th>Satış Tutarı:</th><td>₺${formatCurrency(lead.satis_tutari || 0)}</td></tr>
                </table>
            </div>
        </div>
        ${lead.takip_notu ? `
            <div class="mt-3">
                <h6 class="text-warning">Takip Notu</h6>
                <div class="alert alert-info">${lead.takip_notu}</div>
            </div>
        ` : ''}
    `;
}

function showEditLeadModal(lead) {
    // This would create an edit form modal
    // Implementation would be similar to showLeadModal but with form fields
    showToast('Edit modal will be implemented', 'info');
}

// Initialize dashboard when DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
    window.dashboard = new Dashboard();
});

// Export global functions
window.resetFilters = resetFilters;
window.refreshData = refreshData;
window.showLeadModal = showLeadModal;
window.showEditLeadModal = showEditLeadModal;