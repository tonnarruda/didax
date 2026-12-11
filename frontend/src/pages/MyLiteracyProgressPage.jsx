import StudentProgressView from '../components/literacy/StudentProgressView.jsx'
import '../components/literacy/Literacy.css'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import './ModulePages.css'

/** Minha evolução (SPEC-023 Fase 4, PRD §12.2): o aluno vê a própria evolução. */
export default function MyLiteracyProgressPage() {
  useDocumentTitle('Minha evolução')
  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Minha evolução</h1>
          <p className="page-head__subtitle">Sua evolução na escrita, na leitura e na redação ENEM, cada uma na sua aba, a partir das correções que o professor publicou.</p>
        </div>
      </header>
      <StudentProgressView studentId="me" />
    </div>
  )
}
