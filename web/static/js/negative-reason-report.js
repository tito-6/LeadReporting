// negative-reason-report.js
// Fetch and visualize negative lead reasons by project, campaign, audience, etc.

let myBarChart = null;
let allData = null;
let filterOptions = {};
let currentChartType = 'bar';
let negativeReasons = [];

// Additional chart instances for breakdown sections
let personnelChart = null;
let projectChart = null;
let campaignChart = null;
let audienceChart = null;

// Store data for each breakdown chart
let personnelChartData = null;
let projectChartData = null;
let campaignChartData = null;
let audienceChartData = null;

// Track chart types for breakdowns
let breakdownChartTypes = {
    personnelChart: 'bar',
    projectChart: 'bar',
    campaignChartCanvas: 'bar',
    audienceChartCanvas: 'bar'
};

// Set Chart.js defaults
if (typeof Chart !== 'undefined') {
    Chart.defaults.global.defaultFontFamily = '-apple-system,system-ui,BlinkMacSystemFont,"Segoe UI",Roboto,"Helvetica Neue",Arial,sans-serif';
    Chart.defaults.global.defaultFontColor = '#292b2c';
}

document.addEventListener('DOMContentLoaded', function () {
    loadFilterOptions();
    loadData();
    
    // Filter event listeners
    document.getElementById('applyFilters').addEventListener('click', applyFilters);
    document.getElementById('resetFilters').addEventListener('click', resetFilters);
});

function switchChartType(type) {
    currentChartType = type;
    document.getElementById('barChartBtn').classList.toggle('active', type === 'bar');
    document.getElementById('pieChartBtn').classList.toggle('active', type === 'pie');
    if (allData && allData.chartData) {
        renderChart(allData.chartData);
    }
}

function switchBreakdownChart(canvasId, type) {
    breakdownChartTypes[canvasId] = type;
    
    const canvas = document.getElementById(canvasId);
    if (canvas) {
        const card = canvas.closest('.card');
        if (card) {
            const buttons = card.querySelectorAll('.btn-group button');
            buttons.forEach(btn => {
                const isBar = btn.innerHTML.includes('chart-bar');
                const isPie = btn.innerHTML.includes('chart-pie');
                if ((isBar && type === 'bar') || (isPie && type === 'pie')) {
                    btn.classList.add('active');
                } else {
                    btn.classList.remove('active');
                }
            });
        }
    }
    
    let dataMap = null;
    let title = '';
    
    if (canvasId === 'personnelChart') {
        dataMap = personnelChartData;
        title = 'Satış Personeline Göre';
    } else if (canvasId === 'projectChart') {
        dataMap = projectChartData;
        title = 'Projeye Göre';
    } else if (canvasId === 'campaignChartCanvas') {
        dataMap = campaignChartData;
        title = 'Kampanyaya Göre';
    } else if (canvasId === 'audienceChartCanvas') {
        dataMap = audienceChartData;
        title = 'Hedef Kitleye Göre';
    }
    
    if (dataMap) {
        renderBreakdownChart(canvasId, dataMap, title);
    }
}

function generateColors(count) {
    const colors = [
        'rgba(220, 53, 69, 0.8)',   // Red
        'rgba(255, 193, 7, 0.8)',   // Yellow
        'rgba(13, 110, 253, 0.8)',  // Blue
        'rgba(25, 135, 84, 0.8)',   // Green
        'rgba(111, 66, 193, 0.8)',  // Purple
        'rgba(253, 126, 20, 0.8)',  // Orange
        'rgba(13, 202, 240, 0.8)',  // Cyan
        'rgba(214, 51, 132, 0.8)',  // Pink
        'rgba(108, 117, 125, 0.8)', // Gray
        'rgba(32, 201, 151, 0.8)',  // Teal
    ];
    
    if (count <= colors.length) {
        return colors.slice(0, count);
    }
    
    const extraColors = [];
    for (let i = colors.length; i < count; i++) {
        const hue = (i * 137.5) % 360;
        extraColors.push(`hsla(${hue}, 70%, 50%, 0.8)`);
    }
    return [...colors, ...extraColors];
}

function loadFilterOptions() {
    fetch('/api/v1/filters/options')
        .then(response => response.json())
        .then(data => {
            if (data.success) {
                filterOptions = data.data;
                populateFilterDropdowns();
            }
        })
        .catch(err => console.error('Failed to load filter options:', err));
}

