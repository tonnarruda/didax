import { Link } from 'react-router-dom'
import { PanelEmpty } from './PanelState.jsx'
import './ClassAnalysis.css'

/** Análise da turma na home do professor. Sem notas, mostra o vazio do legado. */
export default function ClassAnalysis({ classes = [] }) {
  const current = classes[0]
  return (
    <section className="card class-analysis" aria-label="Análise da turma">
      <header className="panel-head class-analysis__head">
        <h2 className="panel-head__title class-analysis__title">
          Análise da turma
          {current ? ` ${current.name}` : ''}
        </h2>
        <Link className="panel-head__link" to="/relatorios">Ver relatório completo</Link>
      </header>
      {classes.length === 0 ? (
        <PanelEmpty message="Você ainda não tem turmas com avaliações." />
      ) : (
        <PanelEmpty message="Você ainda não tem turmas com avaliações." />
      )}
    </section>
  )
}
