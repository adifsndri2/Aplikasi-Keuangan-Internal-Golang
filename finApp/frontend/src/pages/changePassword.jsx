import { useState } from 'react'
import { json } from '../api'

export default function ChangePassword() {
    const [currentPassword, setCurrentPassword] = useState('')
    const [newPassword, setNewPassword] = useState('')
    const [confirmPassword, setConfirmPassword] = useState('')
    const [error, setError] = useState('')
    const [status, setStatus] = useState('')
    const [busy, setBusy] = useState(false)

    async function submit(event) {
        event.preventDefault()
        setError('')
        setStatus('')

        if (newPassword !== confirmPassword) {
            setError('Konfirmasi password baru tidak cocok.')
            return
        }

        setBusy(true)
        try {
            await json('/me/password', {
                method: 'PATCH',
                body: { current_password: currentPassword, new_password: newPassword },
            })
            setCurrentPassword('')
            setNewPassword('')
            setConfirmPassword('')
            setStatus('Password berhasil diperbarui.')
        } catch (err) {
            setError(err.message)
        } finally {
            setBusy(false)
        }
    }

    return (
        <form className="c password-form" onSubmit={submit} aria-labelledby="password-title">
            <h1 id="password-title">Ganti Password</h1>
            <p className="mute">Masukkan password saat ini, lalu tentukan password baru minimal 8 karakter.</p>

            {error && <p className="err" role="alert">{error}</p>}
            {status && <p className="success" role="status">{status}</p>}

            <div className="password-field">
                <label htmlFor="current-password">Password saat ini</label>
                <input
                    id="current-password"
                    name="current_password"
                    type="password"
                    autoComplete="current-password"
                    required
                    value={currentPassword}
                    onChange={(event) => setCurrentPassword(event.target.value)}
                />
            </div>

            <div className="password-field">
                <label htmlFor="new-password">Password baru</label>
                <input
                    id="new-password"
                    name="new_password"
                    type="password"
                    autoComplete="new-password"
                    minLength={8}
                    maxLength={72}
                    aria-describedby="new-password-hint"
                    required
                    value={newPassword}
                    onChange={(event) => setNewPassword(event.target.value)}
                />
                <p id="new-password-hint" className="mute">Minimal 8 karakter, maksimal 72 byte.</p>
            </div>

            <div className="password-field">
                <label htmlFor="confirm-password">Konfirmasi password baru</label>
                <input
                    id="confirm-password"
                    name="confirm_password"
                    type="password"
                    autoComplete="new-password"
                    required
                    value={confirmPassword}
                    onChange={(event) => setConfirmPassword(event.target.value)}
                />
            </div>

            <button className="p" type="submit" disabled={busy}>
                {busy ? 'Menyimpan...' : 'Simpan Password Baru'}
            </button>
        </form>
    )
}