function populateFilterDropdowns() {
    const projectSelect = document.getElementById('projectSelect');
    if (filterOptions.projects) {
        projectSelect.innerHTML = '<option value="">Tümü</option>' + 
            filterOptions.projects.map(p => `<option value="${p}">${p}</option>`).join('');
    }
    
    const personnelSelect = document.getElementById('personnelSelect');
    if (filterOptions.personnel) {
        personnelSelect.innerHTML = '<option value="">Tümü</option>' + 
            filterOptions.personnel.map(p => `<option value="${p}">${p}</option>`).join('');
    }

    const platformSelect = document.getElementById('platformSelect');
    if (filterOptions.platforms) {
        platformSelect.innerHTML = '<option value="">Tümü</option>' + 
            filterOptions.platforms.map(p => `<option value="${p}">${p}</option>`).join('');
    }
    
    const campaignSelect = document.getElementById('campaignSelect');
    if (filterOptions.sources) {
        campaignSelect.innerHTML = '<option value="">Tümü</option>' + 
            filterOptions.sources.map(s => `<option value="${s}">${s}</option>`).join('');
    }
    
    const audienceSelect = document.getElementById('audienceSelect');
    if (filterOptions.audiences) {
        audienceSelect.innerHTML = '<option value="">Tümü</option>' + 
            filterOptions.audiences.map(a => `<option value="${a}">${a}</option>`).join('');
    }
    
    updateReasonFilter();
}

function updateReasonFilter() {
    const reasonSelect = document.getElementById('reasonSelect');
    if (negativeReasons && negativeReasons.length > 0) {
        reasonSelect.innerHTML = '<option value="">Tümü</option>' + 
            negativeReasons.map(r => `<option value="${r}">${r}</option>`).join('');
    }
}

function buildQueryString() {
    const params = new URLSearchParams();
    
    const dateFrom = document.getElementById('dateFrom').value;
    const dateTo = document.getElementById('dateTo').value;
    const project = document.getElementById('projectSelect').value;
    const personnel = document.getElementById('personnelSelect').value;
    const platform = document.getElementById('platformSelect').value;
    const campaign = document.getElementById('campaignSelect').value;
    const audience = document.getElementById('audienceSelect').value;
    const reason = document.getElementById('reasonSelect').value;
    
    if (dateFrom) params.append('date_from', dateFrom);
    if (dateTo) params.append('date_to', dateTo);
    if (project) params.append('project', project);
    if (personnel) params.append('personnel', personnel);
    if (platform) params.append('platform', platform);
    if (campaign) params.append('source', campaign);
    if (audience) params.append('audience', audience);
    if (reason) params.append('negative_reason', reason);
    
    return params.toString();
}

function loadData() {
    const queryString = buildQueryString();
    const url = '/api/negative-reason-report' + (queryString ? '?' + queryString : '');
    
    fetch(url)
        .then(response => response.json())
        .then(data => {
            allData = data;
            
            if (data.tableData && data.tableData.rows) {
                const reasonsSet = new Set();
                data.tableData.rows.forEach(row => {
                    if (row[3]) reasonsSet.add(row[3]);
                });
                negativeReasons = Array.from(reasonsSet).sort();
                updateReasonFilter();
            }
            
            renderChart(data.chartData);
            renderTable(data.tableData);
            renderInsights(data.insights);
            renderBreakdownCharts(data.tableData);
        })
        .catch(err => {
            console.error('Failed to load data:', err);
            document.getElementById('negativeReasonTableContainer').innerHTML = 
                '<div class="alert alert-danger">Failed to load data. Please try again.</div>';
        });
}

function applyFilters() {
    loadData();
}

function resetFilters() {
    document.getElementById('dateFrom').value = '';
    document.getElementById('dateTo').value = '';
    document.getElementById('projectSelect').value = '';
    document.getElementById('personnelSelect').value = '';
    document.getElementById('platformSelect').value = '';
    document.getElementById('campaignSelect').value = '';
    document.getElementById('audienceSelect').value = '';
    document.getElementById('reasonSelect').value = '';
    loadData();
}

