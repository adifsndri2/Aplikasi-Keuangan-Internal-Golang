import { NavLink, Outlet } from 'react-router-dom'
import { ROLE_LABELS, useAuth } from '../auth'

export default function Layout() {
    const { user, role, logout } = useAuth()
    const cls = ({ isActive }) => `nav${isActive ? ' active' : ''}`
    const sub = ({ isActive }) => `nav sub${isActive ? ' active' : ''}`
    const isAdmin = role === 'ADMIN'
    const canAP = isAdmin || role === 'PURCHASING'
    const canAR = isAdmin || role === 'ACCOUNTING'
    const canForecast = isAdmin || role === 'PURCHASING' || role === 'ACCOUNTING'

    return (
        <>
            <a className="skip-link" href="#main-content">Lewati ke konten utama</a>
            <div className="shell">
                <aside>
                    <div className="brand">Financial Management</div>
                    <nav className="primary-nav" aria-label="Navigasi utama">
                        <NavLink to="/dashboard" className={cls}>Dashboard</NavLink>
                        {canAP && <NavLink to="/ap" className={cls}>Account Payable</NavLink>}
                        {canAR && <NavLink to="/ar" className={cls}>Account Receivable</NavLink>}

                        {canForecast && (
                            <>
                                <div className="navlabel">Financial Report</div>
                                <NavLink to="/laporan/forecast" className={sub}>Laporan Forecasting</NavLink>
                                {isAdmin && (
                                    <>
                                        <NavLink to="/laporan/profit-loss" className={sub}>Laporan Laba Rugi</NavLink>
                                        <NavLink to="/laporan/cashflow" className={sub}>Laporan Arus Kas</NavLink>
                                    </>
                                )}
                            </>
                        )}

                        {isAdmin && (
                            <>
                                <div className="navlabel">Admin</div>
                                <NavLink to="/user" className={cls}>Kelola User</NavLink>
                            </>
                        )}
                    </nav>

                    <div className="who">
                        <div>{user?.name || user?.email}</div>
                        <div className="mute">Login sebagai {ROLE_LABELS[role] || role}</div>
                        <button className="o" type="button" onClick={logout}>Keluar</button>
                    </div>
                </aside>
                <main className="main" id="main-content" tabIndex={-1}><Outlet /></main>
            </div>
        </>
    )
}