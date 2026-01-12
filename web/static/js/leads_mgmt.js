let allLeads = [];
let editingLeadId = null;
let currentPage = 1;
const pageSize = 20;

async function loadLeads() {
    try {
        const response = await fetch(`/api/v1/leads?page=${currentPage}&page_size=${pageSize}`);
        const result = await response.json();
        
        if (result.success) {
            allLeads = result.data || [];
            renderLeadsTable();
            renderPagination(result.pagination);
        } else {
            console.error('Failed to load leads:', result.error);
        }
    } catch (error) {
        console.error('Error loading leads:', error);
    }
}

function renderLeadsTable() {
    const tbody = document.getElementById('leadsTableBody');
    if (!tbody) return;
    
    if (allLeads.length === 0) {
        tbody.innerHTML = '<tr><td colspan="8" class="text-center">Henüz lead bulunmuyor</td></tr>';
        return;
    }
    
    tbody.innerHTML = allLeads.map(lead => {
        const talepTarihi = lead.talep_gelis_tarihi || '-';
        const musteriAdi = lead.musteri_adi_soyadi || '-';
        const proje = lead.proje_adi || '-';
        const kaynak = lead.ilk_musteri_kaynagi || lead.talep_musteri_kaynagi || '-';
        const personel = lead.atanan_personel || '-';
        const durum = lead.son_gorusme_sonucu || '-';
        
        return `
            <tr>
                <td>${talepTarihi}</td>
                <td>${musteriAdi}</td>
                <td>${proje}</td>
                <td>${kaynak}</td>
                <td>${personel}</td>
                <td>${durum}</td>
                <td>
                    <button class="btn btn-sm btn-info" onclick="viewLead('${lead.musteri_id}')">
                        <i class="fas fa-eye"></i>
                    </button>
                    <button class="btn btn-sm btn-warning" onclick="editLead('${lead.musteri_id}')">
                        <i class="fas fa-edit"></i>
                    </button>
                    <button class="btn btn-sm btn-danger" onclick="deleteLead('${lead.musteri_id}')">
                        <i class="fas fa-trash"></i>
                    </button>
                </td>
            </tr>
        `;
    }).join('');
}

function renderPagination(pagination) {
    const paginationDiv = document.getElementById('pagination');
    if (!paginationDiv || !pagination) return;
    
    const { page, pages, total } = pagination;
    let html = `<div class="d-flex justify-content-between align-items-center">
        <div>Toplam ${total} kayıt</div>
        <nav>
            <ul class="pagination mb-0">`;
    
    if (page > 1) {
        html += `<li class="page-item"><a class="page-link" href="#" onclick="goToPage(${page - 1})">Önceki</a></li>`;
    }
    
    for (let i = Math.max(1, page - 2); i <= Math.min(pages, page + 2); i++) {
        html += `<li class="page-item ${i === page ? 'active' : ''}">
            <a class="page-link" href="#" onclick="goToPage(${i})">${i}</a>
        </li>`;
    }
    
    if (page < pages) {
        html += `<li class="page-item"><a class="page-link" href="#" onclick="goToPage(${page + 1})">Sonraki</a></li>`;
    }
    
    html += `</ul></nav></div>`;
    paginationDiv.innerHTML = html;
}

function goToPage(page) {
    currentPage = page;
    loadLeads();
}

async function saveLead() {
    const id = editingLeadId;
    const musteriAdi = document.getElementById('leadCustomerName').value.trim();
    const proje = document.getElementById('leadProject').value;
    const kaynak = document.getElementById('leadSource').value;
    const personel = document.getElementById('leadPersonnel').value.trim();
    const telefon = document.getElementById('leadPhone').value.trim();
    const email = document.getElementById('leadEmail').value.trim();
    const gorusmeSonucu = document.getElementById('leadStatus').value;
    const notlar = document.getElementById('leadNotes').value.trim();
    
    if (!musteriAdi || !proje) {
        alert('Müşteri adı ve proje alanları zorunludur.');
        return;
    }
    
    const lead = {
        musteri_adi_soyadi: musteriAdi,
        proje_adi: proje,
        ilk_musteri_kaynagi: kaynak,
        atanan_personel: personel,
        telefon: telefon,
        email: email,
        son_gorusme_sonucu: gorusmeSonucu,
        son_gorusme_notu: notlar,
        talep_gelis_tarihi: new Date().toISOString().split('T')[0]
    };
    
    try {
        let response;
        if (id) {
            // Update existing
            response = await fetch(`/api/v1/leads/${id}`, {
                method: 'PUT',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(lead)
            });
        } else {
            // Create new
            response = await fetch('/api/v1/leads', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(lead)
            });
        }
        
        const result = await response.json();
        
        if (result.success) {
            alert(id ? 'Lead güncellendi!' : 'Lead eklendi!');
            cancelEdit();
            await loadLeads();
        } else {
            alert('Hata: ' + result.error);
        }
    } catch (error) {
        console.error('Error saving lead:', error);
        alert('Sunucu hatası');
    }
}

