import { useState } from 'react'
import Sidebar from '../components/Sidebar.jsx'
import Topbar from '../components/Topbar.jsx'
import GreetingPanel from '../components/GreetingPanel.jsx'
import UpcomingEvents from '../components/UpcomingEvents.jsx'
import RecentContent from '../components/RecentContent.jsx'
import ClassAnalytics from '../components/ClassAnalytics.jsx'
import TucoTip from '../components/TucoTip.jsx'
import './Home.css'

/**
 * PRD-001 — Home do Professor
 * Centro de Comando Inteligente do Didax.
 */
export default function Home() {
  const [ativo, setAtivo] = useState('inicio')

  return (
    <div className="app">
      <Sidebar ativo={ativo} onSelect={setAtivo} />

      <div className="app__main">
        <Topbar />

        <main className="home">
          <div className="home__row home__row--top">
            <GreetingPanel />
            <UpcomingEvents />
          </div>

          <div className="home__row home__row--mid">
            <RecentContent />
            <ClassAnalytics />
          </div>

          <TucoTip />
        </main>
      </div>
    </div>
  )
}
