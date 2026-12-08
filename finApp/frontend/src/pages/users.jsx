import { useCallback, useEffect, useState } from 'react'
import { json } from '../api'
import { useAuth } from '../auth'
import Badge from '../components/badge'

const EMPTY = { email: '', name: '', password: '', role: 'USER' }

export default function Users() {
    const { user: me } = useAuth()
    const [users, setUsers] = useState([])
    const [form, setForm] = useState(EMPTY)
    const [error, setError] = useState('')
    const [busy, setBusy] = useState(false)

    const load = useCallback(async () => {
        try {
            setUsers(await json('/users'))
            setError('')
        } catch (e) {
            setError(e.message)
        }
    }, [])

    useEffect(() => {
        load()
    }, [load])

    const set = (key, value) => setForm((current) => ({ ...current, [key]: value }))

    async function create(e) {
        e.preventDefault()
        if (form.password.length < 8) {
            setError('Password minimal 8 karakter')
            return
        }

        setBusy(true)
        setError('')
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

    function actions(user) {
        if (user.id === me?.id) return <span className='mute'>akun Anda</span>
        if (user.role === 'ADMIN') {
            return (
                <button type='button' className='o' onClick={() => patch(user.id, { role: 'USER' })}>
                    Jadikan USER
                </button>
            )
        }
        return (
            <div className='row' style={{ justifyContent: 'flex-start', gap: 8 }}>
                <button type='button' className='o' onClick={() => patch(user.id, { role: 'ADMIN' })}>
                    Jadikan ADMIN
                </button>
                <button type='button' className='o' onClick={() => patch(user.id, { is_active: !user.is_active })}>
                    {user.is_active ? 'Nonaktifkan' : 'Aktifkan'}
                </button>
            </div>
        )
    }

    return (
        <>
            <h1>Kelola User</h1>
            {error && <div className='err' role='alert'>{error}</div>}

            <form className='c' onSubmit={create} aria-labelledby='add-user-heading'>
                <h2 id='add-user-heading'>Tambah User</h2>
                <div className='grid'>
                    <div>
                        <label htmlFor='user-email'>Email</label>
                        <input
                            id='user-email'
                            name='email'
                            type='email'
                            autoComplete='email'
                            required
                            value={form.email}
                            onChange={(e) => set('email', e.target.value)}
                        />
                    </div>
                    <div>
                        <label htmlFor='user-name'>Nama</label>
                        <input
                            id='user-name'
                            name='name'
                            autoComplete='name'
                            value={form.name}
                            onChange={(e) => set('name', e.target.value)}
                        />
                    </div>
                    <div>
                        <label htmlFor='user-password'>Password (minimal 8 karakter)</label>
                        <input
                            id='user-password'
                            name='password'
                            type='password'
                            autoComplete='new-password'
                            required
                            minLength={8}
                            value={form.password}
                            onChange={(e) => set('password', e.target.value)}
                        />
                    </div>
                    <div>
                        <label htmlFor='user-role'>Role</label>
                        <select
                            id='user-role'
                            name='role'
                            value={form.role}
                            onChange={(e) => set('role', e.target.value)}
                        >
                            <option value='USER'>USER</option>
                            <option value='ADMIN'>ADMIN</option>
                        </select>
                    </div>
                </div>
                <div style={{ marginTop: 14 }}>
                    <button type='submit' className='p' disabled={busy}>
                        {busy ? 'Menyimpan...' : 'Tambah'}
                    </button>
                </div>
            </form>

            <div className='c'>
                <div className='scroll'>
                    <table>
                        <caption>Daftar pengguna</caption>
                        <thead>
                            <tr>
                                <th scope='col'>Email</th>
                                <th scope='col'>Nama</th>
                                <th scope='col'>Role</th>
                                <th scope='col'>Status</th>
                                <th scope='col'>Aksi</th>
                            </tr>
                        </thead>
                        <tbody>
                            {users.map((user) => (
                                <tr key={user.id}>
                                    <td>{user.email}</td>
                                    <td>{user.name}</td>
                                    <td>{user.role}</td>
                                    <td><Badge text={user.is_active ? 'Aktif' : 'Nonaktif'} /></td>
                                    <td>{actions(user)}</td>
                                </tr>
                            ))}
                            {users.length === 0 && (
                                <tr>
                                    <td colSpan={5}>Belum ada pengguna.</td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </div>
        </>
    )
}
