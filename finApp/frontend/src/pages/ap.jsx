import TransactionPage from '../components/transactionPage'
import Badge from '../components/badge'
import { rupiah, tgl } from '../format'

const columns = [
    { key: 'document_no', label: 'Order Reference' },
    { key: 'so_code', label: 'Kode SO', render: (v) => v || <span className='mute'> Tanpa SO </span>},
    { key: 'vendor_name', label: 'Vendor'},
    { key: 'buyer_name', label: 'Buyer' },
    { key: 'sales_name', label: 'Sales', listOnly: true },
    { key: 'order_deadline', label: "Order Deadline", render: tgl },
    { key: 'document_status', label: 'Status', render: (v) => <Badge text={v} />},
    { key: 'payment_status', label: 'Status Bayar', render: (v) => <Badge text={v} /> },
    { key: 'document_total', label: 'Total', render: rupiah, right: true },
]

const filters = [
    { name: 'start_date', label: 'Tanggal Mulai (Order Deadline)', type: 'date' },
    { name: 'end_date', label: 'Tanggal Akhir (Order Deadline', type: 'date' },
    {name: 'party', label: 'Vendor'},
    { name: 'sales', label: 'Sales' },
    { name: ' status', label: 'Status dokumen' },
    { name: 'payment_status', label: 'Status bayar', options: ['Paid', 'Not Paid', '-'] },
    { name: 'so', label: 'Kode SO',}
]

const hint = 'Kode SO dibaca dari awal kolom Activites (SO0017 dan SO0017 sama sama menjadi SO0017). ' + 'Semua baris ber-kode SO dihitung, apapun statusnya (RFQ, Quotation, Internal). ' + 'Baris tanpa kode SO tidak dihitung di laporan. Paid atau Not Paid hanyal label, kosong tampil -. '

export default function AccountPayable() {
    return (
        <TransactionPage module='ap' title='Account Payable' uploadLabel='Upload Excel' flow='pengeluaran' hint ={hint} columns={columns} filters={filters} />
    )
}

