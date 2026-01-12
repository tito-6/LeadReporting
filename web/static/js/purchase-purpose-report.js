// Global variables to store chart instances and data
let chartInstances = {};
let currentReportData = null;
let sanayiProjects = []; // Store Sanayi projects for merging

document.addEventListener('DOMContentLoaded', function () {
    console.log('Purchase Purpose Report: DOMContentLoaded');

    // Initialize filters
    loadFilterOptions();

    // Set default dates (last month)
    const today = new Date();
    const startDate = new Date();
    startDate.setMonth(today.getMonth() - 1);

    const dateFromInput = document.getElementById('dateFrom');
    const dateToInput = document.getElementById('dateTo');

    if (dateFromInput && dateToInput) {
        dateFromInput.valueAsDate = startDate;
        dateToInput.valueAsDate = today;
    } else {
        console.error('Date inputs not found!');
    }

    // Load initial report
    loadReport();

    // Event listeners
    const applyBtn = document.getElementById('applyFilters');
    if (applyBtn) applyBtn.addEventListener('click', loadReport);

    const clearBtn = document.getElementById('clearFilters');
    if (clearBtn) clearBtn.addEventListener('click', clearFilters);

    // Auto-apply on change
    const projectSelect = document.getElementById('projectSelect');
    if (projectSelect) projectSelect.addEventListener('change', loadReport);

    const leadTypeSelect = document.getElementById('leadTypeSelect');
    if (leadTypeSelect) leadTypeSelect.addEventListener('change', loadReport);

    const pdfBtn = document.getElementById('exportPdfBtn');
    if (pdfBtn) pdfBtn.addEventListener('click', exportToPDF);

    const excelBtn = document.getElementById('exportExcelBtn');
    if (excelBtn) excelBtn.addEventListener('click', exportToExcel);
});

function clearFilters() {
    console.log('Clearing filters...');
    // Reset dates
    const today = new Date();
    const startDate = new Date();
    startDate.setMonth(today.getMonth() - 1);

    document.getElementById('dateFrom').valueAsDate = startDate;
    document.getElementById('dateTo').valueAsDate = today;

    // Reset project select
    if (projectSelect) {
        projectSelect.selectedIndex = 0; // Select "Tümü"
    }

    // Reset lead type select
    const leadTypeSelect = document.getElementById('leadTypeSelect');
    if (leadTypeSelect) {
        leadTypeSelect.selectedIndex = 0;
    }

    // Reload report
    loadReport();
}

function loadFilterOptions() {
    console.log('Loading filter options...');
    fetch('/api/v1/filters/options')
        .then(response => response.json())
        .then(data => {
            if (data.success) {
                processAndPopulateProjects(data.data.projects);
            } else {
                console.error('Failed to load filter options:', data.error);
            }
        })
        .catch(error => console.error('Error loading filters:', error));
}

function processAndPopulateProjects(projects) {
    const select = document.getElementById('projectSelect');
    if (!select) return;

    select.innerHTML = '<option value="" selected>Tümü</option>';

    sanayiProjects = [];
    const otherProjects = [];

    if (projects && projects.length > 0) {
        projects.forEach(p => {
            if (p && p.toLowerCase().includes('sanayi')) {
                sanayiProjects.push(p);
            } else {
                otherProjects.push(p);
            }
        });

        // Add "Model Sanayi Merkezi" option if there are Sanayi projects
        if (sanayiProjects.length > 0) {
            const opt = document.createElement('option');
            opt.value = "Model Sanayi Merkezi";
            opt.textContent = "Model Sanayi Merkezi";
            select.appendChild(opt);
        }

        // Add other projects
        otherProjects.forEach(option => {
            const opt = document.createElement('option');
            opt.value = option;
            opt.textContent = option;
            select.appendChild(opt);
        });
    }
}

