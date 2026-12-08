import { Fragment, useState } from 'react'
// Sub menu laporan ada di sidebar (Layout.jsx)
import { json, download } from '../api'
import { rupiah, tgl, bulan, ymd } from '../format'
import Badge from '../components/badge'
import Stat from '../components/Stat'

// Tiga laporan memakai satu komponen, dibedakan prop kind

const META = {
    forecast: {
        title: 'Laporan Forecasting',
        label: 'Forecasting',
        help: 'Proyeksi per bulan untuk rentang tanggal ke depan, dengan saldo berjalan.',
    },
    'profit-loss' : {
        title: 'Laporan Laba Rugi',
        label: 'Laba Rugi',
        help: 'Selisih per kelompok = total pemasukan dikurangi total pengeluaran. Semua baris dihitung; transaksi tanpa kode SO masuk kelompok Tanpa kode SO.',
    },
    cashflow: {
        title: 'Laporan Arus Kas',
        label: 'Arus Kas',
        help: 'Arus kas per bulan dengan saldo berjalan.',
    },
}

const headRow = { fontWeight: 600, background: '#F1F3F6' }
const cache = {} //hasil terakhir per jenis laporan, bertahan selama pindah tab

function initial(kind) {
    const today = new Date()
    if (kind === 'forecast') {
        const end = new Date(today)
        end.setMonth(end.getMonth() + 6)
        return {
            from: ymd(today),
            to: ymd(end),
            opening: '0'
        }
    }
    return {
        from: `${today.getFullYear()}-01-01`,
        to: ymd(today),
        opening: '0'
    }
}

// Satu baris dokumen. out=true menaruh angka di kolom Pengeluaran
//tail == jumlah sel kosong di kanan (Selisih, dan Saldo untuk tabel bulanan).

function LineRow ({ l, out, indent, tail }) {
    return (
        <tr>
            <td style={{ paddingLeft: indent }}> {l.doc}  <span className='mute'> {l.party} </span> </td>
            <td> {tgl(l.date)} </td>
            <td> <Badge text={l.status} /> </td>
            <td className='r'> {out ? '' : rupiah(l.amount)} </td>
            <td className='r'> {out ? rupiah(l.amount): ''} </td>
            {Array.from({ length: tail }, (_, i) => <td key={i} />)}
        </tr>
    )
}

function ProfitLossTable ({ result }) {
    const groups = result.groups || []
    const s = result.summary
    return (
        <div className='report-table-scroll' tabIndex={0} role='region' aria-label='Tabel laporan laba rugi'>
            <table>
                <caption className='visually-hidden'>Rincian laporan laba rugi</caption>
                <thead>
                    <tr>
                        <th> Kode SO / Dokumen </th>
                        <th> Tanggal </th>
                        <th> Status </th>
                        <th className= 'r'> Pemasukan </th>
                        <th className= 'r'> Pengeluaran </th>
                        <th className= 'r'> Selisih </th>
                    </tr>
                </thead>

                <tbody>
                    {groups.map((g) => (
                        <Fragment key={g.so}>
                            <tr style = {headRow}>
                                <td>{g.so || 'Tanpa kode SO'}</td>
                                <td colSpan={2}/>
                                <td className= 'r'> {rupiah(g.total_in)} </td>
                                <td className= 'r'> {rupiah(g.total_out)} </td>
                                <td className= 'r'> {rupiah(g.diff)} </td>
                            </tr>
                            {(g.income || []).map((l, i) => <LineRow key={`i${i}`} l={l} indent={28} tail={1} />)}

                            {(g.expense || []).map((l, i) => <LineRow key={`o${i}`} l={l} out indent={28} tail={1} />)}
                        </Fragment>
                    ))}

                    {groups.length === 0 && (
                        <tr> <td colSpan={6} className='mute'> Tidak ada data pada periode ini </td> </tr>
                    )}

                    <tr style={{ fontWeight: 700 }}>
                        <td colSpan={3}> TOTAL </td>
                        <td className='r'> {rupiah(s.total_in)} </td>
                        <td className='r'> {rupiah(s.total_out)} </td>
                        <td className='r'> {rupiah(s.diff)} </td>
                    </tr>
                </tbody>
            </table>
        </div>
    )
}