function renderChart(chartData) {
    const ctx = document.getElementById('negativeReasonChart');
    
    if (myBarChart) {
        myBarChart.destroy();
    }
    
    if (!chartData || !chartData.labels || chartData.labels.length === 0) {
        ctx.getContext('2d').clearRect(0, 0, ctx.width, ctx.height);
        return;
    }
    
    const colors = generateColors(chartData.labels.length);
    const borderColors = colors.map(c => c.replace('0.8)', '1)'));
    
    const chartConfig = {
        type: currentChartType,
        data: {
            labels: chartData.labels,
            datasets: [{
                label: "Negative Lead Count",
                backgroundColor: currentChartType === 'pie' ? colors : colors,
                borderColor: currentChartType === 'pie' ? borderColors : borderColors,
                data: chartData.datasets[0].data,
            }],
        },
        options: {
            maintainAspectRatio: false,
            responsive: true,
            legend: {
                display: currentChartType === 'pie',
                position: 'right'
            },
            title: {
                display: true,
                text: 'Top 10 Negative Lead Reasons'
            },
        }
    };
    
    if (currentChartType === 'bar') {
        chartConfig.options.scales = {
            xAxes: [{
                gridLines: { display: false },
                ticks: {
                    maxTicksLimit: 10,
                    autoSkip: false,
                    maxRotation: 45,
                    minRotation: 45
                }
            }],
            yAxes: [{
                ticks: {
                    min: 0,
                    maxTicksLimit: 10,
                    beginAtZero: true
                },
                gridLines: { display: true }
            }],
        };
    }
    
    myBarChart = new Chart(ctx, chartConfig);
}

function renderTable(tableData) {
    if (!tableData || !tableData.rows || tableData.rows.length === 0) {
        document.getElementById('negativeReasonTableContainer').innerHTML = 
            '<div class="alert alert-info">No negative leads found with the selected filters.</div>';
        return;
    }
    
    const reasonMap = new Map();
    tableData.rows.forEach(row => {
        const project = row[0] || '-';
        const campaign = row[1] || '-';
        const audience = row[2] || '-';
        const reason = row[3] || '-';
        const personnel = row[4] || 'Atanmamış';
        
        const key = `${project}|||${campaign}|||${audience}|||${reason}|||${personnel}`;
        reasonMap.set(key, (reasonMap.get(key) || 0) + 1);
    });
    
    const sortedData = Array.from(reasonMap.entries())
        .map(([key, count]) => {
            const [project, campaign, audience, reason, personnel] = key.split('|||');
            return { project, campaign, audience, reason, personnel, count };
        })
        .sort((a, b) => b.count - a.count);
    
    let html = '<div class="table-responsive"><table class="table table-striped table-bordered table-hover"><thead class="table-dark"><tr>';
    html += '<th>Proje</th><th>Kampanya</th><th>Hedef Kitle</th><th>Olumsuzluk Nedeni</th><th>Satış Personeli</th><th>Adet</th>';
    html += '</tr></thead><tbody>';
    
    sortedData.forEach(item => {
        html += `<tr>
            <td>${item.project}</td>
            <td>${item.campaign}</td>
            <td>${item.audience}</td>
            <td><strong>${item.reason}</strong></td>
            <td>${item.personnel}</td>
            <td><span class="badge bg-danger">${item.count}</span></td>
        </tr>`;
    });
    
    html += '</tbody></table></div>';
    document.getElementById('negativeReasonTableContainer').innerHTML = html;
}

function renderInsights(insights) {
    let html = '';
    if (insights && insights.length > 0) {
        insights.forEach(item => {
            html += `<li class="list-group-item"><i class="fas fa-check-circle text-success me-2"></i>${item}</li>`;
        });
    } else {
        html = '<li class="list-group-item">No insights available</li>';
    }
    document.getElementById('insightsList').innerHTML = html;
}

