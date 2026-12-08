import TransactionPage from '../components/transactionPage'
import Badge from '../components/badge'
import { rupiah, tgl } from '../format'

const columns = [
    { key: 'document_no', label: 'Order Reference' },
    { key: 'so_code', label: 'Kode SO', render: (v) => v || <span className='mute'>Tanpa kode SO</span>},
    { key: 'vendor_name', label: 'Vendor'},
    { key: 'buyer_name', label: 'Buyer' },
    { key: 'sales_name', label: 'Sales', listOnly: true },
    { key: 'order_deadline', label: "Order Deadline", render: tgl },
    { key: 'document_status', label: 'Status', render: (v) => <Badge text={v} />},
    { key: 'payment_status', label: 'Status Bayar', render: (v) => <Badge text={v} /> },
    { key: 'document_total', label: 'Total', render: rupiah, right: true },
]

const filters = [
    { name: 'start_date', label: 'Dari tanggal Order Deadline', displayLabel: 'Dari', type: 'date', column: 'order_deadline' },
    { name: 'end_date', label: 'Sampai tanggal Order Deadline', displayLabel: 'Sampai', type: 'date', column: 'order_deadline' },
    { name: 'party', label: 'Vendor', type: 'search', placeholder: 'Cari vendor', column: 'vendor_name' },
    { name: 'status', label: 'Status dokumen', type: 'search', placeholder: 'Cari status', column: 'document_status' },
    { name: 'payment_status', label: 'Status bayar', options: ['Paid', 'Not Paid', '-'], column: 'payment_status' },
    { name: 'so', label: 'Kode SO', type: 'search', placeholder: 'Cari kode SO', column: 'so_code' }
]

const hint = 'Kode SO dibaca dari awal kolom Activities (contoh: SO0017). Semua baris dihitung apa pun statusnya. Baris tanpa kode SO tetap dihitung di laporan dan dikelompokkan sebagai Tanpa kode SO. Paid atau Not Paid hanya label, kosong tampil -. '

export default function AccountPayable() {
    return (
        <TransactionPage module='ap' title='Account Payable' uploadLabel='Upload Excel' flow='pengeluaran' hint ={hint} columns={columns} filters={filters} />
    )
}