function MonthlyTable ({ result }) {
    const months = result.months || []
    const [open, setOpen] = useState(new Set())
    const toggle = (k) => setOpen((s) => {
        const n = new Set(s)
        if (n.has(k)) n.delete(k); else n.add(k)
            return n
    })

    const openAll = () => setOpen(new Set(months.flatMap((m) => [m.period, ...(m.sos || []).map((x) => `${m.period}/${x.so}`)])))
    const s = result.summary

    return (
        <>
            <div className='row' style={{ justifyContent: 'flex-start', gap: 8,  marginBottom: 8 }}>
                <button className='o' type='button' onClick={openAll}>Buka semua</button>
                <button className='o' type='button' onClick={() => setOpen(new Set())}>Tutup semua</button>
            </div>

            <div className='report-table-scroll' tabIndex={0} role='region' aria-label='Tabel laporan per bulan'>
                <table>
                    <caption className='visually-hidden'>Rincian laporan per bulan</caption>
                    <thead>
                        <tr>
                            <th> Periode / Kode SO / Dokumen </th>
                            <th> Tanggal </th>
                            <th> Status </th>
                            <th className='r'> Pemasukan </th>
                            <th className='r'> Pengeluaran </th>
                            <th className='r'> Selisih </th>
                            <th className='r'> Saldo </th>
                        </tr>
                    </thead>

                    <tbody>
                        <tr>
                            <td colSpan={6}> Saldo awal </td>
                            <td className = 'r'> {rupiah(result.opening)} </td>
                        </tr>

                        {months.map((m) => (
                            <Fragment key={m.period}>
                                <tr style={headRow}>
                                    <td>
                                        <button className='table-toggle' type='button' aria-expanded={open.has(m.period)} onClick={() => toggle(m.period)}>
                                            {open.has(m.period) ? '▾' : '▸'} {bulan(m.period)}
                                        </button>
                                    </td>
                                    <td colSpan={2} />
                                    <td className='r'> {rupiah(m.in)} </td>
                                    <td className='r'> {rupiah(m.out)} </td>
                                    <td className='r'> {rupiah(m.diff)} </td>
                                    <td className='r'> {rupiah(m.closing)} </td>
                                </tr>

                                {open.has(m.period) && (m.sos || []).map((x) => {
                                    const k = `${m.period}/${x.so}`
                                    return (
                                        <Fragment key={k}>
                                            <tr style={{ fontWeight: 600 }}>
                                                <td style={{ paddingLeft: 28 }}>
                                                    <button className='table-toggle' type='button' aria-expanded={open.has(k)} onClick={() => toggle(k)}>
                                                        {open.has(k) ? '▾' : '▸'} {x.so || 'Tanpa kode SO'}
                                                    </button>
                                                </td>
                                                <td colSpan={2} />
                                                <td className='r'> {rupiah(x.total_in)} </td>
                                                <td className='r'> {rupiah(x.total_out)} </td>
                                                <td className='r'> {rupiah(x.diff)} </td>
                                                <td />
                                            </tr>
                                            {open.has(k) && (x.income || []).map((l, i) => <LineRow key={`i${i}`} l={l} indent={48} tail={2} />)}
                                            {open.has(k) && (x.expense || []).map((l, i) => <LineRow key={`o${i}`} l={l} out indent={48} tail={2} />)}
                                        </Fragment>
                                    )
                                })}
                            </Fragment>
                        ))}

                        <tr style= {{ fontWeight: 700 }}>
                            <td colSpan={3}> TOTAL </td>
                            <td className='r'> {rupiah(s.total_in)} </td>
                            <td className='r'> {rupiah(s.total_out)} </td>
                            <td className='r'> {rupiah(s.diff)} </td>
                            <td className='r'> {rupiah(result.closing)} </td>
                        </tr>
                    </tbody>
                </table>
            </div>
        </>
    )
}

