let allOffers = [];
let editingOfferId = null;

async function loadOffers() {
    try {
        const response = await fetch('/api/v1/offers/');
        const result = await response.json();
        
        if (result.success) {
            allOffers = result.data || [];
            renderOffersTable();
        } else {
            console.error('Failed to load offers:', result.error);
        }
    } catch (error) {
        console.error('Error loading offers:', error);
    }
}

function renderOffersTable() {
    const tbody = document.getElementById('offersTableBody');
    if (!tbody) return;
    
    if (allOffers.length === 0) {
        tbody.innerHTML = '<tr><td colspan="9" class="text-center">Henüz teklif bulunmuyor</td></tr>';
        return;
    }
    
    tbody.innerHTML = allOffers.map(offer => {
        const tarih = offer.tarih ? new Date(offer.tarih).toLocaleDateString('tr-TR') : '-';
        const tutar = offer.tutar ? offer.tutar.toLocaleString('tr-TR', { minimumFractionDigits: 2 }) : '0.00';
        const durum = offer.durum || 'Bekliyor';
        const statusClass = durum === 'Onaylandı' ? 'success' : durum === 'Reddedildi' ? 'danger' : 'warning';
        
        return `
            <tr>
                <td>${tarih}</td>
                <td>${offer.musteri_adi || '-'}</td>
                <td>${offer.proje || '-'}</td>
                <td>${tutar} ${offer.para_birimi || 'TL'}</td>
                <td><span class="badge bg-${statusClass}">${durum}</span></td>
                <td>${offer.atanan_personel || '-'}</td>
                <td>${offer.notlar || '-'}</td>
                <td>
                    <button class="btn btn-sm btn-warning" onclick="editOffer('${offer.id}')">
                        <i class="fas fa-edit"></i>
                    </button>
                    <button class="btn btn-sm btn-danger" onclick="deleteOffer('${offer.id}')">
                        <i class="fas fa-trash"></i>
                    </button>
                </td>
            </tr>
        `;
    }).join('');
}

async function saveOffer() {
    const id = editingOfferId;
    const tarih = document.getElementById('offerDate').value;
    const musteriAdi = document.getElementById('offerCustomer').value.trim();
    const proje = document.getElementById('offerProject').value;
    const tutar = parseFloat(document.getElementById('offerAmount').value);
    const paraBirimi = document.getElementById('offerCurrency').value;
    const atananPersonel = document.getElementById('offerPersonnel').value;
    const durum = document.getElementById('offerStatus').value;
    const notlar = document.getElementById('offerNotes').value.trim();
    
    if (!tarih || !musteriAdi || !proje || isNaN(tutar) || tutar <= 0) {
        alert('Lütfen tüm zorunlu alanları doldurun.');
        return;
    }
    
    const offer = {
        tarih: new Date(tarih).toISOString(),
        musteri_adi: musteriAdi,
        proje,
        tutar,
        para_birimi: paraBirimi,
        atanan_personel: atananPersonel,
        durum,
        notlar
    };
    
    try {
        let response;
        if (id) {
            // Update existing
            response = await fetch(`/api/v1/offers?id=${id}`, {
                method: 'PUT',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(offer)
            });
        } else {
            // Create new
            response = await fetch('/api/v1/offers/', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(offer)
            });
        }
        
        const result = await response.json();
        
        if (result.success) {
            alert(id ? 'Teklif güncellendi!' : 'Teklif eklendi!');
            cancelEdit();
            await loadOffers();
        } else {
            alert('Hata: ' + result.error);
        }
    } catch (error) {
        console.error('Error saving offer:', error);
        alert('Sunucu hatası');
    }
}

function editOffer(id) {
    const offer = allOffers.find(o => o.id === id);
    if (!offer) return;
    
    editingOfferId = id;
    
    const tarihDate = offer.tarih ? new Date(offer.tarih) : new Date();
    const tarihStr = tarihDate.toISOString().split('T')[0];
    
    document.getElementById('offerDate').value = tarihStr;
    document.getElementById('offerCustomer').value = offer.musteri_adi || '';
    document.getElementById('offerProject').value = offer.proje || '';
    document.getElementById('offerAmount').value = offer.tutar || 0;
    document.getElementById('offerCurrency').value = offer.para_birimi || 'TL';
    document.getElementById('offerPersonnel').value = offer.atanan_personel || '';
    document.getElementById('offerStatus').value = offer.durum || 'Bekliyor';
    document.getElementById('offerNotes').value = offer.notlar || '';
    
    document.getElementById('btnSaveOffer').innerText = 'Güncelle';
    document.getElementById('btnSaveOffer').classList.remove('btn-primary');
    document.getElementById('btnSaveOffer').classList.add('btn-warning');
    document.getElementById('btnCancelOffer').style.display = 'inline-block';
    
    window.scrollTo(0, 0);
}

function cancelEdit() {
    editingOfferId = null;
    
    document.getElementById('offerDate').value = '';
    document.getElementById('offerCustomer').value = '';
    document.getElementById('offerProject').value = '';
    document.getElementById('offerAmount').value = '';
    document.getElementById('offerCurrency').value = 'TL';
    document.getElementById('offerPersonnel').value = '';
    document.getElementById('offerStatus').value = 'Bekliyor';
    document.getElementById('offerNotes').value = '';
    
    document.getElementById('btnSaveOffer').innerText = 'Kaydet';
    document.getElementById('btnSaveOffer').classList.remove('btn-warning');
    document.getElementById('btnSaveOffer').classList.add('btn-primary');
    document.getElementById('btnCancelOffer').style.display = 'none';
}

async function deleteOffer(id) {
    if (!confirm('Bu teklifi silmek istediğinizden emin misiniz?')) return;
    
    try {
        const response = await fetch(`/api/v1/offers?id=${id}`, {
            method: 'DELETE'
        });
        
        const result = await response.json();
        
        if (result.success) {
            alert('Teklif silindi!');
            if (editingOfferId === id) {
                cancelEdit();
            }
            await loadOffers();
        } else {
            alert('Hata: ' + result.error);
        }
    } catch (error) {
        console.error('Error deleting offer:', error);
        alert('Sunucu hatası');
    }
}

// Initialize on page load
document.addEventListener('DOMContentLoaded', function() {
    loadOffers();
    
    document.getElementById('btnSaveOffer').addEventListener('click', saveOffer);
    document.getElementById('btnCancelOffer').addEventListener('click', cancelEdit);
});
