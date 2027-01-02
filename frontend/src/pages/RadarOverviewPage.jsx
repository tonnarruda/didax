import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'

import { downloadExecutivePDF, downloadReportPDF, getManagement } from '../api/analytics.js'
import { listClasses } from '../api/classes.js'
import { getPendingInterventionsTotal } from '../api/interventions.js'
import { getOverview } from '../api/radar.js'
import { IconAlert, IconArrowRight, IconBell, IconClasses, IconPlus, IconTrendUp } from '../components/icons/Icons.jsx'
import InfoTip from '../components/InfoTip.jsx'
import InterventionDialog from '../components/InterventionDialog.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import ClassAlerts from '../components/radar/ClassAlerts.jsx'
import { EffectList } from '../components/radar/EffectList.jsx'
import RadarFilters from '../components/radar/RadarFilters.jsx'
import SchoolNumbers from '../components/radar/SchoolNumbers.jsx'
import { Banner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useRole } from '../hooks/useRole.jsx'
import { initials } from '../lib/format.js'
import { explain } from '../lib/indicatorTerms.js'
import { classRows } from '../lib/management.js'
import { hasModule, Module } from '../lib/modules.js'
import { pendingHelp, studentsCount } from '../lib/pendingInterventions.js'
import { canRadar } from '../lib/radar.js'
import { actionTitle, codesText, effectSummary, gapText, periodWord, PRIORITY_TEXT, share, skillBar } from '../lib/radarOverview.js'
import { skillTopic } from '../lib/skillTopic.js'
import './ModulePages.css'
import './PlanEditorPage.css'
import './PlansListPage.css'
import './RadarOverviewPage.css'

const ACTIONS = 3
const GAPS = 5
const SKILLS = 5
const FACES = 3
const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

/**
 * Visão geral do Radar: quatro números, onde agir agora e o quadro das
 * habilidades e do que veio depois das intervenções. Tudo vem de uma resposta
 * só (/radar/overview), no período, turma e disciplina do cabeçalho. Escola
 * sem o Radar e a administração, que não vê dado de aluno, ficam com os
 * números de nota.
 */
export default function RadarOverviewPage() {
  const { user } = useAuth()
  useDocumentTitle('Radar pedagógico')
  const role = user?.role ?? 'professor'
  return role !== 'administrador' && hasModule(user, Module.radar)
    ? <Dashboard teacher={role === 'professor'} />
    : <SchoolOverview followed={role !== 'administrador'} />
}

function useFilters() {
  const [params, setParams] = useSearchParams()
  const set = (key, value) => setParams((old) => {
    const next = new URLSearchParams(old)
    if (value) next.set(key, value)
    else next.delete(key)
    return next
  }, { replace: true })
  return { period: params.get('periodo') ?? '', classId: params.get('turma') ?? '', subject: params.get('disciplina') ?? '', set }
}