function loadReport() {
    const dateFromInput = document.getElementById('dateFrom');
    const dateToInput = document.getElementById('dateTo');
    const projectSelect = document.getElementById('projectSelect');
    const leadTypeSelect = document.getElementById('leadTypeSelect');

    if (!dateFromInput || !dateToInput) {
        console.error('Required inputs missing');
        return;
    }

    const dateFrom = dateFromInput.value;
    const dateTo = dateToInput.value;

    let url = `/api/v1/reports/purchase-purpose?date_from=${dateFrom}&date_to=${dateTo}`;

    if (projectSelect) {
        const selectedOptions = Array.from(projectSelect.selectedOptions).map(option => option.value);
        if (selectedOptions.length > 0 && selectedOptions[0] !== "") {
            selectedOptions.forEach(p => {
                if (p === "Model Sanayi Merkezi") {
                    // Expand to all Sanayi projects
                    sanayiProjects.forEach(sp => {
                        url += `&project=${encodeURIComponent(sp)}`;
                    });
                } else {
                    url += `&project=${encodeURIComponent(p)}`;
                }
            });
        }
    }

    if (leadTypeSelect && leadTypeSelect.value) {
        url += `&lead_type=${encodeURIComponent(leadTypeSelect.value)}`;
    }

    console.log('Fetching report:', url);

    // Show loading state
    const container = document.getElementById('reportContent');
    if (container) {
        container.innerHTML = `
            <div class="text-center mt-5">
                <div class="spinner-border text-primary" role="status">
                    <span class="visually-hidden">Loading...</span>
                </div>
                <p class="mt-2">Rapor yükleniyor...</p>
            </div>`;
    }

    fetch(url)
        .then(response => response.json())
        .then(data => {
            console.log('Report data received:', data);
            if (data.success) {
                currentReportData = data.data;
                renderReport(data.data);
            } else {
                console.error('Error loading report:', data.error);
                if (container) container.innerHTML = `<div class="alert alert-danger">${data.error}</div>`;
            }
        })
        .catch(error => {
            console.error('Error:', error);
            if (container) container.innerHTML = `<div class="alert alert-danger">Rapor yüklenirken bir hata oluştu: ${error.message}</div>`;
        });
}

