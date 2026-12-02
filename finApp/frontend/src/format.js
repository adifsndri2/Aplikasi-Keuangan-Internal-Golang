const nf = new Intl.NumberFormat('id-ID', { minimumFractionDigits: 0, maximumFractionDigits: 2 })

export function rupiah(v) {
    if (v === '' || v === null || v === undefined) return ''
    const n = Number(v)
    if(Number.isNaN(n)) return ''
    return (n < 0 ? '-Rp ' : 'Rp ') + nf.format(Math.abs(n))
}

export function tgl(v) {
    if (!v) return ''
    const [y, m, d] = String(v).slice(0, 10).split('-')
    return d && m && y ? `${d}/${m}/${y}` : String(v)
}

const NAMA_BULAN = ['Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni', 'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember']

//'2026 - 01' -> 'Januari 2026'
export function bulan(p) {
    const [y, m] = String(p).split('-')
    return NAMA_BULAN[Number(m) - 1] ? `${NAMA_BULAN[Number(m) - 1]} ${y}` : String(p)
}

// Date -> '2026-01-31' (tanggal lokal)
export function ymd(d) {
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}