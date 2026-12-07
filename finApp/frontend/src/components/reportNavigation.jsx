import { NavLink } from 'react-router-dom'

export const reportLinks = [
    { to: '/reports/forecasting', label: 'Laporan Forecasting' },
    { to: '/reports/profit-loss', label: 'Laporan Laba Rugi' },
    { to: '/reports/cashflow', label: 'Laporan Arus Kas' },
]

export default function ReportNavigation() {
    return (
        <div className="report-menu">
            <h2>FINANCIAL REPORT</h2>
            <ul>
                {reportLinks.map(({ to, label }) => (
                    <li key={to}>
                        <NavLink to={to} end>{label}</NavLink>
                    </li>
                ))}
            </ul>
        </div>
    )
}
