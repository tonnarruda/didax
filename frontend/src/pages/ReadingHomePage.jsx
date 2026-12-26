import { Link } from 'react-router-dom'

import ReadingPanel from '../components/literacy/ReadingPanel.jsx'
import { ReadingQueue, ReadingSample } from '../components/literacy/ReadingQueue.jsx'
import { StudentReadingList } from '../components/literacy/StudentLists.jsx'
import '../components/literacy/Literacy.css'
import { Banner } from '../components/ui.jsx'
import { useAuth } from '../hooks/useAuth.jsx'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useLiteracyManage } from '../hooks/useLiteracyManage.js'
import { useRole } from '../hooks/useRole.jsx'
import './ModulePages.css'

/** Fluência Leitora do Letramento (SPEC-023 Fase 3): avaliações de leitura em voz alta. */
export default function ReadingHomePage() {
  const { isStudent, href } = useRole()
  const { user } = useAuth()
  const manages = ['coordenador', 'diretor', 'administrador'].includes(user?.role)
  const { canManage, blocked } = useLiteracyManage()
  useDocumentTitle(isStudent ? 'Minhas leituras' : 'Fluência Leitora')
  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h2 className="lit-section-title">{isStudent ? 'Minhas leituras' : 'Fluência Leitora'}</h2>
          <p className="page-head__subtitle">
            {isStudent
              ? 'Grave a leitura dos textos que o professor propõe e veja o resultado quando ele publicar.'
              : 'Leitura em voz alta gravada, medida em palavras corretas por minuto, precisão e expressividade, na escala nacional.'}
          </p>
        </div>
        {!isStudent && (
          <div className="lit-toolbar__actions">
            <Link className="btn btn--ghost" to={href('/letramento/leitura/textos')}>
              Textos
            </Link>
            <Link className="btn btn--ghost" to={href('/letramento/leitura/relatorio')}>
              Relatório
            </Link>
          </div>
        )}
      </header>
      {blocked && <Banner tone="info">O Letramento não foi liberado para você. Para criar avaliações, peça à coordenação ou à direção.</Banner>}
      {isStudent ? (
        <StudentReadingList />
      ) : (
        <>
          {manages && <ReadingSample />}
          <ReadingQueue />
          <ReadingPanel canManage={canManage} />
        </>
      )}
    </div>
  )
}
