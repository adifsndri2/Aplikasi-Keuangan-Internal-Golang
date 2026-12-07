import { useState } from "react";
import { useAuth } from "../auth";
import { Navigate, useNavigate } from "react-router-dom";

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
            <form className='c' onSubmit={submit}>    
                <h1>Sistem Keuangan</h1> 
                {error && <div className='err'>{error}</div>} 
                <label>Email</label> 
                <input type='email' value={email} required autoFocus onChange={(e) => setEmail(e.target.value)} />
                <label>Password</label> 
                <input type='password' value={password} required onChange={(e) => setPassword(e.target.value)} /> 
                <button className='p' style={{ marginTop: 16, width: '100%', justifyContent: 'center' }} disabled={busy}> {busy ? 'Masuk...' : 'Masuk'} 
                </button> 
            </form> 
        </div> 
    ) 
}
        