function exportToExcel() {
    if (typeof XLSX === 'undefined') {
        alert('Excel library not loaded. Please refresh the page and try again.');
        return;
    }
    
    const wb = XLSX.utils.book_new();
    
    if (allData && allData.tableData && allData.tableData.rows) {
        const reasonMap = new Map();
        allData.tableData.rows.forEach(row => {
            const project = row[0] || '-';
            const campaign = row[1] || '-';
            const audience = row[2] || '-';
            const reason = row[3] || '-';
            const personnel = row[4] || 'Atanmamış';
            const key = `${project}|||${campaign}|||${audience}|||${reason}|||${personnel}`;
            reasonMap.set(key, (reasonMap.get(key) || 0) + 1);
        });
        
        const detailedData = Array.from(reasonMap.entries())
            .map(([key, count]) => {
                const [project, campaign, audience, reason, personnel] = key.split('|||');
                return [project, campaign, audience, reason, personnel, count];
            })
            .sort((a, b) => b[5] - a[5]);
        
        const ws1 = XLSX.utils.aoa_to_sheet([
            ['Proje', 'Kampanya', 'Hedef Kitle', 'Olumsuzluk Nedeni', 'Satış Personeli', 'Adet'],
            ...detailedData
        ]);
        XLSX.utils.book_append_sheet(wb, ws1, 'Detaylı Tablo');
        
        const personnelMap = new Map();
        allData.tableData.rows.forEach(row => {
            const personnel = row[4] || 'Atanmamış';
            personnelMap.set(personnel, (personnelMap.get(personnel) || 0) + 1);
        });
        const personnelData = Array.from(personnelMap.entries()).sort((a, b) => b[1] - a[1]);
        const ws2 = XLSX.utils.aoa_to_sheet([['Satış Personeli', 'Adet'], ...personnelData]);
        XLSX.utils.book_append_sheet(wb, ws2, 'Satış Personeline Göre');
        
        const projectMap = new Map();
        allData.tableData.rows.forEach(row => {
            const project = row[0] || '-';
            projectMap.set(project, (projectMap.get(project) || 0) + 1);
        });
        const projectData = Array.from(projectMap.entries()).sort((a, b) => b[1] - a[1]);
        const ws3 = XLSX.utils.aoa_to_sheet([['Proje', 'Adet'], ...projectData]);
        XLSX.utils.book_append_sheet(wb, ws3, 'Projeye Göre');
        
        const campaignMap = new Map();
        allData.tableData.rows.forEach(row => {
            const campaign = row[1] || '-';
            campaignMap.set(campaign, (campaignMap.get(campaign) || 0) + 1);
        });
        const campaignData = Array.from(campaignMap.entries()).sort((a, b) => b[1] - a[1]);
        const ws4 = XLSX.utils.aoa_to_sheet([['Kampanya', 'Adet'], ...campaignData]);
        XLSX.utils.book_append_sheet(wb, ws4, 'Kampanyaya Göre');
        
        const audienceMap = new Map();
        allData.tableData.rows.forEach(row => {
            const audience = row[2] || '-';
            audienceMap.set(audience, (audienceMap.get(audience) || 0) + 1);
        });
        const audienceData = Array.from(audienceMap.entries()).sort((a, b) => b[1] - a[1]);
        const ws5 = XLSX.utils.aoa_to_sheet([['Hedef Kitle', 'Adet'], ...audienceData]);
        XLSX.utils.book_append_sheet(wb, ws5, 'Hedef Kitleye Göre');
        
        if (allData.insights) {
            const insightData = [['Önemli Bulgular'], ...allData.insights.map(i => [i])];
            const ws6 = XLSX.utils.aoa_to_sheet(insightData);
            XLSX.utils.book_append_sheet(wb, ws6, 'Özet');
        }
    }
    
    const fileName = `Negative_Reason_Report_${new Date().toISOString().split('T')[0]}.xlsx`;
    XLSX.writeFile(wb, fileName);
}

