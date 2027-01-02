import { useState } from 'react'
import { Link } from 'react-router-dom'

import { boardTags, classNames, criteriaNote } from '../../lib/diagnosis.js'
import { groupedStudents, levelSummary, skillBars } from '../../lib/diagnosisLevels.js'
import { studentsCount } from '../../lib/pendingInterventions.js'
import { share } from '../../lib/radarOverview.js'
import { skillTopic } from '../../lib/skillTopic.js'
import { IconAlert, IconArrowRight, IconChevronRight, IconLessonPlan } from '../icons/Icons.jsx'
import { DiagCard, QuickAction } from './DiagnosisParts.jsx'
import StatusPill from './StatusPill.jsx'

const ROWS = 6
const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

/**
 * Diagnóstico por habilidade: quantos alunos em alerta, quais habilidades e o
 * que fazer. Sem a lista de atenção (a administração não vê aluno), fica só o
 * mapa, com a situação de cada turma.
 */
export default function SkillBoard({ board, data, subject, teacher, href, groups, onCreate, waiting, materials, pendingHref, onOpen, onEvidence, onStudents }) {
  const { diagnosis, attention } = data
  const critical = attention ? board.flagged.filter((s) => s.difficulty + s.hypothesis > 0) : board.flagged
  const map = <SkillMap board={board} critical={critical} diagnosis={diagnosis} subject={subject} teacher={teacher} href={href} onOpen={onOpen} onEvidence={onEvidence} />
  if (!attention) return map

  const levels = levelSummary(attention.roster)
  const first = critical[0]
  const assessed = diagnosis.skills.length
  const waitingFor = groupedStudents(groups)
  return (
    <>
      <div className="ov-kpis ov-kpis--school">
        <DiagCard title="Alunos em alerta" testid="diag-summary" tip={criteriaNote(attention.criteria)} tone="warn"
          chip={attention.new_this_week > 0 && <><IconAlert /> +{attention.new_this_week} esta semana</>}
          value={levels.total > 0 ? `${levels.alert} / ${levels.total}` : '—'} unit={levels.total > 0 && `(${levels.alertPct}%)`}
          sub={levels.total > 0 ? `Com dificuldade ou hipótese em ${subject}` : 'Ainda não há questões suficientes para concluir'}
          ring={levels.total > 0 && levels.levels.slice(0, 2)} onOpen={levels.alert > 0 ? onStudents : null} openLabel={`${studentsCount(levels.alert)} em alerta: ver a lista`} />
        <DiagCard title="Habilidades críticas" testid="diag-critical" chip={subject} tone="bad" value={critical.length}
          sub={`${critical.length === 1 ? 'Habilidade da BNCC' : 'Habilidades da BNCC'} com defasagem, de ${plural(assessed, 'avaliada', 'avaliadas')}`}
          ring={[{ tone: 'bad', pct: share(critical.length, assessed) }]} />
        <DiagCard title="Prioridade máxima" testid="diag-first" chip={first && (first.difficulty > 0 ? 'Maior incidência de dificuldade' : 'Maior incidência de hipótese')}
          value={first?.skill_code ?? '—'} sub={first ? `${studentsCount(first.difficulty + first.hypothesis)} ${first.difficulty + first.hypothesis === 1 ? 'afetado' : 'afetados'} · ${classNames(first.classes.filter((c) => c.students.length > 0))}` : 'Nenhuma habilidade com defasagem'}
          onOpen={first ? () => onOpen(first.skill_code) : null} openLabel={first && `Ver ${first.skill_code}`} />
      </div>
      <div className={critical.length > 0 ? 'dg-grid' : ''}>
        {map}
        {critical.length > 0 && (
          <div className="dg-side">
            <Distribution critical={critical} />
            <QuickAction title="Ação Rápida Pedagógica" icon={<IconLessonPlan />} name="Intervenção direcionada"
              text={waitingFor === 0 ? 'Todos os alunos em defasagem já estão em intervenção.'
                : `${onCreate ? 'Crie uma ação focada para' : 'Ainda sem intervenção:'} ${waitingFor === 1 ? '1 aluno' : `${onCreate ? 'os ' : ''}${waitingFor} alunos`} em defasagem nas habilidades críticas identificadas.`}
              button="Criar intervenção para selecionadas" onCreate={waitingFor > 0 ? onCreate : null} disabled={waiting}
              hint={onCreate && groups.length > 1 && `Uma intervenção por turma, começando por ${groups[0].class_name}.`}>
              {!onCreate && waitingFor > 0 && <Link className="pe-btn pe-btn--secondary" to={pendingHref}>Ver alunos sem intervenção</Link>}
              {materials && <Link className="dg-quick__link" to={materials}>Ver materiais didáticos de {subject} <IconArrowRight /></Link>}
            </QuickAction>
          </div>
        )}
      </div>
    </>
  )
}

