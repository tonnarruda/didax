import { useMemo } from 'react'
import { Link, useSearchParams } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import { getDiagnosis } from '../api/diagnosis.js'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Modal } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import {
  CONFIDENCE, VIEWS, classSkillRows, criteriaNote, evidenceLabel, evidenceRows, historyRows, isView, pct, sharedDifficulties, statusCounts, statusInfo,
} from '../lib/diagnosis.js'
import './ModulePages.css'
import './ReportsPage.css'
import './DiagnosisPage.css'

/**
 * Diagnóstico por habilidade BNCC (F2-03, PRD §7.1). Três visões do mesmo
 * serviço (F2-02): a escola (turmas com a mesma dificuldade), a turma
 * (habilidades abaixo do critério e quem está nelas) e o aluno (histórico de
 * cada habilidade). Em todas, a habilidade abre as avaliações e questões que
 * deram o resultado.
 */
export default function DiagnosisPage() {
  const { href, isCoordinator, isDirector, scoped } = useRole()
  const [params, setParams] = useSearchParams()
  const view = isView(params.get('visao')) ? params.get('visao') : 'escola'
  const f = {
    period: params.get('periodo') ?? '', classId: params.get('turma') ?? '', subject: params.get('disciplina') ?? '',
    studentId: params.get('aluno') ?? '', skill: params.get('habilidade') ?? '',
  }
  const set = (changes) => {
    const next = new URLSearchParams(params)
    for (const [k, v] of Object.entries(changes)) {
      if (v) next.set(k, v)
      else next.delete(k)
    }
    setParams(next, { replace: true })
  }

  const classes = useAsync((signal) => listClasses(signal), { deps: [] })
  const classList = classes.data?.items ?? []
  const klass = classList.find((c) => c.id === f.classId)

  // O pedido só sai com o recorte completo da visão.
  const ready = view === 'escola' || (view === 'turma' && f.classId) || (view === 'aluno' && f.classId && f.studentId)
  const query = {
    period: f.period, subject: f.subject,
    classId: view === 'escola' ? '' : f.classId,
    studentId: view === 'aluno' ? f.studentId : '',
  }
  // A resposta guarda o recorte que pediu: durante a carga de outro recorte,
  // a tela não pode mostrar os números do anterior com o rótulo do novo
  // (a turma 7º A com os números da escola).
  const key = `${view}|${query.period}|${query.subject}|${query.classId}|${query.studentId}`
  const result = useAsync(
    (signal) => (ready ? getDiagnosis(query, signal).then((d) => ({ key, d })) : Promise.resolve(null)),
    { deps: [key, ready] },
  )
  const { error, loading, reload } = result
  // last serve aos filtros (períodos e disciplinas); data, ao corpo.
  const last = result.data?.d ?? null
  const data = result.data?.key === key ? last : null
  const whole = isCoordinator || isDirector ? (scoped ? 'Suas turmas' : 'Escola') : 'Minhas turmas'

  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Diagnóstico por habilidade</h1>
          <p className="page-head__subtitle">O que os alunos dominam e onde têm dificuldade, habilidade por habilidade da BNCC, com as questões que mostram isso.</p>
        </div>
      </header>

      <nav className="reports-tabs" role="tablist" aria-label="Visões do diagnóstico">
        {VIEWS.map((v) => (
          <button key={v.id} type="button" role="tab" aria-selected={view === v.id}
            className={`reports-tab${view === v.id ? ' reports-tab--active' : ''}`}
            onClick={() => set({ visao: v.id, habilidade: '' })}>
            {v.id === 'escola' ? whole : v.label}
          </button>
        ))}
      </nav>

      <div className="module-toolbar reports-filters">
        <label className="reports-filter">
          <span>Período</span>
          <select className="module-select" value={f.period || last?.period?.id || ''} onChange={(e) => set({ periodo: e.target.value })} disabled={!last}>
            {(last?.periods ?? []).map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
            {!last && <option value="">Ano todo</option>}
          </select>
        </label>
        {view !== 'escola' && (
          <label className="reports-filter">
            <span>Turma</span>
            <select className="module-select" value={f.classId} onChange={(e) => set({ turma: e.target.value, aluno: '' })} disabled={classes.loading}>
              <option value="">Escolha a turma</option>
              {classList.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
            </select>
          </label>
        )}
        {view === 'aluno' && (
          <label className="reports-filter">
            <span>Aluno</span>
            <select className="module-select" value={f.studentId} onChange={(e) => set({ aluno: e.target.value })} disabled={!klass}>
              <option value="">Escolha o aluno</option>
              {(klass?.students ?? []).map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}
            </select>
          </label>
        )}
        <label className="reports-filter">
          <span>Disciplina</span>
          <select className="module-select" value={f.subject} onChange={(e) => set({ disciplina: e.target.value })} disabled={!last}>
            <option value="">Todas</option>
            {(last?.options?.subjects ?? []).map((s) => <option key={s} value={s}>{s}</option>)}
          </select>
        </label>
      </div>

      {last?.criteria && <p className="diag-criteria" data-testid="diag-criteria">{criteriaNote(last.criteria)}</p>}

      <section className="card module-card" aria-label="Diagnóstico" data-testid={`diagnosis-${view}`}>
        {!ready && (
          <PanelEmpty message={view === 'turma' ? 'Escolha uma turma para ver o diagnóstico dela.' : 'Escolha a turma e o aluno para ver o histórico dele.'} />
        )}
        {ready && !data && !error && <PanelLoading rows={6} label="Calculando o diagnóstico" />}
        {ready && error && <PanelError error={error} onRetry={reload} />}
        {ready && data && !error && (
          <div className={loading ? 'reports-loading' : ''} aria-busy={loading}>
            {data.skills.length === 0 ? (
              <PanelEmpty message="Nenhuma correção com nota por questão e habilidade BNCC neste recorte. O diagnóstico aparece quando as avaliações com habilidades forem corrigidas." />
            ) : (
              <>
                {view === 'escola' && <SchoolView data={data} onClass={(id) => set({ visao: 'turma', turma: id })} onSkill={(code) => set({ habilidade: code })} />}
                {view === 'turma' && <ClassView data={data} onStudent={(id) => set({ visao: 'aluno', aluno: id })} onSkill={(code) => set({ habilidade: code })} />}
                {view === 'aluno' && <StudentView data={data} onSkill={(code) => set({ habilidade: code })} />}
              </>
            )}
          </div>
        )}
      </section>

      {f.skill && ready && (
        <EvidenceModal query={{ ...query, skill: f.skill }} href={href} onClose={() => set({ habilidade: '' })} />
      )}
    </div>
  )
}

function StatusPill({ skill, short = false }) {
  if (!skill) return <span className="diag-pill diag-pill--none">—</span>
  const s = statusInfo(skill.status)
  return <span className={`diag-pill diag-pill--${s.tone}`} title={s.label}>{short ? s.short : s.label}</span>
}

function SkillName({ skill, onSkill }) {
  return (
    <span className="diag-skill">
      <button type="button" className="reports-link diag-skill__code" onClick={() => onSkill(skill.skill_code)}
        aria-label={`Ver as evidências de ${skill.skill_code}`}>
        {skill.skill_code}
      </button>
      {skill.description && <span className="diag-skill__desc">{skill.description}</span>}
    </span>
  )
}

function Counts({ skills, noun }) {
  const c = statusCounts(skills)
  return (
    <dl className="reports-summary diag-counts">
      {['difficulty', 'hypothesis', 'insufficient_evidence', 'adequate'].map((k) => (
        <div key={k} data-status={k}>
          <dt>{statusInfo(k).label}</dt>
          <dd className={k === 'difficulty' && c[k] > 0 ? 'diag-neg' : ''}>{c[k]}</dd>
        </div>
      ))}
      <p className="diag-counts__foot">{noun}</p>
    </dl>
  )
}

function SchoolView({ data, onClass, onSkill }) {
  const rows = useMemo(() => sharedDifficulties(data), [data])
  return (
    <>
      <Counts skills={data.skills} noun={`Habilidades no recorte inteiro (${data.skills.length}), somando as turmas.`} />
      <h2 className="class-panel__title diag-title">Turmas com a mesma dificuldade</h2>
      {rows.length === 0 ? (
        <PanelEmpty message="Nenhuma turma tem habilidade em dificuldade ou hipótese neste recorte." />
      ) : (
        <div className="reports-table__wrap">
          <table className="reports-table diag-table" data-testid="diag-shared">
            <thead>
              <tr>
                <th scope="col">Habilidade</th>
                <th scope="col">No recorte</th>
                <th scope="col">Turmas em dificuldade</th>
                <th scope="col">Turmas em hipótese</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((r) => (
                <tr key={r.skill.skill_code}>
                  <th scope="row"><SkillName skill={r.skill} onSkill={onSkill} /></th>
                  <td data-label="No recorte">
                    <StatusPill skill={r.skill} short />
                    <span className="diag-sub">{pct(r.skill.percent)}{SEP}{evidenceLabel(r.skill)}</span>
                  </td>
                  <td data-label="Turmas em dificuldade"><ClassChips list={r.difficulty} tone="neg" onClass={onClass} /></td>
                  <td data-label="Turmas em hipótese"><ClassChips list={r.hypothesis} tone="warn" onClass={onClass} /></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      <details className="diag-all">
        <summary>{data.skills.length === 1 ? 'A habilidade do recorte' : `Todas as ${data.skills.length} habilidades do recorte`}</summary>
        <SkillTable skills={data.skills} onSkill={onSkill} />
      </details>
    </>
  )
}

function ClassChips({ list, tone, onClass }) {
  if (list.length === 0) return <span className="diag-sub">—</span>
  return (
    <ul className="diag-chips">
      {list.map((c) => (
        <li key={c.id}>
          <button type="button" className={`diag-chip diag-chip--${tone}`} onClick={() => onClass(c.id)} title={`Abrir o diagnóstico da ${c.name}`}>
            {c.name} <span>{pct(c.percent)}</span>
          </button>
        </li>
      ))}
    </ul>
  )
}

function SkillTable({ skills, onSkill }) {
  return (
    <div className="reports-table__wrap">
      <table className="reports-table diag-table">
        <thead>
          <tr>
            <th scope="col">Habilidade</th>
            <th scope="col">Situação</th>
            <th scope="col" className="num">Acerto</th>
            <th scope="col">Evidência</th>
            <th scope="col">Confiança</th>
          </tr>
        </thead>
        <tbody>
          {skills.map((s) => (
            <tr key={s.skill_code}>
              <th scope="row"><SkillName skill={s} onSkill={onSkill} /></th>
              <td data-label="Situação"><StatusPill skill={s} /></td>
              <td data-label="Acerto" className="num">{pct(s.percent)}</td>
              <td data-label="Evidência">{evidenceLabel(s)}</td>
              <td data-label="Confiança">{CONFIDENCE[s.confidence] ?? '—'}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

function ClassView({ data, onStudent, onSkill }) {
  const rows = useMemo(() => classSkillRows(data), [data])
  const flagged = rows.filter((r) => r.skill.status === 'difficulty' || r.skill.status === 'hypothesis' || r.difficulty.length > 0 || r.hypothesis.length > 0)
  const others = rows.filter((r) => !flagged.includes(r))
  return (
    <>
      <Counts skills={data.skills} noun={`Habilidades da turma (${data.skills.length}). Um aluno pode estar em dificuldade numa habilidade em que a turma vai bem.`} />
      <h2 className="class-panel__title diag-title">Habilidades abaixo do critério</h2>
      {flagged.length === 0 ? (
        <PanelEmpty message="Nenhuma habilidade em dificuldade ou hipótese, nem na turma nem em algum aluno." />
      ) : (
        <ClassTable rows={flagged} onStudent={onStudent} onSkill={onSkill} testid="diag-class-flagged" />
      )}
      {others.length > 0 && (
        <details className="diag-all">
          <summary>{others.length === 1 ? 'A outra habilidade da turma' : `As outras ${others.length} habilidades da turma`}</summary>
          <ClassTable rows={others} onStudent={onStudent} onSkill={onSkill} />
        </details>
      )}
    </>
  )
}

function ClassTable({ rows, onStudent, onSkill, testid }) {
  return (
    <div className="reports-table__wrap">
      <table className="reports-table diag-table" data-testid={testid}>
        <thead>
          <tr>
            <th scope="col">Habilidade</th>
            <th scope="col">Turma</th>
            <th scope="col">Alunos em dificuldade</th>
            <th scope="col">Alunos em hipótese</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <tr key={r.skill.skill_code}>
              <th scope="row"><SkillName skill={r.skill} onSkill={onSkill} /></th>
              <td data-label="Turma">
                <StatusPill skill={r.skill} short />
                <span className="diag-sub">{pct(r.skill.percent)}{SEP}{evidenceLabel(r.skill)}{SEP}confiança {CONFIDENCE[r.skill.confidence] ?? '—'}</span>
              </td>
              <td data-label="Alunos em dificuldade"><StudentLinks list={r.difficulty} onStudent={onStudent} /></td>
              <td data-label="Alunos em hipótese"><StudentLinks list={r.hypothesis} onStudent={onStudent} /></td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

function StudentLinks({ list, onStudent }) {
  if (list.length === 0) return <span className="diag-sub">—</span>
  return (
    <ul className="diag-names">
      {list.map((s) => (
        <li key={s.id}><button type="button" className="reports-link" onClick={() => onStudent(s.id)}>{s.name}</button></li>
      ))}
    </ul>
  )
}

function StudentView({ data, onSkill }) {
  const student = data.students[0]
  const { periods, rows } = useMemo(() => historyRows(student), [student])
  if (!student) return <PanelEmpty message="Este aluno não tem correção com habilidade BNCC neste recorte." />
  return (
    <>
      <Counts skills={student.skills} noun={`${student.student_name || 'Aluno'} · ${student.class_name}. Cada bimestre sozinho costuma ter pouca evidência; o ano junta o que eles têm.`} />
      <h2 className="class-panel__title diag-title">Histórico de cada habilidade</h2>
      <div className="reports-table__wrap">
        <table className="reports-table diag-table" data-testid="diag-history">
          <thead>
            <tr>
              <th scope="col">Habilidade</th>
              <th scope="col">No recorte</th>
              {periods.map((p) => <th key={p.id} scope="col">{p.name}</th>)}
            </tr>
          </thead>
          <tbody>
            {rows.map((r) => (
              <tr key={r.skill.skill_code}>
                <th scope="row"><SkillName skill={r.skill} onSkill={onSkill} /></th>
                <td data-label="No recorte">
                  <StatusPill skill={r.skill} short />
                  <span className="diag-sub">{pct(r.skill.percent)}{SEP}{evidenceLabel(r.skill)}</span>
                </td>
                {r.cells.map((c, i) => (
                  <td key={periods[i].id} data-label={periods[i].name}>
                    {c ? (
                      <>
                        <span className="diag-cell">{pct(c.percent)}</span>
                        <StatusPill skill={c} short />
                      </>
                    ) : <span className="diag-sub" title="Sem questão desta habilidade no período">—</span>}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </>
  )
}

function EvidenceModal({ query, href, onClose }) {
  const { data, error, loading, reload } = useAsync((signal) => getDiagnosis(query, signal), {
    deps: [query.period, query.subject, query.classId, query.studentId, query.skill],
  })
  const skill = data?.skills?.find((s) => s.skill_code === query.skill)
  const rows = evidenceRows(skill, data?.assessments)
  const group = !query.studentId
  return (
    <Modal title={`Evidências de ${query.skill}`} onClose={onClose} wide>
      {loading && !data && <PanelLoading rows={4} label="Buscando as questões" />}
      {error && <PanelError error={error} onRetry={reload} />}
      {data && !skill && <PanelEmpty message="Esta habilidade não tem correção neste recorte." />}
      {skill && (
        <div className="diag-evidence" data-testid="diag-evidence">
          {skill.description && <p className="diag-evidence__desc">{skill.description}</p>}
          <p className="diag-evidence__head">
            <StatusPill skill={skill} />
            <span>{pct(skill.percent)} de acerto{SEP}{evidenceLabel(skill)}{SEP}confiança {CONFIDENCE[skill.confidence] ?? '—'}</span>
          </p>
          {skill.status === 'insufficient_evidence' && data.criteria && (
            <p className="diag-sub">
              Para sair de “evidência insuficiente”, faltam questões desta habilidade: o mínimo é {data.criteria.min_questions} em {data.criteria.min_assessments} avaliações.
            </p>
          )}
          <div className="reports-table__wrap">
            <table className="reports-table diag-table">
              <thead>
                <tr>
                  <th scope="col">Avaliação</th>
                  <th scope="col">Questão</th>
                  <th scope="col" className="num">Pontos</th>
                  <th scope="col" className="num">Acerto</th>
                  {group && <th scope="col" className="num">Alunos</th>}
                </tr>
              </thead>
              <tbody>
                {rows.map((e) => (
                  <tr key={e.key}>
                    <th scope="row">
                      <Link to={href(`/avaliacoes/${e.assessmentId}`)}>{e.title}</Link>
                      {e.subject && <span className="diag-sub">{e.subject}</span>}
                    </th>
                    <td data-label="Questão">{e.question}</td>
                    <td data-label="Pontos" className="num">{fmt(e.points)} de {fmt(e.max)}</td>
                    <td data-label="Acerto" className="num">{pct(e.percent)}</td>
                    {group && <td data-label="Alunos" className="num">{e.students}</td>}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {group && <p className="reports-note">Na turma e na escola, os pontos somam as respostas de todos os alunos à questão.</p>}
        </div>
      )}
    </Modal>
  )
}

// Separador que não começa linha: o espaço antes do ponto é inseparável.
const SEP = '\u00a0· '

const fmt = (n) => (typeof n === 'number' ? n.toLocaleString('pt-BR', { maximumFractionDigits: 2 }) : '—')
