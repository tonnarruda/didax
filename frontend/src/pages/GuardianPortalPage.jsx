import { useId, useState } from 'react'
import { useNavigate } from 'react-router-dom'

import { getGuardianActivities, getGuardianGrades, getGuardianPortal, getGuardianReportCard } from '../api/guardians.js'
import { IconChevronRight } from '../components/icons/Icons.jsx'
import Logo from '../components/Logo.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import ReportCardTable from '../components/ReportCardTable.jsx'
import { TabPanel, Tabs } from '../components/Tabs.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { activityStatus, defaultGradePeriod, gradesIn, groupBySubject, kindLabel, visibleSections } from '../lib/guardians.js'
import './ModulePages.css'
import './ReportsPage.css'
import './DiagnosisPage.css'
import './GuardianPortalPage.css'

/**
 * Portal dos responsáveis (F4-02): casca própria, sem o menu, a busca e o
 * sino da escola (o token do responsável só alcança o portal). Mostra os
 * alunos vinculados e as seções que a escola liberou.
 */
export default function GuardianPortalPage() {
  const { user, logout } = useAuth()
  const navigate = useNavigate()
  const portal = useAsync((signal) => getGuardianPortal(signal), { deps: [] })
  const [studentId, setStudentId] = useState('')
  const [section, setSection] = useState('')

  const data = portal.data
  const students = data?.students ?? []
  const student = students.find((s) => s.student_id === studentId) ?? students[0] ?? null
  const sections = visibleSections(data?.sections)
  const current = sections.find((s) => s.key === section) ?? sections[0] ?? null

  const onLogout = async () => {
    await logout()
    navigate('/login', { replace: true })
  }

  return (
    <div className="gp">
      <header className="gp__bar">
        <Logo />
        <span className="gp__title">Portal dos responsáveis</span>
        <span className="gp__user">{user?.name}</span>
        <button type="button" className="btn btn--ghost gp__logout" onClick={onLogout}>Sair</button>
      </header>
      <main className="gp__main module-page">
        {portal.loading && !data && <section className="card module-card"><PanelLoading rows={4} /></section>}
        {portal.error && <section className="card module-card"><PanelError error={portal.error} onRetry={portal.reload} /></section>}
        {data && students.length === 0 && (
          <section className="card module-card" data-testid="gp-none">
            <PanelEmpty message="Nenhum aluno vinculado à sua conta. Se você é responsável por um aluno, fale com a escola." />
          </section>
        )}
        {data && student && students.length > 1 && (
          <Tabs tabs={students.map((s) => ({ id: s.student_id, label: s.student_name }))} active={student.student_id} onChange={setStudentId}
            idPrefix="gp-aluno" label="Alunos" className="gp__students" />
        )}
        {data && student && (
          <StudentPanel many={students.length > 1} studentId={student.student_id}>
            <header className="page-head">
              <div>
                <h1 className="page-head__title">{student.student_name}</h1>
                <p className="page-head__subtitle">{student.class_name} · você aparece como {student.relationship_label.toLowerCase()}</p>
              </div>
            </header>
            <p className="gp__notice" data-testid="gp-notice">
              {/* Sem Vida escolar o boletim não é seção do portal (SPEC-022 MD-15). */}
              Aqui {sections.some((s) => s.key === 'report_card') ? 'aparecem o boletim, as atividades e as notas' : 'aparecem as atividades e as notas'} do aluno, como ele mesmo vê. Dúvidas sobre esses dados ou pedidos sobre eles: fale com a escola.
            </p>
            {sections.length > 1 && (
              <Tabs tabs={sections.map((s) => ({ id: s.key, label: s.label }))} active={current.key} onChange={setSection} idPrefix="gp-sec" label="Seções" />
            )}
            <TabPanel idPrefix="gp-sec" id={current.key}>
              {current.key === 'report_card' && <ReportCardSection key={student.student_id} studentId={student.student_id} />}
              {current.key === 'activities' && <ActivitiesSection key={student.student_id} studentId={student.student_id} />}
              {current.key === 'grades' && <GradesSection key={student.student_id} studentId={student.student_id} />}
            </TabPanel>
          </StudentPanel>
        )}
      </main>
    </div>
  )
}

/**
 * Com dois ou mais alunos vinculados, cada aluno é uma aba no topo da página
 * e tudo abaixo (nome, seções, bimestres) é o painel dela. Com um aluno só,
 * não há aba nem painel.
 */
function StudentPanel({ many, studentId, children }) {
  if (!many) return children
  return <TabPanel idPrefix="gp-aluno" id={studentId} className="gp__student-panel">{children}</TabPanel>
}

function ReportCardSection({ studentId }) {
  const { data, error, loading, reload } = useAsync((signal) => getGuardianReportCard(studentId, undefined, signal), { deps: [studentId] })
  return (
    <section className="card module-card" aria-label="Boletim" data-testid="gp-report-card">
      <h2 className="module-section-title">Boletim {data?.year ?? ''}</h2>
      <p className="gp__hint">A nota aparece quando o professor fecha o período. Antes disso, o período fica “em andamento”.</p>
      {loading && !data && <PanelLoading rows={3} />}
      {error && <PanelError error={error} onRetry={reload} />}
      {data && data.subjects.length === 0 && <PanelEmpty message="O aluno ainda não está em nenhuma turma deste ano." />}
      {data && data.subjects.length > 0 && <ReportCardTable data={data} />}
    </section>
  )
}

