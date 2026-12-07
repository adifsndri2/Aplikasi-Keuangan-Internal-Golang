
import { Navigate, Outlet, Route, Routes } from "react-router-dom"
import { useAuth } from "./auth"
import Layout from "./components/layout"
import Login from "./pages/login"
import Dashboard from "./pages/dashboard"
import AccountPayable from "./pages/ap"
import AccountReceivable from "./pages/ar"
import Reports from "./pages/report"
import Users from "./pages/user"
import ChangePassword from "./pages/changePassword" 

function Protected({ admin }){  
  const { user, ready } = useAuth()
  if (!ready) return <p className='mute' style={{ padding: 24 }}> Memuat ... </p>
  if (!user) return <Navigate to='/login' replace />
  if (admin && user.role !== 'ADMIN') return <Navigate to='/' replace />
  return <Layout> <Outlet /> </Layout>
}
export default function App() {
  return (
    <Routes>
      <Route path='/login' element={<Login />} />
      <Route element={<Protected />}>
        <Route path='/' element={<Navigate to='/dashboard' replace />} />
        <Route path ='dashboard' element={<Dashboard />} />
        <Route path ='/ap' element={<AccountPayable />} />
        <Route path ='/ar' element={<AccountReceivable />} />
        <Route path ='/laporan' element={<Navigate to='/laporan/forecast' replace />} />
        <Route path='/laporan/forecast' element={<Reports key='forecast' kind='forecast' />} />
        <Route path='/laporan/profit-loss' element={<Reports key='profit-loss' kind='profit-loss' />} />
        <Route path='/laporan/cashflow' element={<Reports key='cashflow' kind='cashflow' />} />
        <Route path='/password' element={<ChangePassword />} />
      </Route>
      <Route element={<Protected admin />}>
        <Route path='/user' element={<Users />} />
      </Route>
      <Route path='*' element={<Navigate to='/' replace />} />
    </Routes>
  )
}