function Dashboard({ teacher }) {
  const { user } = useAuth()
  const { href } = useRole()
  const f = useFilters()
  const [creating, setCreating] = useState(null)
  const [created, setCreated] = useState(null)
  const { data, error, loading, reload } = useAsync(
    (signal) => getOverview({ period: f.period, classId: f.classId, subject: f.subject }, signal), { deps: [f.period, f.classId, f.subject] })
  const classes = useAsync((signal) => listClasses(signal), { deps: [] })
  const klass = creating && (classes.data?.items ?? []).find((c) => c.id === creating.class_id)
  const reports = hasModule(user, Module.paineis)

  // Os filtros seguem para a tela que o número abre.
  const link = (path, extra = {}) => {
    const q = new URLSearchParams(extra)
    if (data) q.set('periodo', data.period.id)
    if (f.classId) q.set('turma', f.classId)
    if (f.subject) q.set('disciplina', f.subject)
    return href(`${path}?${q}`)
  }
  // O relatório executivo é da gestão e da escola toda; com filtro, ou para o
  // professor, sai o relatório por turma no mesmo recorte.
  const onExport = () => (!teacher && !f.classId && !f.subject && !/^\d{4}$/.test(data.period.id)
    ? downloadExecutivePDF(data.period.id)
    : downloadReportPDF('turma', { period: data.period.id, classId: f.classId, subject: f.subject }))
  const year = data?.periods.find((p) => /^\d{4}$/.test(p.id))
  const noData = data?.pending.state === 'insufficient_data'

  return (
    <div className="pe pl ov">
      <RadarFilters
        period={{ value: f.period, data, onChange: (v) => f.set('periodo', v) }}
        classes={{ value: f.classId, options: (data?.options.classes ?? []).map((c) => ({ value: c.id, label: c.label })), onChange: (v) => f.set('turma', v) }}
        subject={{ value: f.subject, options: data?.options.subjects ?? [], onChange: (v) => f.set('disciplina', v) }}
        exporting={reports && { disabled: !data, onExport, title: 'Baixar o relatório em PDF' }} />

      {created && (
        <Banner tone="success" onClose={() => setCreated(null)}>
          Intervenção registrada em {created.skill} para {studentsCount(created.students)} de {created.className}.{' '}
          <Link className="banner__inline" to={href(`/radar/intervencoes/${created.id}`)}>Abrir a intervenção</Link>
        </Banner>
      )}
      {error && !data && <section className="pe-card"><PanelError error={error} onRetry={reload} /></section>}
      {error && data && <Banner tone="error">Não foi possível atualizar. <button type="button" className="banner__inline" onClick={reload}>Tentar de novo</button></Banner>}
      {!data && !error && <section className="pe-card"><PanelLoading rows={6} label="Carregando a visão geral" /></section>}
      {noData && year && data.period.id !== year.id && (
        <p className="ov-hint" role="status">
          Ainda não há avaliações corrigidas suficientes neste período.
          <button type="button" className="rd-link rd-link--btn" onClick={() => f.set('periodo', year.id)}>Ver o ano todo</button>
        </p>
      )}
      {data && (
        <div className="ov-body" aria-busy={loading}>
          <Numbers data={data} none={noData} link={link} />
          <div className="ov-grid">
            <ActionPanel data={data} teacher={teacher} link={link} href={href}
              onCreate={classes.data ? (a) => { setCreated(null); setCreating(a) } : null} />
            <VisualPanel data={data} link={link} history={canRadar(user, 'evolucao') ? link('/radar/evolucao') : ''} />
          </div>
        </div>
      )}

      {creating && klass && (
        <InterventionDialog skillCode={creating.skill_code} description={creating.description} period={data.period.id}
          candidates={creating.students.map((st) => ({ ...st, status: 'difficulty' }))} klass={klass}
          subject={creating.subject} subjects={klass.my_subjects ?? klass.subjects ?? []} teachers={klass.teachers ?? []}
          onClose={() => setCreating(null)}
          onCreated={(it) => {
            setCreated({ id: it.id, skill: creating.skill_code, students: it.students?.length ?? 0, className: klass.name })
            setCreating(null)
            reload()
          }} />
      )}
    </div>
  )
}

// ---- Os quatro números ------------------------------------------------------

function Card({ title, tip, icon, tone = '', testid, children }) {
  return (
    <section className={`ov-kpi${tone && ` ov-kpi--${tone}`}`} aria-label={title} data-testid={testid}>
      <header className="ov-kpi__head">
        <h2>{title}</h2>
        {tip && <InfoTip label={title} text={tip} />}
        {icon && <span className="ov-kpi__icon" aria-hidden="true">{icon}</span>}
      </header>
      {children}
    </section>
  )
}

