import { useEffect, useMemo, useState } from 'react'
import { Link, useLocation, useSearchParams } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import { getAttention, getDiagnosis } from '../api/diagnosis.js'
import { listInterventions } from '../api/interventions.js'
import InterventionDialog from '../components/InterventionDialog.jsx'
import ObservationsPanel from '../components/ObservationsPanel.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import EvidenceModal from '../components/radar/EvidenceModal.jsx'
import RadarFilters from '../components/radar/RadarFilters.jsx'
import SkillBoard from '../components/radar/SkillBoard.jsx'
import SkillPanel from '../components/radar/SkillPanel.jsx'
import StartInvestigationDialog from '../components/radar/StartInvestigationDialog.jsx'
import StudentBoard from '../components/radar/StudentBoard.jsx'
import StudentRadar from '../components/radar/StudentRadar.jsx'
import StudentSkills from '../components/radar/StudentSkills.jsx'
import RecoveryDialog from '../components/RecoveryDialog.jsx'
import { Banner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useRole } from '../hooks/useRole.jsx'
import { activeSubject, nextSubjectToTry, skillBoard, subjectTabs } from '../lib/diagnosis.js'
import { downloadCSV } from '../lib/csv.js'
import { interventionGroups, rosterView, skillRows, studentRows, studentSkillRows } from '../lib/diagnosisLevels.js'
import { activeForSkill } from '../lib/interventions.js'
import { hasModule, Module } from '../lib/modules.js'
import { studentsCount } from '../lib/pendingInterventions.js'
import { canRadar } from '../lib/radar.js'
import { recoveryCandidates } from '../lib/recovery.js'
import '../components/radar/Radar.css'
import './ModulePages.css'
import './PlanEditorPage.css'
import './PlansListPage.css'
import './RadarOverviewPage.css'
import './DiagnosisPage.css'

/**
 * Diagnóstico por habilidade BNCC (F2-03, F2-04). Duas leituras da mesma
 * conta: por habilidade (o mapa, do que mais pesa para o que menos) e por
 * aluno (cada um no seu nível). Turmas e alunos de uma habilidade abrem no
 * painel dela, e as questões que deram o resultado, a um clique.
 */
