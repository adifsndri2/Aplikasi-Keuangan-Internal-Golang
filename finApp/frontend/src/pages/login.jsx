import { useState } from "react";
import { useAuth } from "../auth";
import { Navigate } from "react-router-dom";

export default function Login() {
    const { user, login } = useAuth()
    const [email, setEmail] = useState('')
    const [password, setPassword] = useState('')
    const [error, setError] = useState('')
    const [busy, setBusy] = useState(false)

    if (user) return <Navigate to = '/' replace />

    async function submit(e) {
        e.preventDefault()
        setBusy(true); setError('')
        try { await login(email, password) }
        catch(err) { setError(err.message) }
        finally { setBusy(false) }
    }

    return (
        <div className='login'> 
            <form className='c' onSubmit={submit} aria-labelledby='login-title'>
                <h1 id='login-title'>Sistem Keuangan</h1>
                {error && <div className='err' role='alert'>{error}</div>}
                <label htmlFor='login-email'>Email</label>
                <input id='login-email' name='email' type='email' autoComplete='username' spellCheck={false} value={email} required autoFocus onChange={(e) => setEmail(e.target.value)} />
                <label htmlFor='login-password'>Password</label>
                <input id='login-password' name='password' type='password' autoComplete='current-password' value={password} required onChange={(e) => setPassword(e.target.value)} />
                <button className='p' type='submit' style={{ marginTop: 16, width: '100%', justifyContent: 'center' }} disabled={busy}> {busy ? 'Masuk...' : 'Masuk'}
                </button> 
            </form> 
        </div> 
    ) 
}
        


