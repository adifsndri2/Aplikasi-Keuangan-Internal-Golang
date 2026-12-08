import { useCallback, useEffect, useRef, useState } from 'react'
import { json } from '../api'
import { useAuth } from '../auth'
import Badge from '../components/badge'

const EMPTY_CREATE = { email: '', name: '', password: '', role: 'USER' }

export default function Users() {
    const { user: me } = useAuth()
    const [users, setUsers] = useState([])
    const [form, setForm] = useState(EMPTY_CREATE)
    const [editForm, setEditForm] = useState(null)
    const [editingUser, setEditingUser] = useState(null)
    const [pendingDelete, setPendingDelete] = useState(null)
    const [error, setError] = useState('')
    const [deleteError, setDeleteError] = useState('')
    const [busy, setBusy] = useState(false)
    const [editBusy, setEditBusy] = useState(false)
    const [deleteBusy, setDeleteBusy] = useState(false)
    const deleteDialog = useRef(null)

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

    useEffect(() => {
        if (pendingDelete && deleteDialog.current && !deleteDialog.current.open) {
            deleteDialog.current.showModal()
        }
    }, [pendingDelete])

    const set = (key, value) => setForm((current) => ({ ...current, [key]: value }))
    const setEdit = (key, value) => setEditForm((current) => ({ ...current, [key]: value }))

    async function create(e) {
        e.preventDefault()
        setBusy(true)
        setError('')
        try {
            await json('/users', { method: 'POST', body: form })
            setForm(EMPTY_CREATE)
            await load()
        } catch (err) {
            setError(err.message)
        } finally {
            setBusy(false)
        }
    }

    function startEdit(user) {
        setEditingUser(user)
        setEditForm({
            name: user.name || '',
            email: user.email,
            password: '',
            role: user.role,
        })
        setError('')
    }

    async function saveEdit(e) {
        e.preventDefault()
        if (!editingUser || !editForm) return

        setEditBusy(true)
        setError('')
        const body = {
            name: editForm.name,
            email: editForm.email,
            role: editForm.role,
        }
        if (editForm.password) body.password = editForm.password

        try {
            await json(`/users/${editingUser.id}`, { method: 'PATCH', body })
            setEditingUser(null)
            setEditForm(null)
            await load()
        } catch (err) {
            setError(err.message)
        } finally {
            setEditBusy(false)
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

    async function deleteUser(e) {
        e.preventDefault()
        if (!pendingDelete) return

        setDeleteBusy(true)
        setDeleteError('')
        try {
            await json(`/users/${pendingDelete.id}`, { method: 'DELETE' })
            if (editingUser?.id === pendingDelete.id) {
                setEditingUser(null)
                setEditForm(null)
            }
            deleteDialog.current?.close()
            await load()
        } catch (err) {
            setDeleteError(err.message)
        } finally {
            setDeleteBusy(false)
        }
    }

    function closeDeleteDialog() {
        deleteDialog.current?.close()
        setPendingDelete(null)
        setDeleteError('')
    }

    function actions(user) {
        if (user.id === me?.id) return <span className='mute'>akun Anda</span>
        return (
            <div className='row' style={{ justifyContent: 'flex-start', gap: 8 }}>
                <button type='button' className='o' onClick={() => startEdit(user)}>
                    Edit
                </button>
                <button
                    type='button'
                    className='o danger-outline'
                    onClick={() => {
                        setPendingDelete(user)
                        setDeleteError('')
                    }}
                >
                    Hapus
                </button>
                {user.role === 'ADMIN' ? (
                    <button type='button' className='o' onClick={() => patch(user.id, { role: 'USER' })}>
                        Jadikan USER
                    </button>
                ) : (
                    <>
                        <button type='button' className='o' onClick={() => patch(user.id, { role: 'ADMIN' })}>
                            Jadikan ADMIN
                        </button>
                        <button type='button' className='o' onClick={() => patch(user.id, { is_active: !user.is_active })}>
                            {user.is_active ? 'Nonaktifkan' : 'Aktifkan'}
                        </button>
                    </>
                )}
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

            {editingUser && editForm && (
                <form className='c' onSubmit={saveEdit} aria-labelledby='edit-user-heading'>
                    <h2 id='edit-user-heading'>Edit User: {editingUser.email}</h2>
                    <div className='grid'>
                        <div>
                            <label htmlFor='edit-user-email'>Email</label>
                            <input
                                id='edit-user-email'
                                name='email'
                                type='email'
                                autoComplete='email'
                                required
                                maxLength={120}
                                value={editForm.email}
                                onChange={(e) => setEdit('email', e.target.value)}
                            />
                        </div>
                        <div>
                            <label htmlFor='edit-user-name'>Nama</label>
                            <input
                                id='edit-user-name'
                                name='name'
                                autoComplete='name'
                                maxLength={100}
                                value={editForm.name}
                                onChange={(e) => setEdit('name', e.target.value)}
                            />
                        </div>
                        <div>
                            <label htmlFor='edit-user-password'>Password baru (opsional)</label>
                            <input
                                id='edit-user-password'
                                name='password'
                                type='password'
                                autoComplete='new-password'
                                minLength={8}
                                aria-describedby='edit-user-password-hint'
                                value={editForm.password}
                                onChange={(e) => setEdit('password', e.target.value)}
                            />
                            <small id='edit-user-password-hint'>Kosongkan jika password tidak ingin diubah.</small>
                        </div>
                        <div>
                            <label htmlFor='edit-user-role'>Role</label>
                            <select
                                id='edit-user-role'
                                name='role'
                                value={editForm.role}
                                onChange={(e) => setEdit('role', e.target.value)}
                            >
                                <option value='USER'>USER</option>
                                <option value='ADMIN'>ADMIN</option>
                            </select>
                        </div>
                    </div>
                    <div className='row' style={{ marginTop: 14 }}>
                        <button type='submit' className='p' disabled={editBusy}>
                            {editBusy ? 'Menyimpan...' : 'Simpan perubahan'}
                        </button>
                        <button
                            type='button'
                            className='o'
                            onClick={() => {
                                setEditingUser(null)
                                setEditForm(null)
                            }}
                        >
                            Batal
                        </button>
                    </div>
                </form>
            )}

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

            <dialog
                ref={deleteDialog}
                className='user-delete-dialog'
                aria-labelledby='delete-user-heading'
                aria-describedby='delete-user-description'
                onClose={() => {
                    setPendingDelete(null)
                    setDeleteError('')
                }}
            >
                <form className='c' onSubmit={deleteUser}>
                    <h2 id='delete-user-heading'>Hapus user secara permanen?</h2>
                    <p id='delete-user-description'>
                        Akun {pendingDelete?.email} akan dihapus. Data transaksi dan laporan yang sudah ada tetap tersimpan.
                    </p>
                    {deleteError && <div className='err' role='alert'>{deleteError}</div>}
                    <div className='row'>
                        <button type='button' className='o' autoFocus disabled={deleteBusy} onClick={closeDeleteDialog}>
                            Batal
                        </button>
                        <button type='submit' className='danger' disabled={deleteBusy}>
                            {deleteBusy ? 'Menghapus...' : 'Hapus permanen'}
                        </button>
                    </div>
                </form>
            </dialog>
        </>
    )
}
