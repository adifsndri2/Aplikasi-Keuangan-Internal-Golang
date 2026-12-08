import { useEffect, useState }  from 'react'
import { json } from '../api'
import ImportPanel from '../components/importPanel'

const LIMIT = 25

export default function TransactionPage ({ module, title, uploadLabel, flow, hint, columns, filters}) {
    const blank = Object.fromEntries(filters.map((f) => [f.name, '']))
    const [draft, setDraft] = useState(blank) //pengisian form
    const[applied, setApplied] = useState(blank) //filter yang diterapkan
    const [page, setPage] = useState(1)
    const [data, setData] = useState({ items: [], total: 0 })
    const [tick, setTick] = useState(0)
    const [loading, setLoading] = useState(false)
    const [error, setError] = useState('')

    useEffect(() => {
        let off = false
        setLoading(true)
        const qs = new URLSearchParams({ page, per_page: LIMIT })
        for (const [k, v] of Object.entries(applied)) {
            const t = v.trim()
            if (t) qs.set(k, t)
        }
        json(`/${module}?${qs}`)
            .then((d) => {if (!off) {  setData({  items: d.items || [], total: d.total }); setError('') } })
                .catch((e) => {if (!off) setError(e.message) })
                .finally(() => {if (!off) setLoading(false) })
            return () => { off = true }
    }, [module, page, applied, tick])

    const pages = Math.max(1, Math.ceil(data.total / LIMIT))
    const from = data.total === 0 ? 0 : (page - 1) * LIMIT + 1
    const to = Math.min(page * LIMIT, data.total)
    const set = (k, v) => setDraft((d) => ({ ...d,[k]: v }))

    function renderFilter(f) {
        return (
            <div key={f.name}>
                <label htmlFor={`${module}-${f.name}`}>{f.label}</label>
                {f.options ? (
                    <select id={`${module}-${f.name}`} name={f.name} value={draft[f.name]} onChange={(e) => set(f.name, e.target.value)}>
                        <option value=''>Semua</option>
                        {f.options.map((o) => <option key={o} value={o}>{o}</option>)}
                    </select>
                ) : (
                    <input
                        id={`${module}-${f.name}`}
                        name={f.name}
                        type={f.type || 'text'}
                        placeholder={f.placeholder}
                        min={f.type === 'date' && f.name === 'end_date' ? draft.start_date : undefined}
                        max={f.type === 'date' && f.name === 'start_date' ? draft.end_date : undefined}
                        value={draft[f.name]}
                        onChange={(e) => set(f.name, e.target.value)}
                    />
                )}
            </div>
        )
    }

    function search(e) {
        e.preventDefault()
        if (draft.start_date && draft.end_date && draft.start_date > draft.end_date) {
            setError('Tanggal mulai tidak boleh setelah tanggal akhir')
            return
        }
        setError('')
        setPage(1)
        setApplied({...draft})
    }

    function reset() {
        setDraft(blank); setApplied(blank); setPage(1); setError('')
    }

    return (
        <>
            <ImportPanel module={module} title={title} uploadLabel={uploadLabel} flow={flow} hint={hint} columns={columns.filter((c) => !c.listOnly)} onCommitted={() => {setPage(1); setTick((n) => n + 1) }} />

            <div className='c'>
                <h2>List Data ({data.total})</h2>
                <search aria-label={`Filter ${title}`}>
                    <form onSubmit={search} aria-label={`Filter data ${title}`}>
                        <div className='grid'>
                            {filters.map(renderFilter)}
                        </div>
                        <div className='row' style={{ justifyContent: 'flex-start', marginTop: 12 }}>
                            <button className='p' type='submit'>Terapkan Filter</button>
                            <button type='button' className='o' onClick={reset}>Reset</button>
                        </div>
                    </form>
                </search>

                {error && <div className='err' role='alert'>{error}</div>}

                <div className='scroll' style={{ marginTop: 12 }} tabIndex={0} role='region' aria-label={`Tabel data ${title}`}>
                    <table>
                        <caption className='visually-hidden'>Daftar data {title}</caption>
                        <thead>
                            <tr>
                                {columns.map((c) => <th key={c.key} scope='col' className={c.right ? 'r' : ''}>{c.label}</th>)}
                            </tr>
                        </thead>
                        <tbody>
                            {data.items.map((row) => (
                                <tr key={row.id}>
                                    {columns.map((c) => (
                                        <td key={c.key} className={c.right ? 'r' : ''}>
                                            {c.render ? c.render(row[c.key]) : row[c.key]}
                                        </td>
                                    ))}
                                </tr>
                            ))}
                            {!loading && data.items.length === 0 && (
                                <tr><td colSpan={columns.length} className='mute'>Tidak ada data.</td></tr>
                            )}
                        </tbody>
                    </table>
                </div>

                <div className='row' style={{ marginTop: 12 }}>
                    <span className='mute' role='status' aria-live='polite'>
                        {loading ? 'Memuat...' : `menampilkan ${from} sampai ${to} dari ${data.total} (halaman ${page} dari ${pages})`}
                    </span>
                    <div className='row'>
                        <button className='o' type='button' disabled={page <= 1} onClick={() => setPage(page - 1)}>
                            Sebelumnya
                        </button>

                        <button className='o' type='button' disabled={page >= pages} onClick={() => setPage(page + 1)}>
                            Berikutnya
                        </button>
                    </div>
                </div>
            </div>
        </>

    )
}