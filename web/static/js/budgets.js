// Global variables
let allBudgets = [];
let editingBudgetId = null;

// Load budgets on page load
document.addEventListener('DOMContentLoaded', function() {
    loadBudgets();
    
    // Form submit handler
    document.getElementById('budgetForm').addEventListener('submit', function(e) {
        e.preventDefault();
        saveBudget();
    });
});

// Show/hide add budget form
function showAddBudgetForm() {
    document.getElementById('addBudgetForm').style.display = 'block';
    editingBudgetId = null;
    document.getElementById('budgetForm').reset();
}

function cancelBudgetForm() {
    document.getElementById('addBudgetForm').style.display = 'none';
    editingBudgetId = null;
    document.getElementById('budgetForm').reset();
}

// Load all budgets
async function loadBudgets() {
    try {
        const response = await fetch('/api/v1/budgets/');
        const budgets = await response.json();
        allBudgets = budgets || [];
        renderBudgetsTable();
    } catch (error) {
        console.error('Error loading budgets:', error);
        alert('Bütçeler yüklenirken hata oluştu: ' + error.message);
    }
}

// Render budgets table
function renderBudgetsTable() {
    const tbody = document.getElementById('budgetsTableBody');
    
    if (!allBudgets || allBudgets.length === 0) {
        tbody.innerHTML = '<tr><td colspan="6" class="text-center">Henüz bütçe kaydı yok</td></tr>';
        return;
    }
    
    tbody.innerHTML = allBudgets.map(budget => `
        <tr>
            <td>${budget.project}</td>
            <td>${budget.platform}</td>
            <td class="text-end fw-bold">${formatCurrency(budget.amount)}</td>
            <td>${formatDate(budget.start_date)}</td>
            <td>${formatDate(budget.end_date)}</td>
            <td>
                <button class="btn btn-sm btn-warning" onclick="editBudget('${budget.id}')">
                    <i class="fas fa-edit"></i>
                </button>
                <button class="btn btn-sm btn-danger" onclick="deleteBudget('${budget.id}')">
                    <i class="fas fa-trash"></i>
                </button>
            </td>
        </tr>
    `).join('');
}

// Save budget (add or update)
async function saveBudget() {
    const budget = {
        project: document.getElementById('project').value,
        platform: document.getElementById('platform').value,
        amount: parseFloat(document.getElementById('amount').value),
        start_date: document.getElementById('startDate').value,
        end_date: document.getElementById('endDate').value
    };
    
    try {
        let response;
        if (editingBudgetId) {
            // Update existing budget
            response = await fetch(`/api/v1/budgets/${editingBudgetId}`, {
                method: 'PUT',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(budget)
            });
        } else {
            // Add new budget
            response = await fetch('/api/v1/budgets/', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(budget)
            });
        }
        
        if (response.ok) {
            alert('Bütçe başarıyla kaydedildi!');
            cancelBudgetForm();
            loadBudgets();
        } else {
            const error = await response.text();
            alert('Bütçe kaydedilirken hata oluştu: ' + error);
        }
    } catch (error) {
        console.error('Error saving budget:', error);
        alert('Bütçe kaydedilirken hata oluştu: ' + error.message);
    }
}

// Edit budget
function editBudget(id) {
    const budget = allBudgets.find(b => b.id === id);
    if (!budget) {
        alert('Bütçe bulunamadı!');
        return;
    }
    
    editingBudgetId = id;
    document.getElementById('project').value = budget.project;
    document.getElementById('platform').value = budget.platform;
    document.getElementById('amount').value = budget.amount;
    document.getElementById('startDate').value = budget.start_date;
    document.getElementById('endDate').value = budget.end_date;
    
    document.getElementById('addBudgetForm').style.display = 'block';
}

// Delete budget
async function deleteBudget(id) {
    if (!confirm('Bu bütçeyi silmek istediğinizden emin misiniz?')) {
        return;
    }
    
    try {
        const response = await fetch(`/api/v1/budgets/${id}`, {
            method: 'DELETE'
        });
        
        if (response.ok) {
            alert('Bütçe başarıyla silindi!');
            loadBudgets();
        } else {
            const error = await response.text();
            alert('Bütçe silinirken hata oluştu: ' + error);
        }
    } catch (error) {
        console.error('Error deleting budget:', error);
        alert('Bütçe silinirken hata oluştu: ' + error.message);
    }
}

// Helper: Format currency
function formatCurrency(amount) {
    return new Intl.NumberFormat('tr-TR', {
        style: 'currency',
        currency: 'TRY',
        minimumFractionDigits: 0,
        maximumFractionDigits: 0
    }).format(amount);
}

// Helper: Format date
function formatDate(dateStr) {
    if (!dateStr) return '-';
    const date = new Date(dateStr + 'T00:00:00');
    return date.toLocaleDateString('tr-TR', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit'
    });
}