function exportToPDF() {
    const printWindow = window.open('', '_blank');
    
    let content = `
        <!DOCTYPE html>
        <html>
        <head>
            <title>Negative Reason Report - ${new Date().toLocaleDateString('tr-TR')}</title>
            <style>
                body { font-family: Arial, sans-serif; margin: 20px; font-size: 12px; }
                h1 { color: #0d6efd; font-size: 24px; margin-bottom: 10px; }
                h2 { color: #212529; font-size: 16px; margin-top: 25px; margin-bottom: 10px; border-bottom: 2px solid #0d6efd; padding-bottom: 5px; }
                h3 { color: #495057; font-size: 14px; margin-top: 15px; margin-bottom: 8px; }
                table { width: 100%; border-collapse: collapse; margin: 15px 0; }
                th, td { border: 1px solid #dee2e6; padding: 6px 8px; text-align: left; font-size: 11px; }
                th { background-color: #212529; color: white; font-weight: 600; }
                tr:nth-child(even) { background-color: #f8f9fa; }
                .badge { background-color: #dc3545; color: white; padding: 3px 6px; border-radius: 3px; font-weight: bold; }
                .summary { margin: 15px 0; padding: 12px; background: #f8f9fa; border-left: 4px solid #0d6efd; }
                .chart-container { margin: 20px 0; text-align: center; page-break-inside: avoid; }
                .chart-image { max-width: 100%; height: auto; border: 1px solid #dee2e6; padding: 10px; background: white; }
                .section { page-break-inside: avoid; margin-bottom: 30px; }
                @media print {
                    body { margin: 10px; }
                    .section { page-break-inside: avoid; }
                    h2 { page-break-after: avoid; }
                }
            </style>
        </head>
        <body>
            <h1>Dönüş Olumsuzluk Nedeni Analizi</h1>
            <p><strong>Rapor Tarihi:</strong> ${new Date().toLocaleString('tr-TR')}</p>
    `;
    
    if (allData && allData.insights && allData.insights.length > 0) {
        content += '<div class="summary"><h3>Önemli Bulgular:</h3><ul style="margin: 5px 0; padding-left: 20px;">';
        allData.insights.forEach(insight => {
            content += `<li style="margin: 3px 0;">${insight}</li>`;
        });
        content += '</ul></div>';
    }
    
    content += '<div class="section"><h2>Genel Görünüm - Top 10 Negative Reasons</h2>';
    const mainChartImg = captureChartAsImage('negativeReasonChart');
    if (mainChartImg) {
        content += `<div class="chart-container"><img src="${mainChartImg}" class="chart-image" style="max-width: 800px;"/></div>`;
    }
    content += '</div>';
    
    if (allData && allData.tableData && allData.tableData.rows && allData.tableData.rows.length > 0) {
        content += '<div class="section"><h2>Detaylı Tablo</h2>';
        content += getDetailedTableHTML();
        content += '</div>';
    }
    
    content += '<div class="section"><h2>Satış Personeline Göre Analiz</h2>';
    const personnelChartImg = captureChartAsImage('personnelChart');
    if (personnelChartImg) {
        content += `<div class="chart-container"><img src="${personnelChartImg}" class="chart-image" style="max-width: 600px;"/></div>`;
    }
    content += '<h3>Detay Tablosu</h3>' + getPersonnelTableHTML() + '</div>';
    
    content += '<div class="section"><h2>Projeye Göre Analiz</h2>';
    const projectChartImg = captureChartAsImage('projectChart');
    if (projectChartImg) {
        content += `<div class="chart-container"><img src="${projectChartImg}" class="chart-image" style="max-width: 600px;"/></div>`;
    }
    content += '<h3>Detay Tablosu</h3>' + getProjectTableHTML() + '</div>';
    
    content += '<div class="section"><h2>Kampanyaya Göre Analiz</h2>';
    const campaignChartImg = captureChartAsImage('campaignChartCanvas');
    if (campaignChartImg) {
        content += `<div class="chart-container"><img src="${campaignChartImg}" class="chart-image" style="max-width: 600px;"/></div>`;
    }
    content += '<h3>Detay Tablosu</h3>' + getCampaignTableHTML() + '</div>';
    
    content += '<div class="section"><h2>Hedef Kitleye Göre Analiz</h2>';
    const audienceChartImg = captureChartAsImage('audienceChartCanvas');
    if (audienceChartImg) {
        content += `<div class="chart-container"><img src="${audienceChartImg}" class="chart-image" style="max-width: 600px;"/></div>`;
    }
    content += '<h3>Detay Tablosu</h3>' + getAudienceTableHTML() + '</div>';
    
    content += `<div style="margin-top: 30px; padding-top: 15px; border-top: 1px solid #dee2e6; text-align: center; font-size: 10px; color: #6c757d;">
        <p>LeadTrackerPro - Negative Reason Analysis Report</p>
        <p>Generated on ${new Date().toLocaleString('tr-TR')}</p>
    </div></body></html>`;
    
    printWindow.document.write(content);
    printWindow.document.close();
    setTimeout(() => { printWindow.print(); }, 500);
}

function captureChartAsImage(canvasId) {
    const canvas = document.getElementById(canvasId);
    if (!canvas) return null;
    try {
        return canvas.toDataURL('image/png');
    } catch (e) {
        console.error('Failed to capture chart:', e);
        return null;
    }
}

