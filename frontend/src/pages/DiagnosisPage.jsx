import { useMemo, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import { getAttention, getDiagnosis } from '../api/diagnosis.js'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import ObservationsPanel from '../components/ObservationsPanel.jsx'
import RecoveryDialog from '../components/RecoveryDialog.jsx'
import InterventionDialog from '../components/InterventionDialog.jsx'
import { listInterventions } from '../api/interventions.js'
import { activeForSkill } from '../lib/interventions.js'
import { IconSparkles } from '../components/icons/Icons.jsx'
import { Modal } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useRole } from '../hooks/useRole.jsx'
import {
  CONFIDENCE, VIEWS, attentionSummary, classSkillRows, recurrenceLabel, skillsPreview, criteriaNote, evidenceLabel, evidenceRows, historyRows, isView, pct, sharedDifficulties, statusCounts, statusInfo,
  activeSubject, subjectTabs,
} from '../lib/diagnosis.js'
import { recoveryCandidates } from '../lib/recovery.js'
import { Tabs } from '../components/Tabs.jsx'
import './ModulePages.css'
import './ReportsPage.css'
import './DiagnosisPage.css'

/**
 * Diagnóstico por habilidade BNCC (F2-03, PRD §7.1). Visões do mesmo serviço
 * (F2-02): a escola (turmas com a mesma dificuldade), os alunos em atenção
 * por habilidade, atravessando as turmas (F2-04, PRD §7.2), a turma
 * (habilidades abaixo do critério e quem está nelas) e o aluno (histórico de
 * cada habilidade). Em todas, a habilidade abre as avaliações e questões que
 * deram o resultado.
 */