function Numbers({ data, none, link }) {
  const [open, setOpen] = useState(false)
  const { pending: p, effect: e } = data
  const pct = share(p.students_in_difficulty, p.students_conclusive)
  const after = effectSummary(e)
  return (
    <div className="ov-kpis" data-testid="radar-numbers">
      <Card title="Alunos que precisam de ajuda" tip={explain('difficulty', { criteria: p.criteria })} testid="kpi-help">
        <div className="ov-kpi__ring">
          <div>
            <p className="ov-kpi__value">{p.students_in_difficulty > 0
              ? <Link className="ov-kpi__open" to={link('/radar/diagnostico', { visao: 'atencao' })} aria-label={`${studentsCount(p.students_in_difficulty)} que precisam de ajuda: ver a lista`}><strong>{p.students_in_difficulty}</strong></Link>
              : <strong>{none ? '—' : 0}</strong>}{!none && <span>/ {p.students_conclusive} avaliados ({pct}%)</span>}</p>
            <p className="ov-kpi__sub">{none ? 'Faltam avaliações corrigidas' : PRIORITY_TEXT[data.priority] ?? 'Nenhuma dificuldade identificada'}</p>
          </div>
          {!none && <Ring pct={pct} />}
        </div>
        <div className="ov-kpi__foot">
          {data.new_this_week > 0 && <span className="ov-chip ov-chip--warn"><IconAlert /> +{data.new_this_week} esta semana</span>}
        </div>
      </Card>

      <Card title="Sem intervenção iniciada" tip={pendingHelp(p.criteria)} tone={p.students > 0 ? 'alert' : ''} icon={<IconBell />} testid="kpi-pending">
        <p className="ov-kpi__value">
          <strong>{none ? '—' : p.students}</strong>
          {p.students > 0 && <Link className="ov-chip ov-chip--alert" to={link('/radar/intervencoes/sem-intervencao')}>Crítico · {p.can_create ? 'Criar ação' : 'Ver alunos'}</Link>}
        </p>
        <p className="ov-kpi__sub">{p.students > 0 ? codesText(p.skills) : none ? 'Aparece com o diagnóstico' : 'Ninguém esperando'}</p>
        {p.students > 0 && <p className="ov-kpi__sub">Risco de defasagem acumulada</p>}
      </Card>

      <Card title="Em intervenção" icon={<span className={`ov-switch${e.active > 0 ? ' ov-switch--on' : ''}`} />} testid="kpi-active">
        <p className="ov-kpi__value"><strong>{e.students_active}</strong></p>
        <p className="ov-kpi__sub">{e.active === 0 ? 'Nenhuma em andamento' : `Em progresso${e.stalled > 0 ? ` · ${plural(e.stalled, 'parada', 'paradas')} há mais de 21 dias` : ''}`}</p>
        <div className="ov-kpi__foot">
          {e.active > 0 && <button type="button" className="ov-chip ov-chip--info" onClick={() => setOpen(true)}><IconClasses /> {plural(e.classes_active, 'turma acompanhada', 'turmas acompanhadas')}</button>}
        </div>
      </Card>

      <Card title="Evolução pós-intervenção" icon={<IconTrendUp />} tone="good" testid="kpi-effect"
        tip="Compara cada aluno, em cada habilidade, antes e depois da intervenção concluída. Mostra o que mudou depois, não prova o motivo. Meta: sair da dificuldade pelo critério da escola.">
        <p className="ov-kpi__value"><strong>{after ? `${after.pct}%` : '—'}</strong>{after && <span className="ov-kpi__unit">de eficácia</span>}</p>
        <p className="ov-kpi__sub">{after ? after.text : 'Aparece quando uma intervenção for concluída'}</p>
        {after && (
          <>
            <div className="ov-split" aria-hidden="true">
              {after.groups.filter((g) => g.n > 0).map((g) => <span key={g.id} className={`rd-split__${g.id}`} style={{ flexGrow: g.n }} />)}
            </div>
            <p className={`ov-kpi__goal${after.reached > 0 ? ' ov-kpi__goal--ok' : ''}`}>{after.goal}</p>
          </>
        )}
      </Card>
      {open && <EffectList data={e} open={{ kind: 'state' }} onClose={() => setOpen(false)} />}
    </div>
  )
}

/** Anel de uma medida só: r = 15,9155 faz a volta valer 100. */
function Ring({ pct }) {
  return (
    <svg className="ov-ring" viewBox="0 0 40 40" aria-hidden="true">
      <circle className="ov-ring__track" cx="20" cy="20" r="15.9155" />
      {pct > 0 && <circle className="ov-ring__mark" cx="20" cy="20" r="15.9155" strokeDasharray={`${pct} ${100 - pct}`} transform="rotate(-90 20 20)" />}
      <text x="20" y="20">{pct}%</text>
    </svg>
  )
}

// ---- Onde agir hoje ---------------------------------------------------------

