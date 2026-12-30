import { Link } from 'react-router-dom'

import { getPendingInterventions, getPendingInterventionsTotal } from '../api/interventions.js'
import { useAsync } from '../hooks/useAsync.js'
import { useModules } from '../hooks/useModules.js'
import { useRole } from '../hooks/useRole.jsx'
import { Module } from '../lib/modules.js'
import { PENDING_TITLE, baseText, calmMessage, pendingHelp, studentsCount, topThree, waitingText } from '../lib/pendingInterventions.js'
import InfoTip from './InfoTip.jsx'
import { PanelError, PanelLoading } from './PanelState.jsx'
import './PendingInterventions.css'

/**
 * Alunos com dificuldade sem intervenção (F-02), no alto do início da
 * coordenação e da direção. Com o recurso de intervenções, o total, as turmas
 * e as habilidades com mais pendências; sem ele, só o total (F02-9), que vem
 * dos Painéis.
 */
export default function PendingInterventions() {
  const { hasModule } = useModules()
  if (hasModule(Module.intervencoes)) return <PendingCard detailed />
  return hasModule(Module.paineis) ? <PendingCard /> : null
}

function PendingCard({ detailed = false }) {
  const { href } = useRole()
  const { data, error, loading, reload } = useAsync((signal) => (detailed ? getPendingInterventions({}, signal) : getPendingInterventionsTotal(signal)), { deps: [detailed] })
  const list = href('/intervencoes/sem-intervencao')
  const calm = data ? calmMessage(data) : ''
  const waiting = data ? waitingText(data) : ''

  return (
    <section className="card pend" aria-labelledby="pend-title" data-testid="pending-interventions" data-state={data?.state}>
      <header className="pend__head">
        <h2 id="pend-title" className="pend__title">{PENDING_TITLE}<InfoTip label={PENDING_TITLE} text={pendingHelp(data?.criteria)} /></h2>
        {detailed && data && (data.students > 0 || waiting) && <Link className="pend__link" to={list}>Ver a lista</Link>}
      </header>

      {loading && !data && <PanelLoading rows={2} label="Carregando alunos sem intervenção" />}
      {error && !data && <PanelError error={error} onRetry={reload} />}

      {data && (
        <>
          {calm ? <p className="pend__calm">{calm}</p> : (
            <div className="pend__body">
              <p className="pend__total">
                <strong className="pend__number">{data.students}</strong>
                <span>{detailed ? `de ${studentsCount(data.students_in_difficulty)} com dificuldade identificada` : `${data.students === 1 ? 'aluno' : 'alunos'} nas turmas que você vê`}</span>
              </p>
              {detailed && (
                <>
                  <Top title="Turmas com mais alunos" {...topThree(data.classes)}
                    row={(c) => ({ key: c.class_id, name: c.class_name, n: c.students, to: `${list}?turma=${encodeURIComponent(c.class_id)}` })} />
                  <Top title="Habilidades com mais alunos" {...topThree(data.skills)}
                    row={(s) => ({ key: s.skill_code, name: s.skill_code, desc: s.description, n: s.students.length, to: `${list}#${s.skill_code}` })} />
                </>
              )}
            </div>
          )}
          <p className="pend__base">
            {[waiting, data.state !== 'insufficient_data' || data.students_enrolled > 0 ? baseText(data) : ''].filter(Boolean).join(' · ')}
          </p>
          {!detailed && data.students > 0 && (
            <p className="pend__base">Os nomes, por turma e habilidade, e o registro de intervenções não fazem parte do plano da escola.</p>
          )}
        </>
      )}
    </section>
  )
}

function Top({ title, shown, more, row }) {
  return (
    <div className="pend__top">
      <h3 className="pend__sub">{title}</h3>
      <ul>
        {shown.map((x) => {
          const r = row(x)
          return (
            <li key={r.key}>
              <Link to={r.to} aria-label={`${r.name}: ${studentsCount(r.n)} sem intervenção`}>
                <span className="pend__name"><b>{r.name}</b>{r.desc && <span title={r.desc}>{r.desc}</span>}</span>
                <span className="pend__n">{r.n}</span>
              </Link>
            </li>
          )
        })}
      </ul>
      {more > 0 && <p className="pend__more">e mais {more}</p>}
    </div>
  )
}
