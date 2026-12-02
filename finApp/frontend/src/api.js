const BASE = import.meta.env.VITE_API_BASE || 'http://localhost:8080/api/v1'

let token = localStorage.getItem('token') || ''
let onUnauthorized = () => {}

export const getToken = () => token

export function setToken(t) {
    token = t || ''
    if (token) localStorage.setItem('token', token)
        else localStorage.removeItem('token')
}

export const setOnUnauthorized = (fn) => {onUnauthorized = fn}

async function request(path, {method = 'GET', body, form} = {}) {
    const headers = {}

    if (token) headers.Authorization = `Bearer ${token}`
    let playload
    if (form) {
        playload = form //FormData: browser mengisi Content-Type + boundary sendiri
    } else if (body !== undefined) {
        headers['Content-Type'] = 'application/json'
        playload = JSON.stringify(body)
    }

    const res = await fetch(BASE + path, { method, headers, body: playload })
    if (res.status === 401 && token && path !== '/auth/login') {
        setToken('')
        onUnauthorized()
    }
    return res
}

async function errorMassage(res) {
    try {
        const d = await res.json()
        if (d && d.error) return d.error
    } catch { /*bukan JSON*/ }
    return `perminataan gagal (${res.status})`
}

export async function json(path, opts) {
    const res = await request(path, opts)
    if (!res.ok) throw new Error(await errorMassage(res))
    if (res.status === 204) return null
    return res.json()
}

//Endpoint export dan template butuh header Authorization, jadi tidak bisa memakai link biasa.
export async function download (path, fallbackName) {
    const res = await request(path)
    if (!res.ok) throw new Error(await errorMassage(res))
        const blob = await res.blob()
    const cd = res.headers.get('Content-Disposition') || ''
    const part = cd.split('filename=')[1]
    const name = part ? part.replaceAll('"', '').trim() : fallbackName
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = name
    document.body.appendChild(a)
    a.click()
    a.remove()
    URL.revokeObjectURL(url)
}