function getDetailedTableHTML() {
    if (!allData || !allData.tableData || !allData.tableData.rows) return '';
    
    const reasonMap = new Map();
    allData.tableData.rows.forEach(row => {
        const project = row[0] || '-';
        const campaign = row[1] || '-';
        const audience = row[2] || '-';
        const reason = row[3] || '-';
        const personnel = row[4] || 'Atanmamış';
        const key = `${project}|||${campaign}|||${audience}|||${reason}|||${personnel}`;
        reasonMap.set(key, (reasonMap.get(key) || 0) + 1);
    });
    
    const sortedData = Array.from(reasonMap.entries())
        .map(([key, count]) => {
            const [project, campaign, audience, reason, personnel] = key.split('|||');
            return { project, campaign, audience, reason, personnel, count };
        })
        .sort((a, b) => b.count - a.count);
    
    let html = '<table><thead><tr><th>Proje</th><th>Kampanya</th><th>Hedef Kitle</th><th>Olumsuzluk Nedeni</th><th>Satış Personeli</th><th>Adet</th></tr></thead><tbody>';
    sortedData.forEach(item => {
        html += `<tr><td>${item.project}</td><td>${item.campaign}</td><td>${item.audience}</td><td><strong>${item.reason}</strong></td><td>${item.personnel}</td><td><span class="badge">${item.count}</span></td></tr>`;
    });
    html += '</tbody></table>';
    return html;
}

function getPersonnelTableHTML() {
    if (!allData || !allData.tableData || !allData.tableData.rows) return '<p>No data</p>';
    
    const personnelMap = new Map();
    allData.tableData.rows.forEach(row => {
        const personnel = row[4] || 'Atanmamış';
        personnelMap.set(personnel, (personnelMap.get(personnel) || 0) + 1);
    });
    
    const sorted = Array.from(personnelMap.entries()).sort((a, b) => b[1] - a[1]);
    
    let html = '<table><thead><tr><th>Satış Personeli</th><th>Adet</th></tr></thead><tbody>';
    sorted.forEach(([personnel, count]) => {
        html += `<tr><td>${personnel}</td><td><span class="badge">${count}</span></td></tr>`;
    });
    html += '</tbody></table>';
    return html;
}

function getProjectTableHTML() {
    if (!allData || !allData.tableData || !allData.tableData.rows) return '<p>No data</p>';
    
    const projectMap = new Map();
    allData.tableData.rows.forEach(row => {
        const project = row[0] || '-';
        projectMap.set(project, (projectMap.get(project) || 0) + 1);
    });
    
    const sorted = Array.from(projectMap.entries()).sort((a, b) => b[1] - a[1]);
    
    let html = '<table><thead><tr><th>Proje</th><th>Adet</th></tr></thead><tbody>';
    sorted.forEach(([project, count]) => {
        html += `<tr><td>${project}</td><td><span class="badge">${count}</span></td></tr>`;
    });
    html += '</tbody></table>';
    return html;
}

function getCampaignTableHTML() {
    if (!allData || !allData.tableData || !allData.tableData.rows) return '<p>No data</p>';
    
    const campaignMap = new Map();
    allData.tableData.rows.forEach(row => {
        const campaign = row[1] || '-';
        campaignMap.set(campaign, (campaignMap.get(campaign) || 0) + 1);
    });
    
    const sorted = Array.from(campaignMap.entries()).sort((a, b) => b[1] - a[1]);
    
    let html = '<table><thead><tr><th>Kampanya</th><th>Adet</th></tr></thead><tbody>';
    sorted.forEach(([campaign, count]) => {
        html += `<tr><td>${campaign}</td><td><span class="badge">${count}</span></td></tr>`;
    });
    html += '</tbody></table>';
    return html;
}

function getAudienceTableHTML() {
    if (!allData || !allData.tableData || !allData.tableData.rows) return '<p>No data</p>';
    
    const audienceMap = new Map();
    allData.tableData.rows.forEach(row => {
        const audience = row[2] || '-';
        audienceMap.set(audience, (audienceMap.get(audience) || 0) + 1);
    });
    
    const sorted = Array.from(audienceMap.entries()).sort((a, b) => b[1] - a[1]);
    
    let html = '<table><thead><tr><th>Hedef Kitle</th><th>Adet</th></tr></thead><tbody>';
    sorted.forEach(([audience, count]) => {
        html += `<tr><td>${audience}</td><td><span class="badge">${count}</span></td></tr>`;
    });
    html += '</tbody></table>';
    return html;
}

