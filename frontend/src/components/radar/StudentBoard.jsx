import { useState } from 'react'
import { Link } from 'react-router-dom'

import { classNames, criteriaNote } from '../../lib/diagnosis.js'
import { coveringIntervention, groupCodes, groupNames, interventionGroups, levelSummary, levelTag, ORDERS, skillTags } from '../../lib/diagnosisLevels.js'
import { initials } from '../../lib/format.js'
import { studentsCount } from '../../lib/pendingInterventions.js'
import { skillTopic } from '../../lib/skillTopic.js'
import { IconEye, IconMessage, IconSearch } from '../icons/Icons.jsx'
import { FilterSelect } from '../ui.jsx'
import { DiagCard, QuickAction } from './DiagnosisParts.jsx'

const ROWS = 10

/** Diagnóstico por aluno: cada um no seu nível, do mais urgente para o menos. */
export default function StudentBoard({ attention, subject, list, view, onView, onlyDifficulty, onAll, groups, interventions, waiting, onCreate, onIntervene, onOpen, href, pendingHref }) {
  const s = levelSummary(attention.roster)
  const rooms = [...new Map(attention.roster.filter((st) => st.level !== 'insufficient').map((st) => [st.class_id, { name: st.class_name }])).values()]
    .sort((a, b) => a.name.localeCompare(b.name, 'pt-BR', { numeric: true }))
  const group = groups[0]
  return (
    <>
      <div className="ov-kpis" data-testid="diag-levels">
        <DiagCard title="Total de alunos avaliados" testid="diag-summary" tip={criteriaNote(attention.criteria)} tone="bad" chip={s.alert > 0 && `${s.alert} em risco (${s.alertPct}%)`}
          value={studentsCount(s.total)} sub={s.total > 0 ? `${classNames(rooms)} ${s.total === 1 ? 'avaliado' : 'avaliados'}` : 'Ainda não há questões suficientes para concluir'} ring={s.total > 0 && s.levels.slice(0, 2)} />
        <DiagCard title="Críticos (Dificuldade)" tone="bad" chip={s.critical > 0 && 'Ação recomendada'} value={studentsCount(s.critical)}
          sub={s.critical === 0 ? 'Nenhuma dificuldade identificada' : s.several > 0 ? `${s.several} ${s.several === 1 ? 'necessita' : 'necessitam'} de apoio em 2 ou mais habilidades` : 'Cada um em uma habilidade'} />
        <DiagCard title="Em hipótese (Apoio moderado)" tone="warn" chip={s.hypothesis > 0 && 'Acompanhamento'} value={studentsCount(s.hypothesis)} sub="Perto do esperado, ainda sem confirmar" />
        <DiagCard title="Adequados / Sem risco" tone="good" chip={s.adequate > 0 && 'Em dia'} value={studentsCount(s.adequate)} sub="Atingiram o nível esperado" />
      </div>
      <div className="dg-grid">
        <Roster total={attention.roster.length} thin={s.insufficient} list={list} view={view} onView={onView} onlyDifficulty={onlyDifficulty} onAll={onAll}
          subject={subject} attention={attention} interventions={interventions} waiting={waiting} onIntervene={onIntervene} onOpen={onOpen} href={href} />
        <div className="dg-side">
          <section className="pe-card ov-panel" aria-labelledby="dg-levels" data-testid="diag-distribution">
            <h2 className="rd-title" id="dg-levels">Detalhamento e Apoio ao Professor</h2>
            <h3 className="dg-sub">Distribuição por nível de apoio</h3>
            <ul className="dg-levels">
              {s.levels.map((l) => (
                <li key={l.id}>
                  <span>{l.label}</span><strong>{studentsCount(l.n)} ({l.pct}%)</strong>
                  <span className="dg-bar" aria-hidden="true"><span className={`dg-fill--${l.tone}`} style={{ width: `${l.pct}%` }} /></span>
                </li>
              ))}
            </ul>
          </section>
          {s.critical > 0 && (
            <QuickAction title="Intervenção Recomendada em Lote" name="Ação rápida para grupo crítico"
              text={group
                ? `${studentsCount(group.students.length)} (${group.class_name}) com dificuldade prioritária em ${skillTopic(group.skills[0].description) || group.skills[0].skill_code}${group.skills.length > 1 ? ` e em mais ${group.skills.length - 1} ${group.skills.length === 2 ? 'habilidade' : 'habilidades'}` : ''}.`
                : 'Todos os alunos críticos já estão em intervenção.'}
              tag={group && `Recomendado: ${group.class_name} · ${groupCodes(group)}`}
              button="Criar intervenção em grupo" onCreate={group ? onCreate : null} disabled={waiting}
              hint={group && onCreate && `${group.students.length > 1 ? 'Agrupe' : 'Inclua'} ${groupNames(group)} em uma intervenção.${groups.length > 1 ? ' Dá para trocar a turma ao criar.' : ''}`}>
              {!onCreate && group && <Link className="pe-btn pe-btn--secondary" to={pendingHref}>Ver alunos sem intervenção</Link>}
            </QuickAction>
          )}
        </div>
      </div>
    </>
  )
}

