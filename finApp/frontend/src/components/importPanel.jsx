import { useState } from "react";
import { json, download } from "../api";
import { useAuth } from "../auth";
import { rupiah } from "../format";
import Badge from "./badge";
import Stat from "./Stat";

const MODE_LABEL = { append: 'Tambahkan', upsert: 'Perbarui', replace: 'Ganti seluruh data' }

export default function ImportPanel ({ module, title, uploadLabel, flow, hint, columns, onCommitted }) {
    const {role} = useAuth()
    const [preview, setPreview] = useState(null)
    const [fileName, setFileName] = useState('')
    const [mode, setMode] = useState('')
    const [done, setDone] = useState(null)
    const [error, setError] = useState('')
    const [busy, setBusy] = useState(false)


    async function pick(e) {
        const file = e.target.files[0]
        e.target.value = '' //mengizinkan file yang sama
        if (!file) return
        if (!file.name.toLowerCase().endsWith('.xlsx') || file.size > 10 * 1024 *1024) {
            setError(' File harus .xlsx, maksimal 10MB')
            return
        }

        setBusy(true); setError(''); setDone(null); setMode('append')
        try {
            const form = new FormData()
            form.append('file', file)
            setPreview(await json(`/${module}/import/preview`, {method: 'POST', form }))
            setFileName (file.name)
        } catch (err) {
            setPreview(null)
            setError(err.message)
        } finally{ setBusy(false) }
    }

    async function commit() {
        if (mode === 'replace' && !window.confirm('Apakah anda yakin ingin mengganti semua data yang ada di database dengan data baru?')) return

        setBusy(true); setError('')
        try {
            setDone(await json (`/${module}/import/commit`, {method: 'POST', body: { batch_id: preview.batch_id, mode},
            }))
            setPreview(null)
            onCommitted()
        } catch (err) { setError(err.message) } finally { setBusy(false) }
    }

    const t = preview?.totals
    const rows = preview?.rows || []
    const errors = preview?.errors || []
    const warnings = preview?.warnings || []
    const already = preview?.already_in_db || 0
    const fresh = preview ? preview.valid - already : 0
    const step = preview ? 2 : done ? 3 : 1
    const st = (n, label) => (
        <span key={n} className={step === n ? '' : 'mute'} style={{ fontWeight: step === n ? 600 : 400 }}> {n}. {label} </span>
    )

    return (
        <>
            <div className='row'>
                <h1 style = {{ margin: 0 }}> {title} </h1>
                <div className = 'row'>
                    <button className = 'o' onClick = {() => download(`/${module}/template`, `template_${module}.xlsx`).catch((e) => setError(e.message))}> Download Template 
                    </button>
                    <label className = 'btn p' style = {{ margin: 0, color: '#fff', fonstSize:14 }}>
                        {busy ? 'Memproses...' : uploadLabel}
                        <input type = 'file' accept='.xlsx' hidden onChange={pick} disabled={busy} />
                    </label>
                </div>
            </div>
            <div className ='info'> {hint} </div>
            <div className='c row' style={{ justifyContent: 'flex-start', gap:24, fontSize: 13}}>
                {[st(1, 'Upload'), st(2, 'Preview dan validasi'), st(3, 'Konfirmasi import')]}
            </div>

            {error && <div className = 'err'> {error} </div>}

            {done && (
                <div className = 'c'> Import selesai (mode{MODE_LABEL[done.mode]}) : {done.inserted}
                barus baru, {' '}

                {done.updated} diperbarui, {done.skipped_duplicates} duplikat dilewati

                {done.mode === 'replace' && `, ${done.deleted} baris lama dihapus`}.
                </div>
            )}

            {preview && (
                <div className = 'c'>
                    <div className = 'row'>
                        <h2> Preview import </h2>
                        <span className = 'mute'> 
                            Batch #{preview.batch_id} 
                        </span>
                    </div>
                    <div className = 'row' style = {{  gap:12, alignItems: 'stretch' }}>
                        <Stat n={preview.valid} t="Baris valid" />
                        <Stat n={preview.invalid} t="Baris tidak valid (ditolak)" />
                        <Stat n={already} t='Sudah ada di database' />
                        <Stat n={preview.without_so} t='Tanpa kode SO' />
                    </div>
                    {preview.without_so > 0 && (
                        <div className='warnbox'>
                            {preview.without_so} barus tidak punya kode SO, Baris tetap bisa diimport, tetapi tidak dihitung di laporan.
                            </div>
                    )}

                    <h2 style = {{ marginTop: 16 }}>Pencocokan total {flow} </h2>
                    <div className='row' style={{ gap:12, alignItems: 'stretch' }}>
                        <Stat n={rupiah(t.file)} t={`Total ${flow} di file`} />
                        <Stat n={rupiah(t.valid)} t={`Total baris valid`} />
                        <Stat n={rupiah(t.rejected)} t={`Total baris tidak valid`} />
                        <div className='stat' style={{ display: 'flex', alignItems: 'center' }}>
                            <span className={`badge ${t.matched ? 'ok' : 'bad'}`}>
                                {t.matched ? 'Cocok' : 'Tidak cocok'}
                            </span>
                        </div>
                    </div>

                    <p className={t.matched ? 'mute' : 'err'}>
                        {t.matched ? 'Total di file sama dengan total baris valid ditambah baris di toalk.' : 'Ada baris yang terlewat atau tidak terbaca. Periksa file sebelum diimport.'}
                    </p>
                    <h2 style= {{ marginTop: 16 }}> Isi file </h2>
                    <div className ='scroll'>
                        <table>
                            <thead>
                                <tr>
                                    <th>Baris</th>
                                    {columns.map((c) => <th key={c.key} className={c.right ? 'r' : ''}>{c.label}</th>)}
                                    <th>Validasi</th>
                                    <th>Keterangan</th>
                                </tr>
                            </thead>

                            <tbody>
                                {rows.map((r) => (
                                    <tr key={r.line}>
                                        <td>{r.line}</td>
                                        {columns.map((c) => (
                                            <td key={c.key} className={c.right ? 'r' : ''}>
                                                {c.render ? c.render(r[c.key]) : r[c.key]}
                                            </td>
                                        ))}
                                        <td><Badge text={r.status} /></td>
                                        <td>{r.note}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>

                    {preview.rows_truncated && (
                        <p className='mute'> Hanya 500 barus pertama yang ditampilkan. Seluruh barus tetap di proses saat import </p>
                    )}

                    {(errors.length > 0 || warnings.length > 0) && (
                        <>
                            <h2 style={{ marginTop:16 }}> Error ({errors.length }) dan Warning ({warnings.length}) </h2>
                            <ul> {[...errors, ...warnings].map((m, i) => <li key={i}>{m} </li> )} </ul>

                            <p className='mute'>
                                Daftar dibatasi 20 barus per jenis oleh backend. Jumlah baris invalid yang sebenarnya ada di kartu di atas.
                            </p>
                        </>
                    )}

                    <h2 style={{ marginTop: 16 }}> Mode Import </h2>
                    <label className='opt'>
                        <input type='radio' name='mode' checked={mode === 'append'} onChange={() => setMode('append')} />
                        <span> Tambahkan : {fresh} baris baru ditambah, {already} duplikat (Order Refrence sama) dilewati </span>
                    </label>
                    <label className='opt'> 
                        <input type='radio' name='mode' checked={mode === 'upsert'} onChange={() => setMode('upsert')} />
                        <span> Perbarui : {fresh} baris bari ditambah, {already} baris yang sudah ada diperbarui berdasarkan Order Referance. </span>
                    </label>
                    <label className='opt'>
                        <input type='radio' name='mode' disabled={role !== 'ADMIN'} checked={mode === 'replace'} onChange={() => setMode('replace')} />
                        <span> Ganti seluruh data : hapus semua data lama, lalu isi dengan file ini. {role !== 'ADMIN' && ' (Khusus Admin)'} 
                        </span>
                    </label>

                    {mode === 'replace' && (
                        <div className='warnbox'>
                            Semua data {module.toUpperCase()} yang ada akan dihapus. Laporan yang sudah dibuat tidak berubah (snapshot).
                        </div>
                    )}

                    <div className='row' style={{ justifyContent: 'flex-start', marginTop:16 }}>
                        <button className='p' onClick={commit} disabled={busy || preview.valid === 0}>
                            Konfirmasi Input
                        </button>
                        <button className='o' onClick={() => setPreview(null)} disabled={busy}> Batal</button>
                    </div>

                    {preview.valid === 0 && <p className='mute'> Tidak ada baris valid, tidak ada yang bisa diimpor.</p>}
                    </div>
                )}
        </>
    )
}