function renderReport(data) {
    console.log('Rendering report...');
    const container = document.getElementById('reportContent');
    if (!container) return;

    container.innerHTML = '';

    // Clear existing chart instances
    Object.values(chartInstances).forEach(chart => {
        if (chart && typeof chart.destroy === 'function') {
            chart.destroy();
        }
    });
    chartInstances = {};

    if (!data.project_breakdown || data.project_breakdown.length === 0) {
        container.innerHTML = '<div class="alert alert-info">Görüntülenecek veri bulunamadı.</div>';
        return;
    }

    data.project_breakdown.forEach((project, index) => {
        const card = document.createElement('div');
        card.className = 'card mb-4';

        const header = document.createElement('div');
        header.className = 'card-header bg-primary text-white';
        header.innerHTML = `<i class="fas fa-building me-1"></i> ${project.project_name}`;
        card.appendChild(header);

        const body = document.createElement('div');
        body.className = 'card-body';

        const row = document.createElement('div');
        row.className = 'row';

        // Purchase Purpose Section
        const colPurpose = document.createElement('div');
        colPurpose.className = 'col-md-6 mb-4';
        colPurpose.innerHTML = `
            <div class="d-flex justify-content-between align-items-center mb-2">
                <h5 class="card-title mb-0">Kullanım Amacı Talepleri</h5>
                <div class="btn-group btn-group-sm" role="group">
                    <button type="button" class="btn btn-outline-secondary active" onclick="toggleChartType('purpose', ${index}, 'pie')">
                        <i class="fas fa-chart-pie"></i>
                    </button>
                    <button type="button" class="btn btn-outline-secondary" onclick="toggleChartType('purpose', ${index}, 'bar')">
                        <i class="fas fa-chart-bar"></i>
                    </button>
                </div>
            </div>
            <div class="chart-container mb-3" style="position: relative; height:300px; width:100%">
                <canvas id="chart-purpose-${index}"></canvas>
            </div>
            <div class="table-responsive">
                <table class="table table-bordered table-striped table-sm" id="table-purpose-${index}">
                    <thead>
                        <tr>
                            <th>Amaç</th>
                            <th>Satılık</th>
                            <th>Kiralık</th>
                            <th>Toplam</th>
                            <th>Oran</th>
                        </tr>
                    </thead>
                    <tbody>
                        ${project.purposes.map(p => `
                            <tr>
                                <td>${p.purpose}</td>
                                <td>${p.satilik_count || 0}</td>
                                <td>${p.kiralik_count || 0}</td>
                                <td>${p.count}</td>
                                <td>%${p.percentage.toFixed(1)}</td>
                            </tr>
                        `).join('')}
                        <tr class="table-primary fw-bold">
                            <td>Genel Toplam</td>
                            <td>${project.purposes.reduce((sum, p) => sum + (p.satilik_count || 0), 0)}</td>
                            <td>${project.purposes.reduce((sum, p) => sum + (p.kiralik_count || 0), 0)}</td>
                            <td>${project.purposes.reduce((sum, p) => sum + p.count, 0)}</td>
                            <td>%100.0</td>
                        </tr>
                    </tbody>
                </table>
            </div>
        `;
        row.appendChild(colPurpose);

        // Type Section (Satılık/Kiralık)
        const colType = document.createElement('div');
        colType.className = 'col-md-6 mb-4';
        colType.innerHTML = `
            <div class="d-flex justify-content-between align-items-center mb-2">
                <h5 class="card-title mb-0">Satılık / Kiralık</h5>
                <div class="btn-group btn-group-sm" role="group">
                    <button type="button" class="btn btn-outline-secondary active" onclick="toggleChartType('type', ${index}, 'pie')">
                        <i class="fas fa-chart-pie"></i>
                    </button>
                    <button type="button" class="btn btn-outline-secondary" onclick="toggleChartType('type', ${index}, 'bar')">
                        <i class="fas fa-chart-bar"></i>
                    </button>
                </div>
            </div>
            <div class="chart-container mb-3" style="position: relative; height:300px; width:100%">
                <canvas id="chart-type-${index}"></canvas>
            </div>
            <div class="table-responsive">
                <table class="table table-bordered table-striped table-sm" id="table-type-${index}">
                    <thead>
                        <tr>
                            <th>Tip</th>
                            <th>Adet</th>
                            <th>Oran</th>
                        </tr>
                    </thead>
                    <tbody>
                        ${project.types.map(t => `
                            <tr>
                                <td>${t.type}</td>
                                <td>${t.count}</td>
                                <td>%${t.percentage.toFixed(1)}</td>
                            </tr>
                        `).join('')}
                        <tr class="table-primary fw-bold">
                            <td>Genel Toplam</td>
                            <td>${project.types.reduce((sum, t) => sum + t.count, 0)}</td>
                            <td>%100.0</td>
                        </tr>
                    </tbody>
                </table>
            </div>
        `;
        row.appendChild(colType);

        body.appendChild(row);
        card.appendChild(body);
        container.appendChild(card);

        // Initialize Charts
        // Use setTimeout to ensure canvas is in DOM
        setTimeout(() => {
            createChart(`chart-purpose-${index}`, 'pie',
                project.purposes.map(p => p.purpose),
                project.purposes.map(p => p.count),
                'Kullanım Amacı Talepleri'
            );

            createChart(`chart-type-${index}`, 'pie',
                project.types.map(t => t.type),
                project.types.map(t => t.count),
                'Satılık / Kiralık'
            );
        }, 0);
    });
}

function createChart(canvasId, type, labels, data, label) {
    const canvas = document.getElementById(canvasId);
    if (!canvas) {
        console.error(`Canvas element ${canvasId} not found`);
        return;
    }

    if (typeof Chart === 'undefined') {
        console.error('Chart.js library is not loaded!');
        return;
    }

    const ctx = canvas.getContext('2d');
    const backgroundColors = [
        '#007bff', '#dc3545', '#ffc107', '#28a745', '#17a2b8', '#6610f2', '#fd7e14', '#20c997'
    ];

    if (chartInstances[canvasId]) {
        chartInstances[canvasId].destroy();
    }

    try {
        chartInstances[canvasId] = new Chart(ctx, {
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
                legend: {
                    position: type === 'pie' ? 'bottom' : 'none',
                    display: type === 'pie'
                },
                scales: type === 'bar' ? {
                    yAxes: [{
                        ticks: {
                            beginAtZero: true,
                            maxTicksLimit: 8,
                            precision: 0
                        }
                    }]
                } : {}
            }
        });
    } catch (e) {
        console.error('Error creating chart:', e);
    }
}