export default function DiagnosisPage() {
  const { href, isCoordinator, isDirector, scoped } = useRole()
  const { user } = useAuth()
  // Observações (F2-05): só professores da turma e coordenação.
  const canObserve = user?.role === 'professor' || user?.role === 'coordenador'
  // Recuperação (F2-07): só o professor gera atividade.
  const canRecover = user?.role === 'professor'
  // Intervenção (F2-08): professor e coordenação registram; a direção acompanha.
  const canRegister = canRecover || user?.role === 'coordenador'
  const [recoveryGroup, setRecoveryGroup] = useState(null)
  const [registerGroup, setRegisterGroup] = useState(null)
  const [params, setParams] = useSearchParams()
  const view = isView(params.get('visao')) ? params.get('visao') : 'escola'
  const f = {
    period: params.get('periodo') ?? '', classId: params.get('turma') ?? '', subject: params.get('disciplina') ?? '',
    studentId: params.get('aluno') ?? '', skill: params.get('habilidade') ?? '',
    onlyDifficulty: params.get('mostrar') === 'dificuldade',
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

  // Uma aba por disciplina, sem "Todas": as da turma escolhida ou, na
  // escola, as de todas as turmas do usuário. A aba aberta é a da URL ou a
  // primeira. Sem disciplina conhecida o pedido não sai.
  const subjects = subjectTabs(classList, view === 'escola' ? '' : f.classId)
  const subject = activeSubject(subjects, f.subject)

  // O pedido só sai com o recorte completo da visão.
  const framed = view === 'escola' || view === 'atencao' || (view === 'turma' && f.classId) || (view === 'aluno' && f.classId && f.studentId)
  const ready = Boolean(framed && subject)
  const query = {
    period: f.period, subject,
    classId: view === 'escola' ? '' : f.classId,
    studentId: view === 'aluno' ? f.studentId : '',
  }
  const attention = view === 'atencao'
  // Intervenções em andamento da turma (F2-08): o aviso "Em intervenção" na
  // habilidade e a opção de pôr a recuperação numa delas.
  const activeItvs = useAsync(
    (signal) => (attention && f.classId && canRegister ? listInterventions({ classId: f.classId, status: 'active' }, signal) : Promise.resolve(null)),
    { deps: [attention, f.classId, canRegister] },
  )
  // Evidências de um aluno na lista de atenção (turma e aluno da linha).
  const [rowEvidence, setRowEvidence] = useState(null)
  // A resposta guarda o recorte que pediu: durante a carga de outro recorte,
  // a tela não pode mostrar os números do anterior com o rótulo do novo
  // (a turma 7º A com os números da escola).
  const key = `${view}|${query.period}|${query.subject}|${query.classId}|${query.studentId}|${attention && f.onlyDifficulty}`
  const result = useAsync(
    (signal) => {
      if (!ready) return Promise.resolve(null)
      const req = attention ? getAttention({ ...query, onlyDifficulty: f.onlyDifficulty }, signal) : getDiagnosis(query, signal)
      return req.then((d) => ({ key, d }))
    },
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

      <Tabs tabs={VIEWS.map((v) => ({ id: v.id, label: v.id === 'escola' ? whole : v.label }))} active={view} idPrefix="visao" label="Visões do diagnóstico" panels={false}
        onChange={(id) => set({ visao: id, habilidade: '' })} />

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
              <option value="">{attention ? 'Todas' : 'Escolha a turma'}</option>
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
        {attention && (
          <label className="reports-filter">
            <span>Mostrar</span>
            <select className="module-select" value={f.onlyDifficulty ? 'dificuldade' : ''} onChange={(e) => set({ mostrar: e.target.value })}>
              <option value="">Dificuldade e hipótese</option>
              <option value="dificuldade">Só dificuldade identificada</option>
            </select>
          </label>
        )}
      </div>

      {last?.criteria && <p className="diag-criteria" data-testid="diag-criteria">{criteriaNote(last.criteria)}</p>}

      <section className="card module-card" aria-label="Diagnóstico" data-testid={`diagnosis-${view}`}>
        {framed && subjects.length > 0 && (
          <Tabs tabs={subjects.map((s, i) => ({ id: String(i), label: s }))} active={String(subjects.indexOf(subject))}
            idPrefix="disciplina" label="Disciplinas" panels={false} className="diag-subject-tabs"
            onChange={(i) => set({ disciplina: subjects[Number(i)], habilidade: '' })} />
        )}
        {!framed && (
          <PanelEmpty message={view === 'turma' ? 'Escolha uma turma para ver o diagnóstico dela.' : 'Escolha a turma e o aluno para ver o histórico dele.'} />
        )}
        {framed && classes.loading && <PanelLoading rows={6} label="Carregando as disciplinas" />}
        {framed && !classes.loading && classes.error && <PanelError error={classes.error} onRetry={classes.reload} />}
        {framed && !classes.loading && !classes.error && subjects.length === 0 && (
          <PanelEmpty message={f.classId ? 'Esta turma não tem disciplina vinculada a você.' : 'Nenhuma disciplina vinculada às suas turmas.'} />
        )}
        {ready && !data && !error && <PanelLoading rows={6} label="Calculando o diagnóstico" />}
        {ready && error && <PanelError error={error} onRetry={reload} />}
        {ready && data && !error && (
          <div className={loading ? 'reports-loading' : ''} aria-busy={loading}>
            {attention ? (
              <AttentionView data={data} onlyDifficulty={f.onlyDifficulty}
                recovery={canRegister ? {
                  classId: f.classId, interventions: activeItvs.data?.items ?? [], href,
                  onRecover: canRecover ? setRecoveryGroup : null, onRegister: setRegisterGroup,
                } : null}
                onStudent={(st) => set({ visao: 'aluno', turma: st.class_id, aluno: st.student_id })}
                onEvidence={(skill, st) => setRowEvidence({ skill, studentId: st.student_id, classId: st.class_id, name: st.student_name })} />
            ) : data.skills.length === 0 ? (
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

      {view === 'aluno' && canObserve && f.classId && f.studentId && klass && (
        <ObservationsPanel key={`${f.classId}|${f.studentId}`} classId={f.classId} studentId={f.studentId}
          studentName={klass.students?.find((s) => s.id === f.studentId)?.name ?? 'Aluno'}
          skills={(data?.students?.[0]?.skills ?? []).map((s) => s.skill_code)} />
      )}

      {f.skill && ready && !attention && (
        <EvidenceModal query={{ ...query, skill: f.skill }} href={href} onClose={() => set({ habilidade: '' })} />
      )}
      {recoveryGroup && attention && klass && (
        <RecoveryDialog skillCodes={[recoveryGroup.skill_code]} description={recoveryGroup.description}
          candidates={recoveryCandidates(recoveryGroup, klass.id)} klass={klass}
          subject={subject} subjects={klass.my_subjects ?? klass.subjects ?? []} period={data?.period?.id ?? f.period}
          interventions={activeForSkill(activeItvs.data?.items, klass.id, recoveryGroup.skill_code).filter((it) => it.can_manage)}
          onClose={() => setRecoveryGroup(null)} />
      )}
      {registerGroup && attention && klass && (
        <InterventionDialog skillCode={registerGroup.skill_code} description={registerGroup.description}
          candidates={recoveryCandidates(registerGroup, klass.id)} klass={klass}
          subject={subject} subjects={klass.my_subjects ?? klass.subjects ?? []} period={data?.period?.id ?? f.period}
          teachers={klass.teachers ?? []} onClose={() => setRegisterGroup(null)} />
      )}
      {rowEvidence && attention && (
        <EvidenceModal query={{ period: f.period, subject, classId: rowEvidence.classId, studentId: rowEvidence.studentId, skill: rowEvidence.skill }}
          who={rowEvidence.name} href={href} onClose={() => setRowEvidence(null)} />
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

const RECURRENT_FIRST = 10

function AttentionView({ data, onlyDifficulty, recovery, onStudent, onEvidence }) {
  const [allRecurrent, setAllRecurrent] = useState(false)
  const recurrent = allRecurrent ? data.students : data.students.slice(0, RECURRENT_FIRST)
  if (data.students_considered === 0) {
    return <PanelEmpty message="Nenhuma correção com nota por questão e habilidade BNCC neste recorte. A lista aparece quando as avaliações com habilidades forem corrigidas." />
  }
  return (
    <>
      <p className="diag-attention__summary" data-testid="diag-attention-summary">{attentionSummary(data)}</p>
      {data.students.length > 0 && (
        <>
          <h2 className="class-panel__title diag-title">Dificuldades recorrentes</h2>
          <p className="diag-sub">Os alunos com mais habilidades em dificuldade primeiro. Cada aluno é avaliado sozinho: uma resposta errada isolada não o coloca aqui.</p>
          <div className="reports-table__wrap">
            <table className="reports-table diag-table" data-testid="diag-recurrent">
              <thead>
                <tr>
                  <th scope="col">Aluno</th>
                  <th scope="col">Turma</th>
                  <th scope="col" className="num">Em dificuldade</th>
                  {!onlyDifficulty && <th scope="col" className="num">Em hipótese</th>}
                  <th scope="col">Habilidades</th>
                </tr>
              </thead>
              <tbody>
                {recurrent.map((st) => {
                  const { shown, more } = skillsPreview(st.skills, 4)
                  return (
                    <tr key={`${st.student_id}|${st.class_id}`}>
                      <th scope="row"><button type="button" className="reports-link" onClick={() => onStudent(st)}>{st.student_name || 'Aluno sem nome'}</button></th>
                      <td data-label="Turma">{st.class_name}</td>
                      <td data-label="Em dificuldade" className={`num${st.difficulties > 0 ? ' diag-neg' : ''}`}>{st.difficulties}</td>
                      {!onlyDifficulty && <td data-label="Em hipótese" className="num">{st.hypotheses}</td>}
                      <td data-label="Habilidades"><span className="diag-codes">{shown.join(', ')}{more > 0 && ` +${more}`}</span></td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
          {data.students.length > RECURRENT_FIRST && (
            <button type="button" className="btn btn--ghost diag-more" onClick={() => setAllRecurrent((v) => !v)}>
              {allRecurrent ? 'Mostrar só os primeiros' : `Mostrar todos os ${data.students.length} alunos`}
            </button>
          )}
        </>
      )}
      <h2 className="class-panel__title diag-title">Por habilidade</h2>
      {data.groups.length === 0 ? (
        <PanelEmpty message="Nenhum aluno em dificuldade ou hipótese neste recorte." />
      ) : (
        <div className="diag-groups" data-testid="diag-attention-groups">
          {data.groups.map((g) => <AttentionGroup key={g.skill_code} group={g} onlyDifficulty={onlyDifficulty} recovery={recovery} onStudent={onStudent} onEvidence={onEvidence} />)}
        </div>
      )}
    </>
  )
}

// A tabela de cada habilidade só é montada quando o grupo abre: na escola
// inteira, todas abertas passariam de dezenas de milhares de linhas.
function AttentionGroup({ group, onlyDifficulty, recovery, onStudent, onEvidence }) {
  const [open, setOpen] = useState(false)
  const counts = [`${group.difficulty} em dificuldade`]
  if (!onlyDifficulty) counts.push(`${group.hypothesis} em hipótese`)
  return (
    <details className="diag-group" open={open} onToggle={(e) => setOpen(e.currentTarget.open)} data-skill={group.skill_code}>
      <summary>
        <span className="diag-skill">
          <span className="diag-skill__code">{group.skill_code}</span>
          {group.description && <span className="diag-skill__desc">{group.description}</span>}
        </span>
        <span className="diag-group__counts">{counts.join(' · ')}</span>
      </summary>
      {open && recovery && <RecoveryAction group={group} recovery={recovery} />}
      {open && (
        <div className="reports-table__wrap">
          <table className="reports-table diag-table">
            <thead>
              <tr>
                <th scope="col">Aluno</th>
                <th scope="col">Turma</th>
                <th scope="col">Situação</th>
                <th scope="col">Evidência</th>
                <th scope="col">Recorrência</th>
                <th scope="col"><span className="sr-only">Evidências</span></th>
              </tr>
            </thead>
            <tbody>
              {group.students.map((st) => (
                <tr key={`${st.student_id}|${st.class_id}`}>
                  <th scope="row"><button type="button" className="reports-link" onClick={() => onStudent(st)}>{st.student_name || 'Aluno sem nome'}</button></th>
                  <td data-label="Turma">{st.class_name}</td>
                  <td data-label="Situação"><StatusPill skill={st} short /><span className="diag-sub">{pct(st.percent)}{SEP}confiança {CONFIDENCE[st.confidence] ?? '—'}</span></td>
                  <td data-label="Evidência">{evidenceLabel(st)}</td>
                  <td data-label="Recorrência"><span className="diag-sub diag-sub--flush diag-recurrence">{recurrenceLabel(st.difficulties, st.hypotheses)}</span></td>
                  <td data-label="Evidências">
                    <button type="button" className="btn btn--ghost diag-ev-btn" onClick={() => onEvidence(group.skill_code, st)}
                      aria-label={`Ver as questões de ${st.student_name} em ${group.skill_code}`}>
                      Ver questões
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </details>
  )
}

// Recuperação (F2-07) e intervenção (F2-08) da habilidade: precisam de uma
// turma, porque a atividade e a intervenção são de uma turma.
function RecoveryAction({ group, recovery }) {
  if (!recovery.classId) {
    return <p className="diag-recovery diag-sub" data-testid="diag-recovery-hint">Escolha a turma no filtro para registrar intervenção ou gerar recuperação desta habilidade.</p>
  }
  const n = recoveryCandidates(group, recovery.classId).length
  if (n === 0) return null
  const ongoing = activeForSkill(recovery.interventions, recovery.classId, group.skill_code)
  const who = n === 1 ? '1 aluno' : `${n} alunos`
  return (
    <div className="diag-recovery" data-testid="diag-recovery">
      {recovery.onRecover && (
        <button type="button" className="btn btn--ai" onClick={() => recovery.onRecover(group)} data-testid="diag-recovery-btn">
          <IconSparkles /> Gerar recuperação para {who}
        </button>
      )}
      <button type="button" className="btn btn--ghost" onClick={() => recovery.onRegister(group)} data-testid="diag-register-btn">
        Registrar intervenção
      </button>
      {ongoing.length > 0 ? (
        <span className="diag-sub diag-sub--flush" data-testid="diag-ongoing">
          Em intervenção:{' '}
          {ongoing.map((it, i) => (
            <span key={it.id}>{i > 0 && ', '}<Link to={recovery.href(`/intervencoes/${it.id}`)}>{it.title}</Link></span>
          ))}
        </span>
      ) : (
        recovery.onRecover && <span className="diag-sub diag-sub--flush">A recuperação nasce como rascunho, só para estes alunos, fora da média.</span>
      )}
    </div>
  )
}

function EvidenceModal({ query, who = '', href, onClose }) {
  const { data, error, loading, reload } = useAsync((signal) => getDiagnosis(query, signal), {
    deps: [query.period, query.subject, query.classId, query.studentId, query.skill],
  })
  const skill = data?.skills?.find((s) => s.skill_code === query.skill)
  const rows = evidenceRows(skill, data?.assessments)
  const group = !query.studentId
  return (
    <Modal title={who ? `Evidências de ${query.skill} · ${who}` : `Evidências de ${query.skill}`} onClose={onClose} wide>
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
