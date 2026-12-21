import { Link } from 'react-router-dom'
import { useAuth } from '../auth'

export default function Dashboard() {
    const { role } = useAuth()
    const isAdmin = role === 'ADMIN'
    const canAP = isAdmin || role === 'PURCHASING'
    const canAR = isAdmin || role === 'ACCOUNTING'
    const canForecast = isAdmin || role === 'PURCHASING' || role === 'ACCOUNTING'

    return (
        <section className='dashboard' aria-labelledby='dashboard-title'>
            <header className='welcome-panel'>
                <p className='eyebrow'>RINGKASAN KEUANGAN</p>
                <h1 id='dashboard-title'>Dashboard</h1>
                <p className='mute'>Pilih bagian aplikasi yang ingin Anda buka.</p>
            </header>

            <nav className='dashboard-grid' aria-label='Navigasi cepat'>
                {canAP && (
                    <Link className='dashboard-card' to='/ap'>
                        <span className='dashboard-card-icon' aria-hidden='true'>AP</span>
                        <span className='dashboard-card-copy'>
                            <strong>Account Payable</strong>
                            <span className='mute'>Lihat dan kelola data pengeluaran.</span>
                        </span>
                        <span className='dashboard-card-arrow' aria-hidden='true'>Open</span>
                    </Link>
                )}
                {canAR && (
                    <Link className='dashboard-card' to='/ar'>
                        <span className='dashboard-card-icon' aria-hidden='true'>AR</span>
                        <span className='dashboard-card-copy'>
                            <strong>Account Receivable</strong>
                            <span className='mute'>Lihat dan kelola data pemasukan.</span>
                        </span>
                        <span className='dashboard-card-arrow' aria-hidden='true'>Open</span>
                    </Link>
                )}
                {canForecast && (
                    <Link className='dashboard-card' to='/laporan/forecast'>
                        <span className='dashboard-card-icon' aria-hidden='true'>Rp</span>
                        <span className='dashboard-card-copy'>
                            <strong>Laporan Keuangan</strong>
                            <span className='mute'>
                                {isAdmin
                                    ? 'Buat laporan forecasting, laba rugi, dan arus kas.'
                                    : 'Buat dan lihat laporan forecasting.'}
                            </span>
                        </span>
                        <span className='dashboard-card-arrow' aria-hidden='true'>Open</span>
                    </Link>
                )}
            </nav>
        </section>
    )
}