function toggleChartType(category, index, type) {
    if (!currentReportData || !currentReportData.project_breakdown) return;

    const canvasId = `chart-${category}-${index}`;
    const project = currentReportData.project_breakdown[index];

    let labels, data, label;
    if (category === 'purpose') {
        labels = project.purposes.map(p => p.purpose);
        data = project.purposes.map(p => p.count);
        label = 'Kullanım Amacı Talepleri';
    } else {
        labels = project.types.map(t => t.type);
        data = project.types.map(t => t.count);
        label = 'Satılık / Kiralık';
    }

    createChart(canvasId, type, labels, data, label);

    // Update button states
    const canvas = document.getElementById(canvasId);
    if (canvas) {
        const container = canvas.closest('.col-md-6');
        if (container) {
            const buttons = container.querySelectorAll('.btn-group button');
            buttons.forEach(btn => {
                if (btn.onclick.toString().includes(`'${type}'`)) {
                    btn.classList.add('active');
                } else {
                    btn.classList.remove('active');
                }
            });
        }
    }
}

function exportToPDF() {
    if (typeof window.jspdf === 'undefined') {
        console.error('jsPDF library not loaded');
        alert('PDF kütüphanesi yüklenemedi.');
        return;
    }

    const { jsPDF } = window.jspdf;
    const doc = new jsPDF();

    const turkishToAscii = (text) => {
        if (!text) return text;
        const map = {
            'ç': 'c', 'Ç': 'C', 'ğ': 'g', 'Ğ': 'G', 'ı': 'i', 'İ': 'I',
            'ö': 'o', 'Ö': 'O', 'ş': 's', 'Ş': 'S', 'ü': 'u', 'Ü': 'U'
        };
        return text.replace(/[çÇğĞıİöÖşŞüÜ]/g, match => map[match] || match);
    };

    doc.text(turkishToAscii("Kullanım Amacı Talepleri Analizi"), 14, 15);
    doc.setFontSize(10);
    doc.text(`Tarih: ${new Date().toLocaleDateString()}`, 14, 22);

    let yPos = 30;

    if (currentReportData && currentReportData.project_breakdown) {
        currentReportData.project_breakdown.forEach((project, index) => {
            // Check if we need a new page
            if (yPos > 200) {
                doc.addPage();
                yPos = 20;
            }

            doc.setFontSize(12);
            doc.setTextColor(40, 40, 40);
            doc.text(turkishToAscii(project.project_name), 14, yPos);
            yPos += 10;

            // --- Purchase Purpose Section ---
            // Table
            const purposeData = project.purposes.map(p => [
                turkishToAscii(p.purpose),
                p.satilik_count || 0,
                p.kiralik_count || 0,
                p.count,
                `%${p.percentage.toFixed(1)}`
            ]);
            // Add Grand Total row for Purpose
            const purposeTotal = project.purposes.reduce((sum, p) => sum + p.count, 0);
            const purposeSatilikTotal = project.purposes.reduce((sum, p) => sum + (p.satilik_count || 0), 0);
            const purposeKiralikTotal = project.purposes.reduce((sum, p) => sum + (p.kiralik_count || 0), 0);

            purposeData.push(['Genel Toplam', purposeSatilikTotal, purposeKiralikTotal, purposeTotal, '%100.0']);

            doc.autoTable({
                startY: yPos,
                head: [[turkishToAscii('Amaç'), 'Satilik', 'Kiralik', 'Toplam', 'Oran']],
                body: purposeData,
                theme: 'striped',
                headStyles: { fillColor: [0, 123, 255] },
                margin: { left: 14, right: 105 }, // Left side
                didParseCell: function (data) {
                    if (data.row.index === purposeData.length - 1) {
                        data.cell.styles.fontStyle = 'bold';
                        data.cell.styles.fillColor = [220, 230, 241];
                    }
                }
            });

            let leftTableFinalY = doc.lastAutoTable.finalY;

            // Chart Image (Purpose)
            const canvasPurpose = document.getElementById(`chart-purpose-${index}`);
            if (canvasPurpose) {
                try {
                    const imgData = canvasPurpose.toDataURL('image/png');
                    // Add image to the right of the table
                    // x=110, y=yPos, width=90, height=60 (approx)
                    doc.addImage(imgData, 'PNG', 110, yPos, 90, 60);
                } catch (e) {
                    console.error('Error adding purpose chart to PDF:', e);
                }
            }

            // --- Type Section (Satılık/Kiralık) ---
            // Determine Y position for the next section (max of table or chart)
            yPos = Math.max(leftTableFinalY, yPos + 65) + 10;

            if (yPos > 250) {
                doc.addPage();
                yPos = 20;
            }

            // Table
            const typeData = project.types.map(t => [turkishToAscii(t.type), t.count, `%${t.percentage.toFixed(1)}`]);
            // Add Grand Total row for Type
            const typeTotal = project.types.reduce((sum, t) => sum + t.count, 0);
            typeData.push(['Genel Toplam', typeTotal, '%100.0']);

            doc.autoTable({
                startY: yPos,
                head: [['Tip', 'Adet', 'Oran']],
                body: typeData,
                theme: 'striped',
                headStyles: { fillColor: [40, 167, 69] },
                margin: { left: 14, right: 105 }, // Left side
                didParseCell: function (data) {
                    if (data.row.index === typeData.length - 1) {
                        data.cell.styles.fontStyle = 'bold';
                        data.cell.styles.fillColor = [220, 230, 241];
                    }
                }
            });

            let leftTableTypeFinalY = doc.lastAutoTable.finalY;

            // Chart Image (Type)
            const canvasType = document.getElementById(`chart-type-${index}`);
            if (canvasType) {
                try {
                    const imgData = canvasType.toDataURL('image/png');
                    doc.addImage(imgData, 'PNG', 110, yPos, 90, 60);
                } catch (e) {
                    console.error('Error adding type chart to PDF:', e);
                }
            }

            yPos = Math.max(leftTableTypeFinalY, yPos + 65) + 15;
        });
    }

    doc.save("satin_alma_amaci_analizi.pdf");
}

