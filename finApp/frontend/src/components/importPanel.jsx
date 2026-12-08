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
        setError('')
        setPreview(null)
        setFileName('')
        setDone(null)
        if (!file.name.toLowerCase().endsWith('.xlsx') || file.size > 10 * 1024 *1024) {
            setError('File harus berformat .xlsx dan berukuran maksimal 10 MB.')
            return
        }

        setBusy(true); setMode('append')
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
        <li key={n} className={step === n ? '' : 'mute'} aria-current={step === n ? 'step' : undefined}>
            {n}. {label}
        </li>
    )

    return (
        <section className='import-panel' aria-busy={busy}>
            <div className='row'>
                <h1 style = {{ margin: 0 }}> {title} </h1>
                <div className = 'row'>
                    <button className='o' type='button' disabled={busy} onClick={() => download(`/${module}/template`, `template_${module}.xlsx`).catch((e) => setError(e.message))}>
                        Download Template
                    </button>
                    <label className='btn p upload-label'>
                        {busy ? 'Memproses...' : uploadLabel}
                        <input className='visually-hidden' type='file' name='file' accept='.xlsx' aria-label={uploadLabel} onChange={pick} disabled={busy} />
                    </label>
                </div>
            </div>
            <div className='info'>{hint}</div>
            <ol className='c import-steps' aria-label='Progres import'>
                {st(1, 'Upload')}{st(2, 'Preview dan validasi')}{st(3, 'Konfirmasi import')}
            </ol>

            {error && <div className='err' role='alert'>{error}</div>}

            {done && (
                <div className='c' role='status'>
                    Import selesai ({MODE_LABEL[done.mode]}): {done.inserted} baris ditambahkan,
                    {' '}{done.updated} diperbarui, {done.skipped_duplicates} duplikat dilewati
                    {done.mode === 'replace' && `, ${done.deleted} baris lama dihapus`}.
                </div>
            )}

            {preview && (
                <div className = 'c'>
                    <div className = 'row'>
                        <h2> Preview import </h2>
                        <span className='mute'>
                            Batch #{preview.batch_id} · {fileName}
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
                            {preview.without_so} baris tidak punya kode SO. Baris tetap diimpor dan dihitung di laporan sebagai "Tanpa kode SO".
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
                        {t.matched ? 'Total di file sama dengan total baris valid dan baris yang ditolak.' : 'Ada baris yang terlewat atau tidak terbaca. Periksa file sebelum diimpor.'}
                    </p>
                    <h2 style= {{ marginTop: 16 }}> Isi file </h2>
                        <div className='scroll' tabIndex={0} role='region' aria-label={`Preview data ${title}`}>
                        <table>
                                <caption className='visually-hidden'>Preview impor {title}</caption>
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
                        <p className='mute'>Hanya 500 baris pertama yang ditampilkan. Seluruh baris tetap diproses saat impor.</p>
                    )}

                    {(errors.length > 0 || warnings.length > 0) && (
                        <>
                            <h2 style={{ marginTop: 16 }}>Error ({errors.length}) dan peringatan ({warnings.length})</h2>
                            <ul>{[...errors, ...warnings].map((m, i) => <li key={i}>{m}</li>)}</ul>
                            <p className='mute'>
                                Daftar dibatasi 20 baris per jenis oleh backend. Jumlah baris tidak valid yang sebenarnya ada di kartu di atas.
                            </p>
                        </>
                    )}

                    <fieldset className='mode-options'>
                        <legend>Mode Import</legend>
                        <label className='opt'>
                            <input type='radio' name='mode' checked={mode === 'append'} onChange={() => setMode('append')} />
                            <span>Tambahkan: {fresh} baris baru ditambahkan, {already} duplikat (Order Reference sama) dilewati.</span>
                        </label>
                        <label className='opt'>
                            <input type='radio' name='mode' checked={mode === 'upsert'} onChange={() => setMode('upsert')} />
                            <span>Perbarui: baris baru ditambahkan, baris yang ada diperbarui berdasarkan Order Reference.</span>
                        </label>
                        <label className='opt'>
                            <input type='radio' name='mode' disabled={role !== 'ADMIN'} checked={mode === 'replace'} onChange={() => setMode('replace')} />
                            <span>Ganti seluruh data: hapus semua data lama, lalu isi dengan file ini. {role !== 'ADMIN' && '(Khusus Admin)'}</span>
                        </label>
                    </fieldset>

                    {mode === 'replace' && (
                        <div className='warnbox'>
                            Semua data {module.toUpperCase()} yang ada akan dihapus. Laporan yang sudah dibuat tidak berubah (snapshot).
                        </div>
                    )}

                    <div className='row' style={{ justifyContent: 'flex-start', marginTop:16 }}>
                        <button className='p' type='button' onClick={commit} disabled={busy || preview.valid === 0}>
                            Konfirmasi Input
                        </button>
                        <button className='o' type='button' onClick={() => setPreview(null)} disabled={busy}>Batal</button>
                    </div>

                    {preview.valid === 0 && <p className='mute'> Tidak ada baris valid, tidak ada yang bisa diimpor.</p>}
                    </div>
                )}
        </section>
    )
}