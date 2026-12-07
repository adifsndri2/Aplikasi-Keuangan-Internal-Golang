import TransactionPage from '../components/transactionPage'
import Badge from '../components/badge'
import { rupiah, tgl } from '../format' 

const columns = [
    { key: 'document_no', label: 'Order Reference' }, 
    { key: 'so_code', label: 'Kode SO', render: (v) => v || <span className='mute'>tanpa SO</span> }, 
    { key: 'partner_name', label: 'Customer' }, 
    { key: 'sales_name', label: 'Sales' }, 
    { key: 'creation_date', label: 'Creation Date', render: tgl }, 
    { key: 'document_status', label: 'Status SO', render: (v) => <Badge text= {v} /> }, 
    { key: 'payment_status', label: 'Status Bayar', render: (v) => <Badge text= {v} /> }, 
    { key: 'total_amount', label: 'Total SO', render: rupiah, right: true },
]

const filters = [
    { name: 'start_date', label: 'Tanggal mulai (Creation Date)', type: 'date' }, 
    { name: 'end_date', label: 'Tanggal akhir (Creation Date)', type: 'date' }, 
    { name: 'party', label: 'Customer' }, 
    { name: 'sales', label: 'Sales' }, 
    { name: 'status', label: 'Status SO' }, 
    { name: 'payment_status', label: 'Status bayar', options: ['Paid', 'Not Paid', '-'] }, 
    { name: 'so', label: 'Kode SO' },
]

const hint = 'Satu barus per SO, nominal dari Total Sales Order. Koder kolom Kode SO (Cadangan : Order Reference).' + 'Semua baru ber-kode SO dihitung, apapun statusnya, Status bayar kosong (belum ada invoice) tampil -. '

export default function AccountRecieveable() {
    return (
        <TransactionPage module='ar' title='Account Recieveable' uploadLabel='Upload Excel' flow='pemasukan' hint={hint} columns={columns} filters={filters} />
    )
}