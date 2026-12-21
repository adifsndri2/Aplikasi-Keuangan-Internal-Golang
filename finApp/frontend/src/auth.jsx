import { createContext, useCallback, useContext, useEffect ,useState } from "react";
import { Navigate } from "react-router-dom";
import {getToken, json, setToken, setOnUnauthorized} from "./api";

const Ctx = createContext(null)

export function AuthProvider({children}) {
    const [user, setUser] = useState(null)
    const [ready, setReady] = useState(false)

    const logout = useCallback(() => { setToken(''); setUser(null)}, [])
    useEffect (() => { setOnUnauthorized(() => setUser(null)) })

    useEffect(() => {
        if (!getToken()) {setReady(true); return }
        json('/me')
        .then(setUser)
        .catch(() => setToken(''))
        .finally(() => setReady(true))
    }, [])

    async function login(email, password) {
        const d = await json('/auth/login', {method:'POST', body:{email, password} })
        setToken(d.token)
        setUser(d.user)
    }
    return (
        <Ctx.Provider value = {{ user, role: user?.role, ready, login, logout }}>
            {children}
        </Ctx.Provider>
    )
}
export const useAuth = () => useContext(Ctx)

export const ROLE_LABELS = {
    ADMIN: 'Admin',
    PURCHASING: 'Purchasing',
    ACCOUNTING: 'Accounting',
}

export function Protected({ children, admin = false, roles }) {
    const { user, role, ready } = useAuth()

    if (!ready) return <div className="empty" role="status">Memeriksa sesi...</div>
    if (!user) return <Navigate to="/login" replace />
    if (admin && role !== "ADMIN") return <Navigate to="/dashboard" replace />
    if (roles && !roles.includes(role)) return <Navigate to="/dashboard" replace />
    return children
}