function Roster({ total, thin, list, view, onView, onlyDifficulty, onAll, subject, attention, interventions, waiting, onIntervene, onOpen, href }) {
  const [all, setAll] = useState(false)
  const shown = all ? list : list.slice(0, ROWS)
  return (
    <section className="pe-card dg-roster" aria-labelledby="dg-roster">
      <h2 className="rd-title" id="dg-roster">Lista de Alunos e Diagnóstico Individual</h2>
      <div className="dg-roster__bar">
        <h3>Alunos avaliados</h3>
        <div className="dg-roster__tools">
          <div className="pl-search">
            <IconSearch className="pl-search__icon" />
            <input className="pe-input pl-search__input" type="search" placeholder="Buscar aluno..." aria-label="Buscar aluno" value={view.q} onChange={(e) => onView({ ...view, q: e.target.value })} />
          </div>
          <div className="ov-period"><FilterSelect label="Ordenar" value={view.order} options={ORDERS.map((o) => ({ ...o, label: `Ordenar por: ${o.label}` }))} onChange={(v) => onView({ ...view, order: v || view.order })} /></div>
        </div>
        {onlyDifficulty && <button type="button" className="rd-pill" aria-label="Tirar o filtro Só dificuldade" onClick={onAll}>Só dificuldade <span aria-hidden="true">×</span></button>}
        <p role="status">Mostrando {shown.length === list.length ? studentsCount(list.length) : `${shown.length} de ${studentsCount(list.length)}`}{thin > 0 && ` · ${thin} com poucas questões para concluir`}</p>
      </div>
      {list.length === 0 && <p className="rd-muted dg-roster__none">{total === 0 ? 'Nenhum aluno avaliado neste recorte.' : view.q.trim() ? `Nenhum aluno encontrado com “${view.q.trim()}”.` : 'Nenhum aluno com dificuldade identificada.'}</p>}
      <ul data-testid="diag-students">
        {shown.map((st) => (
          <StudentRow key={`${st.student_id}|${st.class_id}`} st={st} subject={subject} attention={attention} interventions={interventions} waiting={waiting} onIntervene={onIntervene} onOpen={onOpen} href={href} />
        ))}
      </ul>
      {list.length > ROWS && <button type="button" className="rd-more" aria-expanded={all} onClick={() => setAll((v) => !v)}>{all ? 'Mostrar menos' : `Ver os ${list.length} alunos`}</button>}
    </section>
  )
}

function StudentRow({ st, subject, attention, interventions, waiting, onIntervene, onOpen, href }) {
  const name = st.student_name || 'Aluno sem nome'
  const tag = levelTag(st)
  const flagged = st.level === 'critical' || st.level === 'hypothesis'
  const mine = flagged ? interventionGroups(attention, interventions, { studentId: st.student_id, classId: st.class_id }) : []
  const active = flagged && mine.length === 0 && st.skills.map((s) => coveringIntervention(interventions, st.class_id, st.student_id, s.skill_code)).find(Boolean)
  return (
    <li className="dg-student" data-student={st.student_id}>
      <span className={`dg-face dg-face--${tag.tone}`} aria-hidden="true">{initials(name) || '?'}</span>
      <span className="dg-student__name"><strong>{name}</strong><span>{st.class_name} · {subject}</span></span>
      <span className="dg-student__level">
        <span className={`diag-pill diag-pill--${tag.tone}`}>{tag.text}</span>
        {st.level === 'adequate' && <span className="dg-student__note">Nenhuma dificuldade nas habilidades avaliadas</span>}
        {st.level === 'insufficient' && <span className="dg-student__note">Faltam questões para concluir</span>}
        {flagged && <span className="dg-student__skills">{skillTags(st).map((t) => <span key={t.text} className={`diag-pill diag-pill--${t.tone}`}>{t.text}</span>)}</span>}
      </span>
      <span className="dg-student__actions">
        <button type="button" className="pe-btn pe-btn--secondary" onClick={() => onOpen(st)} aria-label={`Ver diagnóstico de ${name}`}><IconEye /> Ver diagnóstico</button>
        {active
          ? <Link className="pe-btn pe-btn--secondary" to={href(`/radar/intervencoes/${active.id}`)} aria-label={`${name}: abrir a intervenção em andamento`}>Em intervenção</Link>
          : onIntervene && mine.length > 0 && <button type="button" className="pe-btn pe-btn--secondary" disabled={waiting} onClick={() => onIntervene(mine)} aria-label={`Intervir com ${name}`}><IconMessage /> Intervir</button>}
      </span>
    </li>
  )
}