function exportToExcel() {
    if (typeof XLSX === 'undefined') {
        console.error('XLSX library not loaded');
        alert('Excel kütüphanesi yüklenemedi.');
        return;
    }

    if (!currentReportData || !currentReportData.project_breakdown) return;

    const wb = XLSX.utils.book_new();

    // Create a combined data array
    let excelData = [];

    currentReportData.project_breakdown.forEach(project => {
        excelData.push({ "Proje": project.project_name, "Kategori": "", "Değer": "", "Adet": "", "Oran": "" });

        // Purpose Data
        project.purposes.forEach(p => {
            excelData.push({
                "Proje": "",
                "Kategori": "Kullanım Amacı Talepleri",
                "Değer": p.purpose,
                "Satılık": p.satilik_count || 0,
                "Kiralık": p.kiralik_count || 0,
                "Adet": p.count,
                "Oran": `%${p.percentage.toFixed(1)}`
            });
        });
        // Grand Total for Purpose
        const purposeTotal = project.purposes.reduce((sum, p) => sum + p.count, 0);
        const purposeSatilikTotal = project.purposes.reduce((sum, p) => sum + (p.satilik_count || 0), 0);
        const purposeKiralikTotal = project.purposes.reduce((sum, p) => sum + (p.kiralik_count || 0), 0);

        excelData.push({
            "Proje": "",
            "Kategori": "Kullanım Amacı Talepleri",
            "Değer": "Genel Toplam",
            "Satılık": purposeSatilikTotal,
            "Kiralık": purposeKiralikTotal,
            "Adet": purposeTotal,
            "Oran": "%100.0"
        });

        excelData.push({}); // Separator

        // Type Data
        project.types.forEach(t => {
            excelData.push({
                "Proje": "",
                "Kategori": "Satılık / Kiralık",
                "Değer": t.type,
                "Adet": t.count,
                "Oran": `%${t.percentage.toFixed(1)}`
            });
        });
        // Grand Total for Type
        const typeTotal = project.types.reduce((sum, t) => sum + t.count, 0);
        excelData.push({
            "Proje": "",
            "Kategori": "Satılık / Kiralık",
            "Değer": "Genel Toplam",
            "Adet": typeTotal,
            "Oran": "%100.0"
        });

        excelData.push({}); // Empty row separator
    });

    const ws = XLSX.utils.json_to_sheet(excelData);

    // Auto-width for columns
    const wscols = [
        { wch: 25 }, // Proje
        { wch: 25 }, // Kategori
        { wch: 30 }, // Değer
        { wch: 10 }, // Adet
        { wch: 10 }  // Oran
    ];
    ws['!cols'] = wscols;

    XLSX.utils.book_append_sheet(wb, ws, "Rapor");
    XLSX.writeFile(wb, "satin_alma_amaci_analizi.xlsx");
}