export default function DiagnosisPage() {
  const { href } = useRole()
  const { user } = useAuth()
  const { state } = useLocation()
  useDocumentTitle('Diagnóstico')
  const role = user?.role ?? 'professor'
  const teacher = role === 'professor'
  // O que é de cada aluno a administração não vê; a direção só acompanha.
  const followed = canRadar(user, 'intervencoes')
  const canRegister = teacher || role === 'coordenador'

  const [params, setParams] = useSearchParams()
  const f = {
    period: params.get('periodo') ?? '', classId: params.get('turma') ?? '', subject: params.get('disciplina') ?? '',
    studentId: followed ? params.get('aluno') ?? '' : '', skill: params.get('habilidade') ?? '',
    onlyDifficulty: params.get('mostrar') === 'dificuldade',
  }
  const byStudent = followed && ['atencao', 'aluno'].includes(params.get('visao'))
  const detail = Boolean(byStudent && f.classId && f.studentId)
  const set = (changes, options = { replace: true }) => setParams(withParams(params, changes), options)
  // Abrir um aluno fixa a turma dele; `all` devolve "Todas as turmas" na volta.
  const openStudent = (st) => set({ visao: 'aluno', turma: st.class_id, aluno: st.student_id, habilidade: '' }, { state: { all: !f.classId } })

  const classes = useAsync((signal) => listClasses(signal), { deps: [] })
  const classList = classes.data?.items ?? []
  const classOf = (id) => classList.find((c) => c.id === id)

  // Uma disciplina por vez. Sem escolha na URL, pula a que ainda não tem correção.
  const subjects = subjectTabs(classList, f.classId)
  const [tried, setTried] = useState('')
  const subject = activeSubject(subjects, f.subject || tried)

  // A resposta guarda o recorte que pediu: durante a carga de outro, a tela
  // não mostra os números do anterior com o rótulo do novo.
  const query = { period: f.period, subject, classId: f.classId, studentId: detail ? f.studentId : '' }
  const key = JSON.stringify([query, followed])
  const result = useAsync(async (signal) => {
    if (!subject) return null
    const [diagnosis, attention] = await Promise.all([
      getDiagnosis(query, signal),
      followed && !detail ? getAttention({ ...query, roster: true }, signal) : null,
    ])
    return { key, diagnosis, attention }
  }, { deps: [key, subject] })
  const last = result.data?.diagnosis
  const current = result.data?.key === key ? result.data : null
  const nextSubject = f.subject ? '' : nextSubjectToTry(subjects, subject, current?.diagnosis)
  useEffect(() => {
    if (nextSubject) setTried(nextSubject)
  }, [nextSubject])
  const data = nextSubject ? null : current
  const board = useMemo(() => skillBoard(data?.diagnosis, data?.attention), [data])

  const ongoing = useAsync((signal) => (followed ? listInterventions({ status: 'active' }, signal) : Promise.resolve(null)), { deps: [followed] })
  const [group, setGroup] = useState(null)
  const [view, setView] = useState({ q: '', order: 'urgencia' })
  const [recover, setRecover] = useState(null)
  const [register, setRegister] = useState(null)
  const [investigate, setInvestigate] = useState(null)
  const [evidence, setEvidence] = useState(null)
  const [notice, setNotice] = useState(null)

  const open = !detail && f.skill && data ? board.flagged.find((x) => x.skill_code === f.skill) : null
  const busy = recover ?? register ?? investigate ?? evidence ?? group
  const room = recover ? classOf(recover.class_id) : register ? classOf(register.class_id) : null
  const empty = data && !detail && data.diagnosis.skills.length === 0
  const error = classes.error ?? result.error

  // Os grupos esperam as turmas e as intervenções em andamento: sem elas, a
  // tela ofereceria criar o que já existe.
  const waiting = !classes.data || (ongoing.loading && !ongoing.data)
  const attention = data?.attention
  const groups = useMemo(() => (attention ? interventionGroups(attention, ongoing.data?.items, { onlyCritical: byStudent }) : []), [attention, ongoing.data, byStudent])
  const withRooms = (list) => list.map((g) => ({ ...g, klass: classOf(g.class_id) })).filter((g) => g.klass)
  // Link com ?criar=1 (Evolução histórica): abre a intervenção do grupo.
  const ask = params.get('criar') === '1' && Boolean(attention) && !waiting
  useEffect(() => {
    if (!ask) return
    if (canRegister && groups.length > 0) setGroup(withRooms(groups))
    else setNotice({ tone: 'info', text: `Nenhum aluno desta turma com dificuldade em ${subject} está sem intervenção.`, to: '/radar/intervencoes', link: 'Ver intervenções' })
    set({ criar: '' })
  }, [ask]) // eslint-disable-line react-hooks/exhaustive-deps
  const roster = attention ? rosterView(attention.roster ?? [], { ...view, onlyDifficulty: f.onlyDifficulty }) : []
  const pendingHref = href(`/radar/intervencoes/sem-intervencao?${withParams(new URLSearchParams(), { periodo: last?.period?.id, turma: f.classId, disciplina: subject })}`)
  const materials = hasModule(user, Module.materiais) && role !== 'administrador' ? href(`/materiais?subject=${encodeURIComponent(subject)}`) : ''
  const student = detail ? data?.diagnosis.students?.[0] : null
  const onExport = () => {
    const period = data.diagnosis.period?.name ?? ''
    if (detail) return downloadCSV(`diagnostico ${student.student_name ?? 'aluno'} ${subject} ${period}`, studentSkillRows(student, classOf(f.classId)?.name, subject))
    return downloadCSV(`diagnostico ${byStudent ? 'por aluno' : 'por habilidade'} ${subject} ${period}`,
      byStudent ? studentRows(roster, subject) : skillRows(board.flagged, subject))
  }

  return (
    <div className="pe pl dg">
      <RadarFilters
        period={{ value: f.period, data: last, onChange: (v) => set({ periodo: v }) }}
        classes={{ value: f.classId, options: classList.map((c) => ({ value: c.id, label: c.name })), onChange: (v) => set({ turma: v, aluno: '', habilidade: '' }) }}
        subject={{ always: true, value: subject, options: subjects, onChange: (v) => set({ disciplina: v || subject, habilidade: '' }) }}
        exporting={{ disabled: !data || empty || (detail && !student?.skills?.length), onExport, title: 'Baixar esta lista em planilha (CSV)' }} />
      {detail ? (
        <div className="dg-head">
          <div>
            <nav aria-label="Caminho" className="pe-crumbs">
              <Link to={{ search: withParams(params, { visao: 'atencao', aluno: '', ...(state?.all ? { turma: '' } : {}) }).toString() }}>Diagnóstico</Link> / <span className="pe-crumbs__here">Aluno</span>
            </nav>
            <h2 className="dg-name">{classOf(f.classId)?.students?.find((s) => s.id === f.studentId)?.name ?? data?.diagnosis.students?.[0]?.student_name ?? 'Aluno'}</h2>
            <p className="rd-muted">{classOf(f.classId)?.name}</p>
          </div>
        </div>
      ) : followed && (
        <div className="dg-toolbar">
          <div className="dg-seg" role="group" aria-label="Ver o diagnóstico">
            <button type="button" aria-pressed={!byStudent} onClick={() => set({ visao: '', aluno: '', habilidade: '', mostrar: '' })}>Por habilidade</button>
            <button type="button" aria-pressed={byStudent} onClick={() => set({ visao: 'atencao', aluno: '', habilidade: '' })}>Por aluno</button>
          </div>
        </div>
      )}

      {notice && <Banner tone={notice.tone} onClose={() => setNotice(null)}>{notice.text} <Link className="banner__inline" to={href(notice.to ?? '/radar/investigacoes')}>{notice.link ?? 'Ver investigações'}</Link></Banner>}

      <div className="dg-body" data-testid={`diagnosis-${detail ? 'aluno' : byStudent ? 'alunos' : 'habilidades'}`}>
        {(detail || !data || empty) && (
          <section className="pe-card dg-card" aria-label="Diagnóstico">
            {error && !data && <PanelError error={error} onRetry={classes.error ? classes.reload : result.reload} />}
            {!error && classes.data && subjects.length === 0 && <PanelEmpty message={f.classId ? 'Esta turma não tem disciplina vinculada a você.' : 'Nenhuma disciplina vinculada às suas turmas.'} />}
            {!error && !data && (!classes.data || subjects.length > 0) && <PanelLoading rows={5} label="Calculando o diagnóstico" />}
            {empty && <PanelEmpty message={`Ainda não há avaliação corrigida com habilidade BNCC em ${subject}. O diagnóstico aparece depois da correção.`} />}
            {data && detail && (
              <StudentSkills student={data.diagnosis.students?.[0]} onSkill={(code) => setEvidence({ skill: code, classId: f.classId, studentId: f.studentId })}
                onInvestigate={teacher ? (s) => setInvestigate({ ...s, class_id: f.classId, students: [{ student_id: f.studentId }] }) : null} />
            )}
          </section>
        )}
        {data && !detail && !empty && (byStudent
          ? <StudentBoard attention={attention} subject={subject} list={roster} view={view} onView={setView} onlyDifficulty={f.onlyDifficulty} onAll={() => set({ mostrar: '' })}
            groups={groups} interventions={ongoing.data?.items} waiting={waiting} href={href} pendingHref={pendingHref} onOpen={openStudent}
            onCreate={canRegister ? () => setGroup(withRooms(groups)) : null} onIntervene={canRegister ? (mine) => setGroup(withRooms(mine)) : null} />
          : <SkillBoard board={board} data={data} subject={subject} teacher={teacher} href={href} groups={groups} waiting={waiting} materials={materials} pendingHref={pendingHref}
            onCreate={canRegister ? () => setGroup(withRooms(groups)) : null} onStudents={() => set({ visao: 'atencao', aluno: '', habilidade: '' })}
            onOpen={(code) => set({ habilidade: code })} onEvidence={(code) => setEvidence({ skill: code, classId: f.classId })} />)}
      </div>

      {detail && <StudentRadar key={`radar|${f.classId}|${f.studentId}`} classId={f.classId} studentId={f.studentId} subject={subject} />}
      {detail && canRegister && classOf(f.classId) && (
        <ObservationsPanel key={`${f.classId}|${f.studentId}`} classId={f.classId} studentId={f.studentId}
          skills={(data?.diagnosis.students?.[0]?.skills ?? []).map((s) => s.skill_code)} />
      )}

      {open && !busy && (
        <SkillPanel key={open.skill_code} item={open} cut={data.diagnosis.small_sample} href={href} interventions={ongoing.data?.items} onClose={() => set({ habilidade: '' })}
          onStudent={openStudent} onEvidence={() => setEvidence({ skill: open.skill_code, classId: f.classId })}
          actions={{ register: canRegister ? setRegister : null, recover: teacher ? setRecover : null, investigate: teacher ? setInvestigate : null }} />
      )}
      {/* Link de uma habilidade que não pede ação: abre direto as questões. */}
      {!detail && f.skill && data && !open && !busy && (
        <EvidenceModal query={{ period: f.period, subject, classId: f.classId, skill: f.skill }} href={href} onClose={() => set({ habilidade: '' })} />
      )}
      {evidence && (
        <EvidenceModal query={{ period: f.period, subject, classId: evidence.classId, studentId: evidence.studentId, skill: evidence.skill }} href={href} onClose={() => setEvidence(null)} />
      )}
      {recover && room && (
        <RecoveryDialog skillCodes={[recover.skill_code]} description={recover.description} candidates={recoveryCandidates(recover, room.id)} klass={room}
          subject={subject} subjects={room.my_subjects ?? room.subjects ?? []} period={data?.diagnosis.period?.id ?? f.period}
          interventions={activeForSkill(ongoing.data?.items, room.id, recover.skill_code).filter((it) => it.can_manage)} onClose={() => setRecover(null)} />
      )}
      {register && room && (
        <InterventionDialog skillCode={register.skill_code} description={register.description} candidates={recoveryCandidates(register, room.id)} klass={room}
          subject={subject} subjects={room.my_subjects ?? room.subjects ?? []} period={data?.diagnosis.period?.id ?? f.period}
          teachers={room.teachers ?? []} onClose={() => setRegister(null)} />
      )}
      {group?.length > 0 && (
        <InterventionDialog groups={group} subject={subject} period={data?.diagnosis.period?.id ?? f.period} onClose={() => setGroup(null)}
          onCreated={(it) => {
            setGroup(null)
            setNotice({ tone: 'success', text: `Intervenção registrada em ${(it.skill_codes ?? []).join(', ')} para ${studentsCount(it.students?.length ?? 0)}.`, to: `/radar/intervencoes/${it.id}`, link: 'Abrir a intervenção' })
            ongoing.reload()
          }} />
      )}
      {investigate && (
        <StartInvestigationDialog skillCode={investigate.skill_code} description={investigate.description} subject={subject}
          klass={classOf(investigate.class_id)} studentIds={investigate.students.map((st) => st.student_id)}
          onClose={() => setInvestigate(null)} onStarted={(res) => { setInvestigate(null); set({ habilidade: '' }); setNotice(res) }} />
      )}
    </div>
  )
}

function withParams(params, changes) {
  const next = new URLSearchParams(params)
  for (const [k, v] of Object.entries(changes)) {
    if (v) next.set(k, v)
    else next.delete(k)
  }
  return next
}