function ActionPanel({ data, teacher, link, href, onCreate }) {
  const [allGaps, setAllGaps] = useState(false)
  const { actions, gaps, pending } = data
  const shown = actions.slice(0, ACTIONS)
  const gapClasses = new Set(gaps.map((g) => g.class_id)).size
  return (
    <section className="pe-card ov-panel" aria-labelledby="ov-actions" data-testid="radar-actions">
      <header>
        <h2 className="rd-title" id="ov-actions">Painel de Ação Imediata (Onde agir hoje)</h2>
        <p className="rd-muted">Ações prioritárias recomendadas{actions.length > 0 && ` · ${plural(actions.length, 'urgência crítica', 'urgências críticas')}`}</p>
      </header>
      {actions.length === 0 && (
        <p className="ov-empty">{pending.state === 'insufficient_data' ? 'As ações aparecem quando houver avaliações corrigidas com habilidades BNCC.' : 'Nenhum aluno com dificuldade está sem intervenção.'}</p>
      )}
      {shown.length > 0 && (
        <ul className="ov-actions">
          {shown.map((a) => {
            const n = a.students.length
            return (
              <li key={`${a.skill_code}|${a.class_id}|${a.subject}`} className="ov-action">
                <div className="ov-action__text">
                  <span className="ov-tag">{[a.class_name, a.subject, `BNCC ${a.skill_code}`].filter(Boolean).join(' · ')}</span>
                  <strong>{actionTitle(a)}</strong>
                  {a.description && <span className="ov-action__desc" title={a.description}>{a.description}</span>}
                  <span className="ov-action__risk">
                    <span className="ov-meter" aria-hidden="true"><span className={a.severe > 0 ? 'ov-fill--bad' : 'ov-fill--warn'} style={{ width: `${share(n, a.enrolled)}%` }} /></span>
                    <span>{n}/{a.enrolled} em risco</span>
                  </span>
                </div>
                <ul className="ov-faces" aria-label="Alunos">
                  {a.students.slice(0, FACES).map((st) => <li key={st.student_id} title={st.student_name}><span aria-hidden="true">{initials(st.student_name) || '?'}</span><span className="sr-only">{st.student_name || 'Aluno sem nome'}</span></li>)}
                  {n > FACES && <li>+{n - FACES}</li>}
                </ul>
                {pending.can_create
                  ? <button type="button" className="pe-btn pe-btn--primary" disabled={!onCreate} onClick={() => onCreate(a)} aria-label={`Criar intervenção em ${a.skill_code} para ${a.class_name}`}><IconPlus /> Criar Intervenção</button>
                  : <Link className="pe-btn pe-btn--secondary" to={`${link('/radar/intervencoes/sem-intervencao')}#${a.skill_code}`} aria-label={`Ver alunos de ${a.class_name} em ${a.skill_code}`}>Ver alunos</Link>}
              </li>
            )
          })}
        </ul>
      )}
      {actions.length > ACTIONS && <Link className="rd-link ov-all" to={link('/radar/intervencoes/sem-intervencao')}>Ver as {actions.length} ações</Link>}

      {gaps.length > 0 && (
        <div className="ov-gaps" data-testid="radar-gaps">
          <h3>Gargalos de diagnóstico (Sem dados neste {periodWord(data.period)}) <span className="ov-tag">{plural(gapClasses, 'turma', 'turmas')}</span></h3>
          <ul>
            {(allGaps ? gaps : gaps.slice(0, GAPS)).map((g) => {
              const where = `${g.class_name} · ${g.subject}`
              return (
                <li key={`${g.class_id}|${g.subject}`}>
                  <span className="ov-tag">{where}</span>
                  <span className="ov-gaps__why">{gapText(g.kind, data.period)}</span>
                  {teacher
                    ? <Link className="pe-btn pe-btn--secondary" aria-label={`Agendar avaliação de ${where}`} to={href(`/avaliacoes/novo?turma=${encodeURIComponent(g.class_id)}&disciplina=${encodeURIComponent(g.subject)}`)}>Agendar avaliação</Link>
                    : <Link className="pe-btn pe-btn--secondary" aria-label={`Ver a turma ${where}`} to={href(`/turmas/${encodeURIComponent(g.class_id)}`)}>Ver turma</Link>}
                </li>
              )
            })}
          </ul>
          {gaps.length > GAPS && <button type="button" className="rd-more" aria-expanded={allGaps} onClick={() => setAllGaps(!allGaps)}>{allGaps ? 'Ver menos' : `Ver os ${gaps.length} gargalos`}</button>}
        </div>
      )}
    </section>
  )
}

// ---- Quadro visual ----------------------------------------------------------