async function viewLead(id) {
    try {
        const response = await fetch(`/api/v1/leads/${id}`);
        const result = await response.json();
        
        if (result.success && result.data) {
            const lead = result.data;
            let details = `
                <strong>Müşteri:</strong> ${lead.musteri_adi_soyadi || '-'}<br>
                <strong>Proje:</strong> ${lead.proje_adi || '-'}<br>
                <strong>Kaynak:</strong> ${lead.ilk_musteri_kaynagi || '-'}<br>
                <strong>Personel:</strong> ${lead.atanan_personel || '-'}<br>
                <strong>Telefon:</strong> ${lead.telefon || '-'}<br>
                <strong>Email:</strong> ${lead.email || '-'}<br>
                <strong>Talep Tarihi:</strong> ${lead.talep_gelis_tarihi || '-'}<br>
                <strong>Görüşme Sonucu:</strong> ${lead.son_gorusme_sonucu || '-'}<br>
                <strong>Notlar:</strong> ${lead.son_gorusme_notu || '-'}<br>
            `;
            
            document.getElementById('leadDetailsContent').innerHTML = details;
            const modal = new bootstrap.Modal(document.getElementById('leadDetailsModal'));
            modal.show();
        }
    } catch (error) {
        console.error('Error viewing lead:', error);
    }
}

function editLead(id) {
    const lead = allLeads.find(l => l.musteri_id === id);
    if (!lead) return;
    
    editingLeadId = id;
    
    document.getElementById('leadCustomerName').value = lead.musteri_adi_soyadi || '';
    document.getElementById('leadProject').value = lead.proje_adi || '';
    document.getElementById('leadSource').value = lead.ilk_musteri_kaynagi || '';
    document.getElementById('leadPersonnel').value = lead.atanan_personel || '';
    document.getElementById('leadPhone').value = lead.telefon || '';
    document.getElementById('leadEmail').value = lead.email || '';
    document.getElementById('leadStatus').value = lead.son_gorusme_sonucu || '';
    document.getElementById('leadNotes').value = lead.son_gorusme_notu || '';
    
    document.getElementById('btnSaveLead').innerText = 'Güncelle';
    document.getElementById('btnSaveLead').classList.remove('btn-primary');
    document.getElementById('btnSaveLead').classList.add('btn-warning');
    document.getElementById('btnCancelLead').style.display = 'inline-block';
    
    window.scrollTo(0, 0);
}

function cancelEdit() {
    editingLeadId = null;
    
    document.getElementById('leadCustomerName').value = '';
    document.getElementById('leadProject').value = '';
    document.getElementById('leadSource').value = '';
    document.getElementById('leadPersonnel').value = '';
    document.getElementById('leadPhone').value = '';
    document.getElementById('leadEmail').value = '';
    document.getElementById('leadStatus').value = '';
    document.getElementById('leadNotes').value = '';
    
    document.getElementById('btnSaveLead').innerText = 'Kaydet';
    document.getElementById('btnSaveLead').classList.remove('btn-warning');
    document.getElementById('btnSaveLead').classList.add('btn-primary');
    document.getElementById('btnCancelLead').style.display = 'none';
}

async function deleteLead(id) {
    if (!confirm('Bu lead\'i silmek istediğinizden emin misiniz?')) return;
    
    try {
        const response = await fetch(`/api/v1/leads/${id}`, {
            method: 'DELETE'
        });
        
        const result = await response.json();
        
        if (result.success) {
            alert('Lead silindi!');
            if (editingLeadId === id) {
                cancelEdit();
            }
            await loadLeads();
        } else {
            alert('Hata: ' + result.error);
        }
    } catch (error) {
        console.error('Error deleting lead:', error);
        alert('Sunucu hatası');
    }
}

// Initialize on page load
document.addEventListener('DOMContentLoaded', function() {
    loadLeads();
    
    document.getElementById('btnSaveLead')?.addEventListener('click', saveLead);
    document.getElementById('btnCancelLead')?.addEventListener('click', cancelEdit);
});
