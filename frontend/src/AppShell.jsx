import { Outlet } from 'react-router-dom'
import Sidebar from './components/Sidebar.jsx'
import Topbar from './components/Topbar.jsx'
import './AppShell.css'

/** Casca da aplicação: menu lateral fixo, header fixo e a rota atual no meio. */
export default function AppShell() {
  return (
    <div className="app">
      <Sidebar />
      <div className="app__main">
        <Topbar />
        <main className="app__content">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
