import { Link } from 'react-router-dom'

export default function Dashboard() {
    return (
        <section className='dashboard' aria-labelledby='dashboard-title'>
            <header className='welcome-panel'>
                <p className='eyebrow'>RINGKASAN KEUANGAN</p>
                <h1 id='dashboard-title'>Dashboard</h1>
                <p className='mute'>Pilih bagian aplikasi yang ingin Anda buka.</p>
            </header>

            <nav className='dashboard-grid' aria-label='Navigasi cepat'>
                <Link className='dashboard-card' to='/ap'>
                    <span className='dashboard-card-icon' aria-hidden='true'>AP</span>
                    <span className='dashboard-card-copy'>
                        <strong>Account Payable</strong>
                        <span className='mute'>Lihat dan kelola data pengeluaran.</span>
                    </span>
                    <span className='dashboard-card-arrow' aria-hidden='true'>Open</span>
                </Link>
                <Link className='dashboard-card' to='/ar'>
                    <span className='dashboard-card-icon' aria-hidden='true'>AR</span>
                    <span className='dashboard-card-copy'>
                        <strong>Account Receivable</strong>
                        <span className='mute'>Lihat dan kelola data pemasukan.</span>
                    </span>
                    <span className='dashboard-card-arrow' aria-hidden='true'>Open</span>
                </Link>
                <Link className='dashboard-card' to='/laporan/forecast'>
                    <span className='dashboard-card-icon' aria-hidden='true'>Rp</span>
                    <span className='dashboard-card-copy'>
                        <strong>Laporan Keuangan</strong>
                        <span className='mute'>Buat laporan forecasting, laba rugi, dan arus kas.</span>
                    </span>
                    <span className='dashboard-card-arrow' aria-hidden='true'>Open</span>
                </Link>
            </nav>
        </section>
    )
}