function VisualPanel({ data, link, history }) {
  const [open, setOpen] = useState(null)
  const after = effectSummary(data.effect)
  const rest = data.skills.length - SKILLS
  return (
    <section className="pe-card ov-panel" aria-labelledby="ov-visual">
      <h2 className="rd-title" id="ov-visual">Visão Analítica &amp; Diagnóstico Visual</h2>

      <div className="ov-box" data-testid="radar-skills">
        <h3>Habilidades mais críticas (BNCC)</h3>
        {data.skills.length === 0 && <p className="rd-muted">{data.pending.state === 'insufficient_data' ? 'Aparecem quando houver avaliações corrigidas com habilidades BNCC.' : 'Nenhuma habilidade com dificuldade identificada neste período.'}</p>}
        {data.skills.length > 0 && (
          <>
            <ul className="ov-skills">
              {data.skills.slice(0, SKILLS).map((s) => {
                const bar = skillBar(s)
                const tone = s.severe > 0 ? 'bad' : 'warn'
                return (
                  <li key={s.skill_code}>
                    <Link to={link('/radar/diagnostico', { habilidade: s.skill_code })} title={`${s.description ?? s.skill_code}. ${bar.text}`}>
                      <span className="ov-skills__name"><b>{s.skill_code}</b> {skillTopic(s.description)}{s.subject && ` (${s.subject})`}</span>
                      <span className={`ov-skills__n ov-text--${tone}`}>{studentsCount(s.students)}</span>
                      <span className="ov-skills__bar" aria-hidden="true">
                        <span className="ov-fill--ok" style={{ width: `${bar.ok}%` }} /><span className={`ov-fill--${tone}`} style={{ width: `${bar.hit}%` }} />
                      </span>
                      <span className="sr-only">{bar.text}</span>
                    </Link>
                  </li>
                )
              })}
            </ul>
            <p className="ov-key" aria-hidden="true">
              <span><i className="ov-fill--ok" />Sem dificuldade</span><span><i className="ov-fill--bad" /><i className="ov-fill--warn" />Com dificuldade</span><span><i className="ov-fill--none" />Falta avaliar</span>
            </p>
          </>
        )}
        {rest > 0 && <Link className="rd-link ov-all" to={link('/radar/diagnostico')}>Outros temas ({rest})</Link>}
      </div>

      <div className="ov-box ov-box--foot" data-testid="radar-effect">
        <h3>Eficiência das Intervenções</h3>
        {!after && <p className="rd-muted">O antes e depois aparece quando uma intervenção for concluída.</p>}
        {after && (
          <div className="ov-effect">
            <Donut groups={after.groups} />
            <ul className="rd-legend">
              {after.groups.map((g) => (
                <li key={g.id}>
                  <button type="button" disabled={g.n === 0} onClick={() => setOpen({ kind: 'result', title: g.label, ids: g.ids })} aria-label={`${g.label}: ${g.pct}%, ${plural(g.n, 'resultado', 'resultados')}`}>
                    <span className={`rd-legend__key rd-split__${g.id}`} aria-hidden="true" />{g.label}<strong>{g.pct}%</strong>
                  </button>
                </li>
              ))}
            </ul>
          </div>
        )}
        {history && <Link className="ov-box__link" to={history}>Ver evolução das turmas por bimestre <IconArrowRight /></Link>}
      </div>
      {open && <EffectList data={data.effect} open={open} onClose={() => setOpen(null)} />}
    </section>
  )
}

/** Rosca das três partes; o número de cada uma está na legenda, ao lado. */
function Donut({ groups }) {
  const parts = groups.filter((g) => g.n > 0)
  const total = parts.reduce((sum, g) => sum + g.n, 0)
  const gap = parts.length > 1 ? 1 : 0
  let start = 0
  return (
    <svg className="ov-donut" viewBox="0 0 40 40" aria-hidden="true">
      {parts.map((g) => {
        const size = (g.n / total) * 100
        const at = start
        start += size
        return <circle key={g.id} className={`ov-donut__${g.id}`} cx="20" cy="20" r="15.9155" strokeDasharray={`${size - gap} ${100 - size + gap}`} strokeDashoffset={-at} transform="rotate(-90 20 20)" />
      })}
    </svg>
  )
}

// ---- Sem o Radar, ou administração -------------------------------------------

function SchoolOverview({ followed }) {
  const { user } = useAuth()
  const { href } = useRole()
  const f = useFilters()
  const school = useAsync((signal) => getManagement(f.period, signal), { deps: [f.period] })
  const pending = useAsync((signal) => (followed ? getPendingInterventionsTotal(signal) : Promise.resolve(null)), { deps: [followed] })
  const { data, error, reload } = school
  const rows = classRows(data)
  return (
    <div className="pe pl ov">
      <RadarFilters period={{ value: f.period, data, onChange: (v) => f.set('periodo', v) }}
        exporting={{ disabled: !data, onExport: () => downloadExecutivePDF(data.period.id), title: 'Baixar o relatório em PDF' }} />
      {error && !data
        ? <section className="pe-card"><PanelError error={error} onRetry={reload} /></section>
        : (
          <>
            <SchoolNumbers school={school} pending={pending.data} flagged={rows.length} />
            <ClassAlerts rows={rows} school={school} radarOn={canRadar(user, 'diagnostico')} href={href} />
          </>
        )}
    </div>
  )
}
