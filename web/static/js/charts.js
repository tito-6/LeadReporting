// Charts Module for LeadTrackerPro
class ChartManager {
    constructor() {
        this.charts = {};
        this.chartConfig = {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: {
                    labels: {
                        color: '#ffffff',
                        font: {
                            family: 'Segoe UI, Tahoma, Geneva, Verdana, sans-serif'
                        }
                    }
                }
            },
            scales: {
                x: {
                    ticks: { color: '#ffffff' },
                    grid: { color: 'rgba(255, 255, 255, 0.1)' }
                },
                y: {
                    ticks: { color: '#ffffff' },
                    grid: { color: 'rgba(255, 255, 255, 0.1)' }
                }
            }
        };
        
        this.colorPalette = [
            '#0d6efd', '#198754', '#ffc107', '#dc3545', '#6f42c1',
            '#fd7e14', '#20c997', '#6c757d', '#e83e8c', '#17a2b8'
        ];
        
        this.init();
    }

    init() {
        // Set Chart.js global defaults
        Chart.defaults.color = '#ffffff';
        Chart.defaults.borderColor = 'rgba(255, 255, 255, 0.1)';
        Chart.defaults.backgroundColor = 'rgba(13, 110, 253, 0.1)';
        
        this.initializeCharts();
    }

    initializeCharts() {
        this.initStatusChart();
        this.initSourceChart();
    }

    initStatusChart() {
        const ctx = document.getElementById('statusChart');
        if (!ctx) return;

        this.charts.statusChart = new Chart(ctx, {
            type: 'bar',
            data: {
                labels: [],
                datasets: [{
                    label: 'Lead Sayısı',
                    data: [],
                    backgroundColor: this.colorPalette.map(color => color + '80'),
                    borderColor: this.colorPalette,
                    borderWidth: 2,
                    borderRadius: 8,
                    borderSkipped: false,
                }]
            },
            options: {
                ...this.chartConfig,
                plugins: {
                    ...this.chartConfig.plugins,
                    title: {
                        display: true,
                        text: 'Durum Bazlı Lead Dağılımı',
                        color: '#ffffff',
                        font: {
                            size: 16,
                            weight: 'bold'
                        }
                    },
                    tooltip: {
                        backgroundColor: 'rgba(0, 0, 0, 0.8)',
                        titleColor: '#ffffff',
                        bodyColor: '#ffffff',
                        borderColor: '#0d6efd',
                        borderWidth: 1,
                        callbacks: {
                            label: function(context) {
                                const value = context.parsed.y;
                                const total = context.dataset.data.reduce((a, b) => a + b, 0);
                                const percentage = ((value / total) * 100).toFixed(1);
                                return `${context.dataset.label}: ${value} (${percentage}%)`;
                            }
                        }
                    }
                },
                scales: {
                    ...this.chartConfig.scales,
                    y: {
                        ...this.chartConfig.scales.y,
                        beginAtZero: true,
                        title: {
                            display: true,
                            text: 'Lead Sayısı',
                            color: '#ffffff'
                        }
                    },
                    x: {
                        ...this.chartConfig.scales.x,
                        title: {
                            display: true,
                            text: 'Durum',
                            color: '#ffffff'
                        }
                    }
                },
                animation: {
                    duration: 1000,
                    easing: 'easeInOutQuart'
                }
            }
        });
    }

    initSourceChart() {
        const ctx = document.getElementById('sourceChart');
        if (!ctx) return;

        this.charts.sourceChart = new Chart(ctx, {
            type: 'doughnut',
            data: {
                labels: [],
                datasets: [{
                    data: [],
                    backgroundColor: this.colorPalette.map(color => color + '80'),
                    borderColor: this.colorPalette,
                    borderWidth: 2,
                    hoverBackgroundColor: this.colorPalette.map(color => color + 'cc'),
                    hoverBorderWidth: 3
                }]
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                plugins: {
                    legend: {
                        position: 'bottom',
                        labels: {
                            color: '#ffffff',
                            padding: 20,
                            usePointStyle: true,
                            font: {
                                size: 12
                            }
                        }
                    },
                    title: {
                        display: true,
                        text: 'Kaynak Dağılımı',
                        color: '#ffffff',
                        font: {
                            size: 16,
                            weight: 'bold'
                        }
                    },
                    tooltip: {
                        backgroundColor: 'rgba(0, 0, 0, 0.8)',
                        titleColor: '#ffffff',
                        bodyColor: '#ffffff',
                        borderColor: '#0d6efd',
                        borderWidth: 1,
                        callbacks: {
                            label: function(context) {
                                const value = context.parsed;
                                const total = context.dataset.data.reduce((a, b) => a + b, 0);
                                const percentage = ((value / total) * 100).toFixed(1);
                                return `${context.label}: ${value} (${percentage}%)`;
                            }
                        }
                    }
                },
                cutout: '50%',
                animation: {
                    animateRotate: true,
                    animateScale: true,
                    duration: 1000,
                    easing: 'easeInOutQuart'
                }
            }
        });
    }

    async updateStatusChart(statusData) {
        if (!this.charts.statusChart || !statusData) return;

        const labels = statusData.map(item => item.status);
        const data = statusData.map(item => item.count);
        const backgroundColors = data.map((_, index) => 
            this.colorPalette[index % this.colorPalette.length] + '80'
        );
        const borderColors = data.map((_, index) => 
            this.colorPalette[index % this.colorPalette.length]
        );

        this.charts.statusChart.data.labels = labels;
        this.charts.statusChart.data.datasets[0].data = data;
        this.charts.statusChart.data.datasets[0].backgroundColor = backgroundColors;
        this.charts.statusChart.data.datasets[0].borderColor = borderColors;

        this.charts.statusChart.update('active');
    }

    async updateSourceChart(filters = {}) {
        try {
            // Get audience analysis data to use for source chart
            const response = await api.get('/analysis/audience', filters);
            const audienceData = response.data;

            if (!this.charts.sourceChart || !audienceData) return;

            const labels = audienceData.map(item => item.info_form_gelis_yeri_2 || 'Belirtilmemiş');
            const data = audienceData.map(item => item.total_leads);
            const backgroundColors = data.map((_, index) => 
                this.colorPalette[index % this.colorPalette.length] + '80'
            );
            const borderColors = data.map((_, index) => 
                this.colorPalette[index % this.colorPalette.length]
            );

            this.charts.sourceChart.data.labels = labels;
            this.charts.sourceChart.data.datasets[0].data = data;
            this.charts.sourceChart.data.datasets[0].backgroundColor = backgroundColors;
            this.charts.sourceChart.data.datasets[0].borderColor = borderColors;

            this.charts.sourceChart.update('active');
        } catch (error) {
            console.error('Failed to update source chart:', error);
        }
    }

    async createTimeSeriesChart(canvasId, filters = {}) {
        const ctx = document.getElementById(canvasId);
        if (!ctx) return;

        try {
            const response = await api.get('/stats/timeseries', filters);
            const timeSeriesData = response.data;

            if (!timeSeriesData || timeSeriesData.length === 0) {
                this.showNoDataMessage(ctx);
                return;
            }

            const chart = new Chart(ctx, {
                type: 'line',
                data: {
                    labels: timeSeriesData.map(item => formatDate(item.date)),
                    datasets: [
                        {
                            label: 'Yeni Lead\'ler',
                            data: timeSeriesData.map(item => item.leads),
                            borderColor: '#0d6efd',
                            backgroundColor: '#0d6efd20',
                            fill: true,
                            tension: 0.4,
                            pointBackgroundColor: '#0d6efd',
                            pointBorderColor: '#ffffff',
                            pointBorderWidth: 2,
                            pointRadius: 4,
                            pointHoverRadius: 6
                        },
                        {
                            label: 'Satışlar',
                            data: timeSeriesData.map(item => item.sales),
                            borderColor: '#198754',
                            backgroundColor: '#19875420',
                            fill: true,
                            tension: 0.4,
                            pointBackgroundColor: '#198754',
                            pointBorderColor: '#ffffff',
                            pointBorderWidth: 2,
                            pointRadius: 4,
                            pointHoverRadius: 6
                        }
                    ]
                },
                options: {
                    ...this.chartConfig,
                    plugins: {
                        ...this.chartConfig.plugins,
                        title: {
                            display: true,
                            text: 'Zaman Serisi Analizi',
                            color: '#ffffff',
                            font: {
                                size: 16,
                                weight: 'bold'
                            }
                        }
                    },
                    scales: {
                        ...this.chartConfig.scales,
                        x: {
                            ...this.chartConfig.scales.x,
                            title: {
                                display: true,
                                text: 'Tarih',
                                color: '#ffffff'
                            }
                        },
                        y: {
                            ...this.chartConfig.scales.y,
                            beginAtZero: true,
                            title: {
                                display: true,
                                text: 'Sayı',
                                color: '#ffffff'
                            }
                        }
                    },
                    interaction: {
                        intersect: false,
                        mode: 'index'
                    }
                }
            });

            this.charts[canvasId] = chart;
        } catch (error) {
            console.error('Failed to create time series chart:', error);
            this.showErrorMessage(ctx);
        }
    }

    async createConversionFunnelChart(canvasId, filters = {}) {
        const ctx = document.getElementById(canvasId);
        if (!ctx) return;

        try {
            // Get status analysis for funnel
            const statusData = await loadStatusAnalysis(filters);
            
            if (!statusData || statusData.length === 0) {
                this.showNoDataMessage(ctx);
                return;
            }

            // Sort by count descending to create funnel effect
            const sortedData = statusData.sort((a, b) => b.count - a.count);
            
            const chart = new Chart(ctx, {
                type: 'bar',
                data: {
                    labels: sortedData.map(item => item.status),
                    datasets: [{
                        label: 'Lead Sayısı',
                        data: sortedData.map(item => item.count),
                        backgroundColor: sortedData.map((_, index) => {
                            const alpha = 1 - (index * 0.15); // Gradual transparency
                            return this.colorPalette[0] + Math.floor(alpha * 255).toString(16);
                        }),
                        borderColor: this.colorPalette[0],
                        borderWidth: 2,
                        borderRadius: 8
                    }]
                },
                options: {
                    ...this.chartConfig,
                    indexAxis: 'y', // Horizontal bar chart
                    plugins: {
                        ...this.chartConfig.plugins,
                        title: {
                            display: true,
                            text: 'Dönüşüm Hunisi',
                            color: '#ffffff',
                            font: {
                                size: 16,
                                weight: 'bold'
                            }
                        }
                    },
                    scales: {
                        x: {
                            ...this.chartConfig.scales.x,
                            beginAtZero: true,
                            title: {
                                display: true,
                                text: 'Lead Sayısı',
                                color: '#ffffff'
                            }
                        },
                        y: {
                            ...this.chartConfig.scales.y,
                            title: {
                                display: true,
                                text: 'Durum',
                                color: '#ffffff'
                            }
                        }
                    }
                }
            });

            this.charts[canvasId] = chart;
        } catch (error) {
            console.error('Failed to create conversion funnel chart:', error);
            this.showErrorMessage(ctx);
        }
    }

    async createPersonnelPerformanceChart(canvasId, filters = {}) {
        const ctx = document.getElementById(canvasId);
        if (!ctx) return;

        try {
            const personnelData = await loadPersonnelAnalysis(filters);
            
            if (!personnelData || personnelData.length === 0) {
                this.showNoDataMessage(ctx);
                return;
            }

            // Take top 10 performers
            const topPerformers = personnelData.slice(0, 10);

            const chart = new Chart(ctx, {
                type: 'radar',
                data: {
                    labels: topPerformers.map(item => item.personel_adi),
                    datasets: [{
                        label: 'Dönüşüm Oranı (%)',
                        data: topPerformers.map(item => item.conversion_rate),
                        backgroundColor: this.colorPalette[2] + '40',
                        borderColor: this.colorPalette[2],
                        borderWidth: 2,
                        pointBackgroundColor: this.colorPalette[2],
                        pointBorderColor: '#ffffff',
                        pointBorderWidth: 2,
                        pointRadius: 4
                    }]
                },
                options: {
                    responsive: true,
                    maintainAspectRatio: false,
                    plugins: {
                        legend: {
                            display: false
                        },
                        title: {
                            display: true,
                            text: 'Personel Performans Radarı',
                            color: '#ffffff',
                            font: {
                                size: 16,
                                weight: 'bold'
                            }
                        }
                    },
                    scales: {
                        r: {
                            beginAtZero: true,
                            max: Math.max(...topPerformers.map(item => item.conversion_rate)) * 1.2,
                            ticks: {
                                color: '#ffffff',
                                backdropColor: 'transparent'
                            },
                            grid: {
                                color: 'rgba(255, 255, 255, 0.2)'
                            },
                            angleLines: {
                                color: 'rgba(255, 255, 255, 0.2)'
                            },
                            pointLabels: {
                                color: '#ffffff',
                                font: {
                                    size: 12
                                }
                            }
                        }
                    }
                }
            });

            this.charts[canvasId] = chart;
        } catch (error) {
            console.error('Failed to create personnel performance chart:', error);
            this.showErrorMessage(ctx);
        }
    }

    showNoDataMessage(ctx) {
        const container = ctx.parentElement;
        container.innerHTML = `
            <div class="d-flex justify-content-center align-items-center h-100">
                <div class="text-center text-muted">
                    <i class="bi bi-graph-up fs-1 mb-3"></i>
                    <h5>Veri Bulunamadı</h5>
                    <p>Seçilen filtreler için grafik verisi bulunmuyor.</p>
                </div>
            </div>
        `;
    }

    showErrorMessage(ctx) {
        const container = ctx.parentElement;
        container.innerHTML = `
            <div class="d-flex justify-content-center align-items-center h-100">
                <div class="text-center text-danger">
                    <i class="bi bi-exclamation-triangle fs-1 mb-3"></i>
                    <h5>Grafik Yüklenemiyor</h5>
                    <p>Grafik verisi yüklenirken bir hata oluştu.</p>
                </div>
            </div>
        `;
    }

    destroyChart(chartId) {
        if (this.charts[chartId]) {
            this.charts[chartId].destroy();
            delete this.charts[chartId];
        }
    }

    destroyAllCharts() {
        Object.keys(this.charts).forEach(chartId => {
            this.destroyChart(chartId);
        });
    }

    async updateAllCharts(filters = {}) {
        // Update existing charts with new filter data
        const statusData = await loadStatusAnalysis(filters);
        if (statusData) {
            this.updateStatusChart(statusData);
        }
        
        await this.updateSourceChart(filters);
    }

    // Method to create advanced visualizations
    async createAdvancedDashboard(containerId, filters = {}) {
        const container = document.getElementById(containerId);
        if (!container) return;

        // Create advanced dashboard with multiple charts
        container.innerHTML = `
            <div class="row">
                <div class="col-lg-6 mb-4">
                    <div class="card bg-dark border-secondary">
                        <div class="card-header">
                            <h6 class="card-title mb-0">Zaman Serisi</h6>
                        </div>
                        <div class="card-body">
                            <canvas id="timeSeriesChart"></canvas>
                        </div>
                    </div>
                </div>
                <div class="col-lg-6 mb-4">
                    <div class="card bg-dark border-secondary">
                        <div class="card-header">
                            <h6 class="card-title mb-0">Dönüşüm Hunisi</h6>
                        </div>
                        <div class="card-body">
                            <canvas id="funnelChart"></canvas>
                        </div>
                    </div>
                </div>
                <div class="col-12">
                    <div class="card bg-dark border-secondary">
                        <div class="card-header">
                            <h6 class="card-title mb-0">Personel Performans</h6>
                        </div>
                        <div class="card-body">
                            <canvas id="performanceChart"></canvas>
                        </div>
                    </div>
                </div>
            </div>
        `;

        // Initialize the charts
        await this.createTimeSeriesChart('timeSeriesChart', filters);
        await this.createConversionFunnelChart('funnelChart', filters);
        await this.createPersonnelPerformanceChart('performanceChart', filters);
    }
}

// Initialize chart manager
let chartManager;

document.addEventListener('DOMContentLoaded', () => {
    chartManager = new ChartManager();
});

// Global functions for chart updates
function updateStatusChart(data) {
    if (chartManager) {
        chartManager.updateStatusChart(data);
    }
}

function updateAllCharts(filters) {
    if (chartManager) {
        chartManager.updateAllCharts(filters);
    }
}

// Export for use in other modules
window.chartManager = chartManager;
window.updateStatusChart = updateStatusChart;
window.updateAllCharts = updateAllCharts;