function SkillMap({ board, critical, diagnosis, subject, teacher, href, onOpen, onEvidence }) {
  const [all, setAll] = useState(false)
  const pending = diagnosis.not_assessed ?? []
  const thin = board.others.filter((s) => s.status === 'insufficient_evidence').length
  const rest = board.others.length + pending.length
  const list = all ? board.flagged : board.flagged.slice(0, ROWS)
  return (
    <section className="pe-card ov-panel" aria-labelledby="dg-map">
      <header className="dg-panel__head">
        <div>
          <h2 className="rd-title" id="dg-map">Mapa de Habilidades (BNCC)</h2>
          <p className="rd-muted">Habilidades com maior necessidade de apoio</p>
        </div>
        {critical.length > 0 && <span className="ov-tag">{plural(critical.length, 'habilidade crítica', 'habilidades críticas')}</span>}
      </header>
      {board.flagged.length === 0 ? (
        <div className="dg-calm" data-testid="diag-calm">
          <p>{thin > 0
            ? `Ainda não dá para concluir sobre ${thin === 1 ? '1 habilidade' : `${thin} habilidades`}: são precisas ${diagnosis.criteria.min_questions} questões em ${diagnosis.criteria.min_assessments} avaliações.`
            : 'Nenhuma dificuldade identificada até agora.'}</p>
          {thin > 0 && teacher && <Link className="pe-btn pe-btn--secondary" to={href('/avaliacoes/novo?gerar=1')}>Criar avaliação</Link>}
        </div>
      ) : (
        <ul className="dg-skills" data-testid="diag-skills">
          {list.map((s) => <SkillRow key={s.skill_code} skill={s} subject={subject} onOpen={onOpen} />)}
        </ul>
      )}
      {board.flagged.length > ROWS && (
        <button type="button" className="rd-more" aria-expanded={all} onClick={() => setAll((v) => !v)}>{all ? 'Mostrar menos' : `Ver as ${board.flagged.length} habilidades`}</button>
      )}
      {rest > 0 && (
        <details className="dg-more" data-testid="diag-others">
          <summary>{rest === 1 ? 'Outra habilidade' : `Outras ${rest} habilidades`}</summary>
          <ul className="dg-list">
            {board.others.map((s) => (
              <li key={s.skill_code}>
                <button type="button" className="dg-row" onClick={() => onEvidence(s.skill_code)}>
                  <span className="dg-row__main"><strong>{s.skill_code}</strong><span className="dg-row__desc" title={s.description}>{s.description}</span></span>
                  <span className="dg-row__tags"><StatusPill status={s.status} /></span>
                  <IconChevronRight aria-hidden="true" className="dg-row__chev" />
                </button>
              </li>
            ))}
            {pending.map((s) => (
              <li key={`${s.skill_code}|${s.subject}`} className="dg-row">
                <span className="dg-row__main"><strong>{s.skill_code}</strong><span className="dg-row__desc" title={s.description}>{s.description}</span></span>
                <span className="dg-row__tags"><span className="diag-pill diag-pill--muted">Ainda não avaliada</span></span>
              </li>
            ))}
          </ul>
        </details>
      )}
    </section>
  )
}

function SkillRow({ skill: s, subject, onOpen }) {
  const topic = skillTopic(s.description)
  return (
    <li>
      <button type="button" className="dg-skill" onClick={() => onOpen(s.skill_code)} data-skill={s.skill_code}>
        <span className="dg-skill__main">
          <span className="dg-skill__title">
            <span className="ov-tag">{classNames(s.classes, 2)} · {subject}</span>
            <span className="dg-code">{s.skill_code}</span>
            {topic && <strong>{topic}</strong>}
          </span>
          {s.description && s.description.replace(/\.$/, '') !== topic && <span className="dg-row__desc" title={s.description}>{s.description}</span>}
          {s.evaluated > 0 && (
            <>
              <span className="dg-bar" aria-hidden="true">
                <span className="ov-fill--bad" style={{ width: `${share(s.difficulty, s.evaluated)}%` }} />
                <span className="ov-fill--warn" style={{ width: `${share(s.hypothesis, s.evaluated)}%` }} />
              </span>
              <span className="sr-only">de {s.evaluated} avaliados</span>
            </>
          )}
        </span>
        <span className="dg-row__tags">{boardTags(s).map((t) => <span key={t.text} className={`diag-pill diag-pill--${t.tone}`}>{t.text}</span>)}</span>
        <IconChevronRight aria-hidden="true" className="dg-row__chev" />
      </button>
    </li>
  )
}

function Distribution({ critical }) {
  return (
    <section className="pe-card ov-panel" aria-labelledby="dg-dist" data-testid="diag-distribution">
      <h2 className="rd-title" id="dg-dist">Resumo Visual &amp; Ação</h2>
      <h3 className="dg-sub">Distribuição por Habilidade</h3>
      <ul className="dg-dist">
        {skillBars(critical).map((b) => (
          <li key={b.code}>
            <span>{b.code}</span>
            <span className="dg-dist__bar" title={`${b.code}: ${b.difficulty} com dificuldade, ${b.hypothesis} em hipótese`}>
              {b.difficulty > 0 && <span className="ov-fill--bad" style={{ width: `${b.bad}%` }}>{b.difficulty}<span className="sr-only"> com dificuldade </span></span>}
              {b.hypothesis > 0 && <span className="ov-fill--warn" style={{ width: `${b.warn}%` }}>{b.hypothesis}<span className="sr-only"> em hipótese</span></span>}
            </span>
          </li>
        ))}
      </ul>
      <p className="ov-key dg-key" aria-hidden="true"><span><i className="ov-fill--bad" />Com dificuldade</span><span><i className="ov-fill--warn" />Em hipótese</span></p>
    </section>
  )
}
