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
                .catch((e) => {if (!off) setError(e.messege) })
                .finally(() => {if (!off) setLoading(false) })
            return () => { off = true }
    }, [module, page, applied, tick])

    const pages = Math.max(1, Math.ceil(data.total / LIMIT))
    const from = data.total === 0 ? 0 : (page - 1) * LIMIT + 1
    const to = Math.min(page * LIMIT, data.total)
    const set = (k, v) => setDraft((d) => ({ ...d,[k]: v }))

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
                <h2> List Data ({data.total}) </h2>
                <form onSubmit={search}>
                    <div className='grid'>
                        {filters.map((f) => (
                            <div keys={f.name}>
                                <label> {f.label} </label>
                                {f.options ? (
                                    <select value={draft[f.name]} onChange={(e) => set(f.name, e.target.value)}>
                                        <option value=''> Semua </option>
                                        {f.options.map((o) => <option key={o} value={o}>{o}</option> )}
                                    </select>
                                ) : (
                                    <input type={f.type || 'text'} value={draft[f.name]}
                                    onChange={(e) => set(f.name, e.target.value)} />
                                )}
                            </div>
                        ))}
                    </div>
                    <div className='row' style={{ justifyContent: 'flex-start', marginTop: 12 }}>
                        <button className='p'> Cari </button>
                        <button type='button' className='o' onClick={reset}> Reset </button>
                    </div>
                </form>

                {error && <div className='err'>{error}</div>}

                <div className='scroll' style={{ marginTop: 12 }}>
                    <table>
                        <thead>
                            <tr> 
                                {columns.map((c) => <th key={c.key} className={c.right ? 'r' : ''}> {c.label} </th>)} </tr>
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
                                <tr> <td colSpan={columns.length} className='mute'> Tidak ada data. </td> </tr>
                            )}
                        </tbody>
                    </table>
                </div>

                <div className='row' style={{ marginTop: 12 }}>
                    <span className='mute'>
                        {loading ? 'Memuat...' : `menampilkan ${from} sampai ${to} dari ${data.total} (halaman ${page} dari ${pages})`}
                    </span>
                    <div className='row'>
                        <button className='o' disabld={page <= 1} onClick={() => setPage(page - 1)}> 
                            Sebelumnya
                        </button>

                        <button className='o' disabled={page >= pages} onClick={() => setPage(page + 1)}>
                            Berikutnya
                        </button>
                    </div>
                </div>
            </div>
        </>

    )
}