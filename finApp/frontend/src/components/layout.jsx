import { NavLink, Outlet } from 'react-router-dom'
import { useAuth } from '../auth'

export default function Layout() {
    const { user, role, logout } = useAuth()
    const cls = ({ isActive }) => `nav${isActive ? ' active' : ''}`
    const sub = ({ isActive }) => `nav sub${isActive ? ' active' : ''}`

    return (
        <div className="shell">
            <aside>
                <div className="brand">Financial Management</div>
                <NavLink to="/dashboard" className={cls}>Dashboard</NavLink>
                <NavLink to="/ap" className={cls}>Account Payable</NavLink>
                <NavLink to="/ar" className={cls}>Account Receivable</NavLink>

                <div className="navlabel">Financial Report</div>
                <NavLink to="/laporan/forecast" className={sub}>Laporan Forecasting</NavLink>
                <NavLink to="/laporan/profit-loss" className={sub}>Laporan Laba Rugi</NavLink>
                <NavLink to="/laporan/cashflow" className={sub}>Laporan Arus Kas</NavLink>

                <NavLink to="/password" className={cls}>Ganti Password</NavLink>
                {role === 'ADMIN' && <NavLink to="/user" className={cls}>Kelola User</NavLink>}

                <div className="who">
                    <div>{user?.name || user?.email}</div>
                    <div className="mute">Login sebagai {role === 'ADMIN' ? 'Admin' : 'User'}</div>
                    <button className="o" style={{ marginTop: 8, width: '100%' }} onClick={logout}>Keluar</button>
                </div>
            </aside>
            <main className="main"><Outlet /></main>
        </div>
    )
}