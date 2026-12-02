import { createContext, useCallback, useContext, useEffect ,useState } from "react";
import {json, setToken, setOnUnauthorized} from "./api";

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
