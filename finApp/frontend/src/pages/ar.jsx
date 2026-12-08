import TransactionPage from '../components/transactionPage'
import Badge from '../components/badge'
import { rupiah, tgl } from '../format' 

const columns = [
    { key: 'document_no', label: 'Order Reference' }, 
    { key: 'so_code', label: 'Kode SO', render: (v) => v || <span className='mute'>Tanpa kode SO</span> },
    { key: 'partner_name', label: 'Customer' }, 
    { key: 'sales_name', label: 'Sales' }, 
    { key: 'creation_date', label: 'Creation Date', render: tgl }, 
    { key: 'document_status', label: 'Status SO', render: (v) => <Badge text= {v} /> }, 
    { key: 'payment_status', label: 'Status Bayar', render: (v) => <Badge text= {v} /> }, 
    { key: 'total_amount', label: 'Total SO', render: rupiah, right: true },
]

const filters = [
    { name: 'start_date', label: 'Dari tanggal Creation Date', displayLabel: 'Dari', type: 'date', column: 'creation_date' },
    { name: 'end_date', label: 'Sampai tanggal Creation Date', displayLabel: 'Sampai', type: 'date', column: 'creation_date' },
    { name: 'party', label: 'Customer', type: 'search', placeholder: 'Cari customer', column: 'partner_name' },
    { name: 'sales', label: 'Sales', type: 'search', placeholder: 'Cari sales', column: 'sales_name' },
    { name: 'status', label: 'Status SO', type: 'search', placeholder: 'Cari status', column: 'document_status' },
    { name: 'payment_status', label: 'Status bayar', options: ['Paid', 'Not Paid', '-'], column: 'payment_status' },
    { name: 'so', label: 'Kode SO', type: 'search', placeholder: 'Cari kode SO', column: 'so_code' },
]

const hint = 'Satu baris per Sales Order, nominal dari Total Sales Order. Kode SO dibaca dari kolom Kode SO (cadangan: Order Reference). Semua baris dihitung apa pun statusnya; baris tanpa kode SO dikelompokkan terpisah di laporan. Status bayar kosong berarti belum ada invoice.'

export default function AccountRecieveable() {
    return (
        <TransactionPage module='ar' title='Account Receivable' uploadLabel='Upload Excel' flow='pemasukan' hint={hint} columns={columns} filters={filters} />
    )
}