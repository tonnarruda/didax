import { Link } from 'react-router-dom'

import { list as listAssessments } from '../../api/assessments.js'
import { listPlans } from '../../api/lessonPlans.js'
import { list as listQuestions } from '../../api/questions.js'
import { useAsync } from '../../hooks/useAsync.js'
import { boardTitle, materialsFor, recentlyDone, recovered, resultTag, skillMaterials } from '../../lib/interventionBoard.js'
import { hasModule, Module } from '../../lib/modules.js'
import { IconArrowRight, IconLibrary, IconTypeAssessment, IconTypePlan, IconTypeQuestion } from '../icons/Icons.jsx'
import { Spinner } from '../ui.jsx'

const SHOWN = 2

/** O que já terminou e com que resultado. */
export function DoneSummary({ items, href, onAll }) {
  const done = recentlyDone(items)
  return (
    <section className="pe-card ov-panel ib-aside" aria-label="Resumo e impacto das intervenções" data-testid="itv-done">
      <h2 className="rd-title">Resumo e impacto das intervenções</h2>
      <h3 className="dg-sub">Concluídas recentemente ({done.length})</h3>
      {done.length === 0 && <p className="rd-muted">Nenhuma concluída ainda. O resultado aparece aqui quando a primeira for encerrada.</p>}
      {done.length > 0 && (
        <ul>
          {done.slice(0, SHOWN).map((it) => {
            const r = recovered(it)
            const tag = resultTag(it)
            const title = boardTitle(it).replace(/^Intervenção em /, '')
            return (
              <li key={it.id}>
                <div className="ib-done__top">
                  <span className="ov-tag ib-tag">{[it.class_name, it.skill_codes.join(', ')].join(' • ')}</span>
                  {it.closed_at && <span>Concluída em {new Date(it.closed_at).toLocaleDateString('pt-BR')}</span>}
                </div>
                <strong>{title}</strong>
                <div className="ib-done__result">
                  <span>{tag.text === 'Pouca evidência' ? 'Poucas questões para dizer quem melhorou' : r ? `${r.text} (${r.pct}%)` : 'Concluída sem atividade corrigida'}</span>
                  <span className={`ov-chip dg-chip--${tag.tone}`}>{tag.text}</span>
                </div>
                <Link className="ib-link" to={href(`/radar/intervencoes/${it.id}`)} aria-label={`Ver relatório da intervenção: ${title}`}>Ver relatório da intervenção <IconArrowRight /></Link>
              </li>
            )
          })}
        </ul>
      )}
      {done.length > SHOWN && <button type="button" className="pe-btn pe-btn--secondary" onClick={onAll}>Ver todas as concluídas</button>}
    </section>
  )
}

const ICON = { plan: IconTypePlan, assessment: IconTypeAssessment, question: IconTypeQuestion }

/** O que a escola já tem para a habilidade que está sem atividade. */
export function MaterialsPanel({ items, user, href }) {
  const it = materialsFor(items)
  const code = it?.skill_codes?.[0] ?? ''
  const subject = it?.subject ?? ''
  const klass = it?.class_id ?? ''
  const role = user?.role ?? 'professor'
  const assess = hasModule(user, Module.avaliacoes)
  const { data, loading } = useAsync(async (signal) => {
    if (!code) return null
    // Complementar: um recurso fora do plano ou com falha só não aparece.
    const safe = (on, fn) => (on ? fn().then((r) => r?.items ?? [], (err) => (err?.name === 'AbortError' ? Promise.reject(err) : [])) : [])
    const [plans, assessments, questions] = await Promise.all([
      safe(hasModule(user, Module.planejamento), () => listPlans({ subject, limit: 50 }, signal)),
      safe(assess, () => listAssessments({ subject }, signal)),
      safe(assess && role === 'professor', () => listQuestions({ subject }, signal)),
    ])
    return skillMaterials(code, klass, { plans, assessments, questions })
  }, { deps: [code, klass, subject, role] })
  if (!it) return null
  const explore = role === 'diretor' ? { to: '/avaliacoes', label: 'Ver avaliações da escola' } : { to: '/biblioteca', label: 'Explorar biblioteca' }
  return (
    <section className="pe-card ov-panel ib-aside" aria-label="Sugestões de recursos didáticos" data-testid="itv-materials">
      <p className="rd-muted">Sugestões de recursos didáticos</p>
      <h2 className="dg-sub ib-aside__title">Materiais para {code}</h2>
      {loading && !data && <p role="status" className="pe-loading"><Spinner /> Procurando materiais…</p>}
      {data?.length === 0 && <p className="rd-muted">Ainda não há {role === 'professor' ? 'plano, avaliação ou questão' : 'plano nem avaliação'} desta habilidade para esta turma.</p>}
      {data?.length > 0 && (
        <ul className="ib-materials">
          {data.map((m) => {
            const Icon = ICON[m.kind]
            return <li key={m.kind + m.id}><Icon aria-hidden="true" /><Link to={href(m.to)}>{m.label}: {m.title}</Link></li>
          })}
        </ul>
      )}
      <Link className="pe-btn pe-btn--secondary" to={href(explore.to)}><IconLibrary /> {explore.label}</Link>
    </section>
  )
}
