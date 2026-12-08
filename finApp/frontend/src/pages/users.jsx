import { useCallback, useEffect, useState } from "react";
import { json } from '../api'
import { useAuth } from '../auth'
import Badge from '../components/Badge'

const EMPTY = { email: '', name: '', password: '', role: 'USER' }

export default function Users() {
    const { user: me } = useAuth()
    const [user, setUsers] = useState([])
    const [form, setForm] = useState(EMPTY)
    const [error, setError] = useState('')
    const [busy, setBusy] = useState(false)

    const load = useCallback(async () => {
        try {
            setUser((await json('/api/users')) || []) 
        }
        catch (e) {
            setError(e.message)
        }
    }, [])

    useEffect(() => {
        load()
    }, [load])

    const set = (k, v) => setForm((f) => ({ ...f, [k]: v }))

    async function create(e) {
        e.preventDefault()
        if (form.password.length < 8) {
            setError('Password minimal 8 karakter')
            return
        }
        setBusy(true); setError('')
        try {
            await json('/users', { method: 'POST', body: form })
            setForm(EMPTY)
            await load()
        } catch (err) {
            setError(err.message)
        } finally {
            setBusy(false)
        }
    }
    
    async function patch(id, body) {
        setError('')
        try {
            await json(`/users/${id}`, { method: 'PATCH', body })
            await load()
        } catch (err) {
            setError(err.message)
        }
    }

    function actions(u) {
        if (u.id === me.id) return <span className='mute'>akun Anda</span>
        if (u.role === 'ADMIN') {
            return <button className='o' onClick={() => patch(u.id, { role: 'USER' })}>Jadikan USER</button>
        }
        return (
            <div className='row' style={{ justifyContent: 'flex-start', gap: 8}}>
                <button className='o' onClick={() => patch(u.id, { role: 'ADMIN' })}>Jadikan ADMIN</button>
                <button className='o' onClick={() => patch(u.id, { is_active: !u.is_active })}>{u.is_active ? 'Nonaktifkan' : 'Aktifkan'}</button>
            </div>
        )
}

return (
    <>
        <h1>Kelola User</h1>
        {error && <div className='err'>{error}</div>}

        <form className='c' onSubmit={create}>
            <h2>Tambah User</h2>
            <div className='grid'>
            <div><label>Email</label>
            <input type='email' required value={form.email} onChange={(e) => set('email', e.target.value)} /></div>
            <div><label>Nama</label>
            <input value={form.name} onChange={(e) => set('name', e.target.value)} /></div>
            <div><label>Password (minimal 8 karakter)</label>
            <input type='password' required minLength={8} value={form.password} onChange={(e) => set('password', e.target.value)} /></div>
            <div><label>Role</label>
            <select value={form.role} onChange={(e) => set('role', e.target.value)}>
                <option value='USER'>USER</option>
                <option value='ADMIN'>ADMIN</option>
            </select></div>
            </div>
            <div style={{ marginTop: 14 }}>
            <button className='p' disabled={busy}>{busy ? 'Menyimpan...' : 'Tambah'}</button>
        </div>
        </form>

        <div className='c'>
            <div className='scroll'>
                <table>
                    <thead>
                        <tr>
                            <th>Email</th>
                            <th>Nama</th>
                            <th>Role</th>
                            <th>Status</th>
                            <th>Aksi</th>
                        </tr>
                    </thead>
                    <tbody>
                        {user.map((u) => (
                            <tr key={u.id}>
                                <td>{u.email}</td>
                                <td>{u.name}</td>
                                <td>{u.role}</td>
                                <td><Badge text={u.is_active ? 'Aktif' : 'Nonaktif'} /></td>
                                <td>{actions(u)}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </div>
    </>
)
}   