export default function Reports({ kind }) {
    const meta = META[kind]
    const [form, setForm] = useState(() => initial(kind))
    const [last, setLast] = useState(cache[kind] || null)
    const [busy, setBusy] = useState(false)
    const [error, setError] = useState('')
    const set = (k, v) => setForm((f) => ({ ...f, [k]: v }))
    const res = last?.result

    async function generate(event) {
        event.preventDefault()
        setError('')
        if (!form.from || !form.to) {
            setError(' Isi tanggal mulai dan tanggal akhir');
            return
        }
        if (form.to < form.from) {
            setError('Tanggal akhir tidak boleh sebelum tanggal mulai');
            return
        }

        const opening = form.opening === ''  ? '0': String(form.opening)
        const body = kind === 'profit-loss' ? { from: form.from, to: form.to } : { from: form.from, to: form.to, opening_balance: opening}
        setBusy(true)

        try {
            const d = await json(`/reports/${kind}/generate`, { method: 'POST', body })
            cache[kind] = d
            setLast(d)
        } catch (e) { setError(e.message) } finally { setBusy(false) }
    }

    const exportAs = (fmt) => download(`/reports/${last.report_id}/export?format=${fmt}`, `${kind}_${last.report_id}.${fmt}`)
    .catch ((e) => setError(e.message))

    return (
        <>
            <h1> {meta.title} </h1>
            {/* Pindah laporan lewat sub menu di sidebar*/}

            <form className='c' onSubmit={generate} aria-label={`Parameter ${meta.label}`}>
                <div className='grid'>
                    <div>
                        <label htmlFor='report-from'>Tanggal Mulai</label>
                        <input id='report-from' name='from' type='date' value={form.from} onChange={(e) => set('from', e.target.value)} />
                    </div>
                    <div>
                        <label htmlFor='report-to'>Tanggal Akhir</label>
                        <input id='report-to' name='to' type='date' value={form.to} onChange={(e) => set('to', e.target.value)} />
                    </div>
                        {kind !== 'profit-loss' && (
                            <div>
                                <label htmlFor='report-opening'>Saldo awal (Rp)</label>
                                <input id='report-opening' name='opening_balance' type='number' step='0.01' value={form.opening} onChange={(e) => set('opening', e.target.value)} />
                            </div>
                        )}
                </div>

                <div className='row' style={{ justifyContent: 'flex-start', marginTop: 14 }}>
                    <button className='p' type='submit' disabled={busy}>
                        {busy ? 'Memperoses...' : `Generate ${meta.label}`}
                    </button>
                </div>

                <p className='mute'> {meta.help} </p>
                {kind !== 'profit-loss' && (
                    <p className='mute'>
                        Selisih per SO di tiap bulan bersifat parsial: pemasukan memakai Creation Date,
                        Pengeluaran memakai Order Deadline. Saldo awal hanya memengaruhi kolom Saldo, bukan Selisih
                    </p>
                )}
            </form>

            {error && <div className='err' role='alert'> {error} </div>}
            {!res && <div className='c mute'> Isi periode lalu tekan Generate. </div>}

            {res && (
                <>
                    <div className='row' style={{ gap: 12, alignItems: 'stretch' }}>
                        <Stat n ={rupiah(res.summary.total_in)} t='Total Pemasukan' />
                        <Stat n={rupiah(res.summary.total_out)} t='Total Pengeluaran' />
                        <Stat n={rupiah(res.summary.diff)} t='Selisih (Pemasukan - Pengeluaran)' />
                    </div>

                    {(res.warnings || []).length > 0 && (
                        <div className='warnbox' role='status'>
                            {(res.warnings || []).map((w, i) => <div key={i}>{w}</div> )}
                        </div>
                    )}

                    <div className='c'>
                        <div className='row'>
                            <div>
                                <h2>{res.title} </h2><span className='mute'> {res.label} </span>
                            </div>
                            <div className='row'>
                                <button className='o' type='button' onClick={() => exportAs('pdf')}>Unduh PDF</button>
                                <button className='o' type='button' onClick={() => exportAs('xlsx')}>Unduh Excel</button>
                            </div>
                        </div>

                        {res.type === 'profit-loss'
                        ? <ProfitLossTable result={res} />
                        : <MonthlyTable key={last.report_id} result={res} />}
                        {(res.notes || []).map((n, i) => <p key={i} className='mute' > {n}</p>)}
                    </div>
                </>
            )}
        </>
    )
}