function ActivitiesSection({ studentId }) {
  const { data, error, loading, reload } = useAsync((signal) => getGuardianActivities(studentId, signal), { deps: [studentId] })
  const items = data?.items ?? []
  return (
    <section className="card module-card" aria-label="Atividades" data-testid="gp-activities">
      <h2 className="module-section-title">Atividades</h2>
      {loading && !data && <PanelLoading rows={3} />}
      {error && <PanelError error={error} onRetry={reload} />}
      {data && items.length === 0 && <PanelEmpty message="Nenhuma atividade publicada para o aluno." />}
      {items.length > 0 && groupBySubject(items).map((g) => (
        <SubjectGroup key={g.subject} subject={g.subject} count={g.items.length} one="atividade" many="atividades" testid="gp-activities-group">
          <table className="reports-table gp__table gp__table--activities">
            <colgroup><col className="gp__c-title" /><col className="gp__c-status" /></colgroup>
            <thead>
              <tr>
                <th scope="col">Atividade</th>
                <th scope="col">Situação</th>
              </tr>
            </thead>
            <tbody>
              {g.items.map((a) => {
                const st = activityStatus(a.status)
                return (
                  <tr key={a.id}>
                    <td data-label="Atividade">{a.title}<span className="gp__sub">{kindLabel(a.kind)} · {a.class_name}</span></td>
                    <td data-label="Situação"><span className={`diag-pill diag-pill--${st.tone}`}>{st.label}</span></td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </SubjectGroup>
      ))}
    </section>
  )
}

function GradesSection({ studentId }) {
  const { data, error, loading, reload } = useAsync((signal) => getGuardianGrades(studentId, signal), { deps: [studentId] })
  const [picked, setPicked] = useState('')
  const periods = data?.periods ?? []
  const total = data?.items?.length ?? 0
  const period = periods.find((p) => p.id === picked) ?? periods.find((p) => p.id === defaultGradePeriod(data)) ?? null
  const items = period ? gradesIn(data, period.id) : []
  return (
    <section className="card module-card" aria-label="Notas" data-testid="gp-grades">
      <h2 className="module-section-title">Notas</h2>
      <p className="gp__hint">Só as correções concluídas pelo professor, separadas por período do ano letivo.</p>
      {loading && !data && <PanelLoading rows={3} />}
      {error && <PanelError error={error} onRetry={reload} />}
      {data && total === 0 && <PanelEmpty message="Nenhuma correção concluída ainda." />}
      {data && total > 0 && period && (
        <>
          <div className="gp__periods" data-testid="gp-grade-periods">
            <Tabs tabs={periods.map((p) => ({ id: p.id, label: p.name, count: p.count }))} active={period.id} onChange={setPicked} idPrefix="gp-per" label="Períodos" />
          </div>
          <TabPanel idPrefix="gp-per" id={period.id}>
            {items.length === 0 ? (
              <PanelEmpty message={`Nenhuma nota no ${period.name.toLowerCase()} ainda.`} />
            ) : (
              groupBySubject(items).map((grp) => (
                <SubjectGroup key={grp.subject} subject={grp.subject} count={grp.items.length} one="nota" many="notas" testid="gp-grades-group">
                  <table className="reports-table gp__table gp__table--grades">
                    <colgroup><col className="gp__c-title" /><col className="gp__c-score" /><col className="gp__c-date" /></colgroup>
                    <thead>
                      <tr>
                        <th scope="col">Avaliação</th>
                        <th scope="col" className="num">Nota</th>
                        <th scope="col">Corrigida em</th>
                      </tr>
                    </thead>
                    <tbody>
                      {grp.items.map((g) => (
                        <tr key={g.assessment_id}>
                          <td data-label="Avaliação">{g.title}<span className="gp__sub">{g.class_name}</span></td>
                          <td data-label="Nota" className="num"><strong>{g.score}</strong></td>
                          <td data-label="Corrigida em">{new Date(g.graded_at).toLocaleDateString('pt-BR')}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </SubjectGroup>
              ))
            )}
          </TabPanel>
        </>
      )}
    </section>
  )
}

/**
 * Um bloco por disciplina nas abas de atividades e notas: o nome da matéria e
 * quantos itens ela tem, e o título recolhe ou mostra a tabela. Começa
 * aberto. Sem média: a média da disciplina é a do boletim (com pesos e só o
 * que conta para a nota), e uma conta simples aqui mostraria outro número
 * para a mesma matéria.
 */
function SubjectGroup({ subject, count, one, many, testid, children }) {
  const [open, setOpen] = useState(true)
  const id = useId()
  return (
    <section className="gp__group" aria-label={subject} data-testid={testid}>
      <h3 className="gp__group-title">
        <button type="button" className="gp__group-toggle" aria-expanded={open} aria-controls={id} onClick={() => setOpen((v) => !v)}>
          <IconChevronRight className={`gp__chevron${open ? ' gp__chevron--open' : ''}`} width={16} height={16} aria-hidden="true" />
          {subject}
          <span className="gp__group-count">{count} {count === 1 ? one : many}</span>
        </button>
      </h3>
      <div id={id} className="reports-table__wrap" hidden={!open}>{children}</div>
    </section>
  )
}