function renderBreakdownCharts(tableData) {
    if (!tableData || !tableData.rows || tableData.rows.length === 0) return;
    
    const personnelMap = new Map();
    tableData.rows.forEach(row => {
        const personnel = row[4] || 'Atanmamış';
        personnelMap.set(personnel, (personnelMap.get(personnel) || 0) + 1);
    });
    personnelChartData = personnelMap;
    renderBreakdownChart('personnelChart', personnelMap, 'Satış Personeline Göre');
    renderBreakdownTable('personnelTableContainer', personnelMap, 'Satış Personeli');
    
    const projectMap = new Map();
    tableData.rows.forEach(row => {
        const project = row[0] || '-';
        projectMap.set(project, (projectMap.get(project) || 0) + 1);
    });
    projectChartData = projectMap;
    renderBreakdownChart('projectChart', projectMap, 'Projeye Göre');
    renderBreakdownTable('projectTableContainer', projectMap, 'Proje');
    
    const campaignMap = new Map();
    tableData.rows.forEach(row => {
        const campaign = row[1] || '-';
        campaignMap.set(campaign, (campaignMap.get(campaign) || 0) + 1);
    });
    campaignChartData = campaignMap;
    renderBreakdownChart('campaignChartCanvas', campaignMap, 'Kampanyaya Göre');
    renderBreakdownTable('campaignTableContainer', campaignMap, 'Kampanya');
    
    const audienceMap = new Map();
    tableData.rows.forEach(row => {
        const audience = row[2] || '-';
        audienceMap.set(audience, (audienceMap.get(audience) || 0) + 1);
    });
    audienceChartData = audienceMap;
    renderBreakdownChart('audienceChartCanvas', audienceMap, 'Hedef Kitleye Göre');
    renderBreakdownTable('audienceTableContainer', audienceMap, 'Hedef Kitle');
}

function renderBreakdownChart(canvasId, dataMap, title) {
    const canvas = document.getElementById(canvasId);
    if (!canvas) return;
    
    let chartVar;
    if (canvasId === 'personnelChart') chartVar = personnelChart;
    else if (canvasId === 'projectChart') chartVar = projectChart;
    else if (canvasId === 'campaignChartCanvas') chartVar = campaignChart;
    else if (canvasId === 'audienceChartCanvas') chartVar = audienceChart;
    
    if (chartVar) {
        chartVar.destroy();
    }
    
    const sorted = Array.from(dataMap.entries())
        .sort((a, b) => b[1] - a[1])
        .slice(0, 10);
    
    const labels = sorted.map(item => item[0]);
    const data = sorted.map(item => item[1]);
    const colors = generateColors(labels.length);
    
    const chartType = breakdownChartTypes[canvasId] || 'bar';
    
    const chartConfig = {
        type: chartType,
        data: {
            labels: labels,
            datasets: [{
                label: 'Count',
                data: data,
                backgroundColor: colors,
                borderColor: colors.map(c => c.replace('0.8)', '1)')),
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            legend: {
                display: chartType === 'pie',
                position: 'right'
            },
            title: {
                display: true,
                text: title
            }
        }
    };
    
    if (chartType === 'bar') {
        chartConfig.options.scales = {
            xAxes: [{
                gridLines: { display: false },
                ticks: {
                    maxRotation: 45,
                    minRotation: 45
                }
            }],
            yAxes: [{
                ticks: {
                    min: 0,
                    beginAtZero: true
                },
                gridLines: { display: true }
            }]
        };
    }
    
    const newChart = new Chart(canvas, chartConfig);
    
    if (canvasId === 'personnelChart') personnelChart = newChart;
    else if (canvasId === 'projectChart') projectChart = newChart;
    else if (canvasId === 'campaignChartCanvas') campaignChart = newChart;
    else if (canvasId === 'audienceChartCanvas') audienceChart = newChart;
}

function renderBreakdownTable(containerId, dataMap, columnName) {
    const container = document.getElementById(containerId);
    if (!container) return;
    
    const sorted = Array.from(dataMap.entries())
        .sort((a, b) => b[1] - a[1]);
    
    let html = '<div class="table-responsive"><table class="table table-sm table-striped table-bordered">';
    html += `<thead class="table-dark"><tr><th>${columnName}</th><th>Adet</th></tr></thead><tbody>`;
    
    sorted.forEach(([name, count]) => {
        html += `<tr><td>${name}</td><td><span class="badge bg-danger">${count}</span></td></tr>`;
    });
    
    html += '</tbody></table></div>';
    container.innerHTML = html;
}
