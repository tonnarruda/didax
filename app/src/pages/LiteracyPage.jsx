import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { request } from '../api/client.js'
import { Banner, Spinner } from '../components/ui.jsx'
import {
  activityStatusLabel,
  litField,
  literacyHome,
  literacySections,
  promptStatusLabel,
  submissionStatusLabel,
} from '../lib/literacy.js'

export default function LiteracyPage({ role }) {
  const student = role === 'aluno'
  const manager = role === 'coordenador' || role === 'diretor' || role === 'administrador'
  const canWrite = role === 'professor' || role === 'coordenador' || role === 'administrador'
  const canAccess = role === 'diretor' || role === 'coordenador' || role === 'administrador'
  const [params, setParams] = useSearchParams()
  const sections = literacySections(role)
  const home = literacyHome(role)
  const section = sections.some((item) => item.id === params.get('secao'))
    ? params.get('secao')
    : (manager && !params.get('secao') ? home : (params.get('secao') === 'visao-geral' && manager ? 'visao-geral' : home === 'visao-geral' && !params.get('secao') ? 'visao-geral' : (params.get('secao') || home)))
  const current = sections.find((item) => item.id === section)
  const [overview, setOverview] = useState(null)
  const [prompts, setPrompts] = useState([])
  const [rubrics, setRubrics] = useState([])
  const [activities, setActivities] = useState([])
  const [submissions, setSubmissions] = useState([])
  const [readings, setReadings] = useState([])
  const [topics, setTopics] = useState([])
  const [interventions, setInterventions] = useState([])
  const [progress, setProgress] = useState(null)
  const [classes, setClasses] = useState([])
  const [access, setAccess] = useState([])
  const [title, setTitle] = useState('')
  const [text, setText] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)

  async function load() {
    setLoading(true)
    try {
      const classData = await request('/v1/classes').catch(() => ({ items: [] }))
      setClasses(classData.items ?? [])
      if (manager) {
        setOverview(await request('/v1/literacy/overview').catch(() => null))
      }
      if (canAccess) {
        const acc = await request('/v1/literacy/access').catch(() => ({ teacher_ids: [] }))
        setAccess(acc.teacher_ids ?? [])
      }
      if (!student) {
        const [p, r, a, t, s, rd, iv] = await Promise.all([
          request('/v1/literacy/writing/prompts').catch(() => ({ items: [] })),
          request('/v1/literacy/rubrics').catch(() => ({ items: [] })),
          request('/v1/literacy/activities').catch(() => ({ items: [] })),
          request('/v1/literacy/enem/topics').catch(() => ({ items: [] })),
          request('/v1/literacy/writing/submissions').catch(() => ({ items: [] })),
          request('/v1/literacy/reading/activities').catch(() => ({ items: [] })),
          request('/v1/literacy/interventions').catch(() => ({ items: [] })),
        ])
        setPrompts(p.items ?? [])
        setRubrics(r.items ?? [])
        setActivities(a.items ?? [])
        setTopics(t.items ?? [])
        setSubmissions(s.items ?? [])
        setReadings(rd.items ?? [])
        setInterventions(iv.items ?? [])
      } else {
        const [a, s, t, rd] = await Promise.all([
          request('/v1/literacy/activities').catch(() => ({ items: [] })),
          request('/v1/literacy/writing/submissions').catch(() => ({ items: [] })),
          request('/v1/literacy/enem/topics').catch(() => ({ items: [] })),
          request('/v1/literacy/reading/activities').catch(() => ({ items: [] })),
        ])
        setActivities(a.items ?? [])
        setSubmissions(s.items ?? [])
        setTopics(t.items ?? [])
        setReadings(rd.items ?? [])
      }
      setProgress(await request('/v1/literacy/progress').catch(() => null))
      setError('')
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
  }, [role]) // eslint-disable-line react-hooks/exhaustive-deps

  async function run(action) {
    try {
      await action()
      setTitle('')
      setText('')
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  const classId = classes[0]?.id

  return (
    <div className="lit-module">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Letramento</h1>
          <p className="page-head__subtitle">
            {student ? 'Suas redações, leituras e evolução no ano.' : manager ? 'Visão geral da produção textual e da fluência leitora.' : 'Produção textual, fluência leitora e evolução da turma.'}
          </p>
        </div>
      </header>
      <nav className="lit-sections" aria-label="Seções do Letramento">
        <ul className="lit-sections__list">
          {manager ? (
            <li>
              <button type="button" className={`lit-sections__link${section === 'visao-geral' ? ' lit-sections__link--active' : ''}`} onClick={() => setParams({}, { replace: true })}>
                Visão geral
              </button>
            </li>
          ) : null}
          {sections.map((item) => (
            <li key={item.id}>
              <button
                type="button"
                className={`lit-sections__link${section === item.id ? ' lit-sections__link--active' : ''}`}
                onClick={() => setParams(item.id === home ? {} : { secao: item.id }, { replace: true })}
              >
                {item.label}
              </button>
            </li>
          ))}
        </ul>
      </nav>
      {loading ? <p role="status"><Spinner /> Carregando o Letramento…</p> : null}
      {error ? <Banner tone="error">{error}</Banner> : null}

      {section === 'visao-geral' && overview ? (
        <section className="card module-card">
          <h2 className="lit-section-title">Visão geral</h2>
          <p>{overview.classes} turmas · {overview.activities} atividades · {overview.submissions} produções · {overview.published} publicadas</p>
          {canAccess ? (
            <p>
              Professores liberados: {access.length === 0 ? 'todos' : access.join(', ')}
              {' '}
              <button type="button" className="pe-btn pe-btn--secondary" onClick={() => run(() => request('/v1/literacy/access', { method: 'PUT', body: { teacher_ids: [] } }))}>
                Liberar todos
              </button>
            </p>
          ) : null}
        </section>
      ) : null}

      {section === 'producao-textual' ? (
        <section className="card module-card">
          <h2 className="lit-section-title">{student ? 'Minhas redações' : 'Produção Textual'}</h2>
          {canWrite ? (
            <div className="pl-filters">
              <input value={title} onChange={(event) => setTitle(event.target.value)} placeholder="Título da proposta" aria-label="Título da proposta" />
              <button type="button" className="pe-btn pe-btn--primary" onClick={() => run(() => request('/v1/literacy/writing/prompts', { method: 'POST', body: { title: title || 'Nova proposta', genre: 'narrativa' } }))}>Criar proposta</button>
              <button type="button" className="pe-btn pe-btn--secondary" onClick={() => run(() => request('/v1/literacy/writing/prompts/generate', { method: 'POST', body: { theme: title || 'convívio' } }))}>Gerar com IA</button>
              <button type="button" className="pe-btn pe-btn--ghost" onClick={() => run(() => request('/v1/literacy/rubrics', { method: 'POST', body: { name: title || 'Rubrica da escola' } }))}>Criar rubrica</button>
            </div>
          ) : null}
          {student ? (
            <>
              <textarea value={text} onChange={(event) => setText(event.target.value)} rows={6} aria-label="Texto da redação" />
              <ul>
                {activities.map((item) => {
                  const id = litField(item, 'id')
                  const own = submissions.find((sub) => litField(sub, 'activity_id') === id || litField(sub, 'ActivityID') === id)
                  return (
                    <li key={id}>
                      Atividade {activityStatusLabel(litField(item, 'status'))}
                      {own ? ` · ${submissionStatusLabel(litField(own, 'status'))}` : null}
                      <button type="button" className="pe-btn pe-btn--primary" onClick={() => run(async () => {
                        const opened = await request('/v1/literacy/writing/submissions', { method: 'POST', body: { activity_id: id } })
                        const subId = litField(opened, 'id')
                        await request(`/v1/literacy/writing/submissions/${subId}/draft`, { method: 'PUT', body: { text } })
                        await request(`/v1/literacy/writing/submissions/${subId}/submit`, { method: 'POST', body: {} })
                      })}>Entregar</button>
                      {own && litField(own, 'status') === 'published' ? (
                        <button type="button" className="pe-btn pe-btn--secondary" onClick={() => run(() => request(`/v1/literacy/writing/submissions/${litField(own, 'id')}/rewrite`, { method: 'POST', body: {} }))}>Reescrever</button>
                      ) : null}
                    </li>
                  )
                })}
              </ul>
            </>
          ) : (
            <>
              <ul>
                {prompts.map((item) => {
                  const id = litField(item, 'id')
                  const status = litField(item, 'status')
                  return (
                    <li key={id}>
                      {litField(item, 'title')} · {promptStatusLabel(status)}
                      {canWrite && status !== 'approved' && status !== 'archived' ? (
                        <button type="button" className="pe-btn pe-btn--secondary" onClick={() => run(() => request(`/v1/literacy/writing/prompts/${id}/approve`, { method: 'POST', body: {} }))}>Aprovar</button>
                      ) : null}
                      {canWrite ? (
                        <button type="button" className="pe-btn pe-btn--ghost" onClick={() => run(() => request(`/v1/literacy/writing/prompts/${id}/copy`, { method: 'POST', body: {} }))}>Copiar</button>
                      ) : null}
                      {canWrite && status !== 'archived' ? (
                        <button type="button" className="pe-btn pe-btn--ghost" onClick={() => run(() => request(`/v1/literacy/writing/prompts/${id}/archive`, { method: 'POST', body: {} }))}>Arquivar</button>
                      ) : null}
                      {canWrite && status === 'approved' && classId ? (
                        <button type="button" className="pe-btn pe-btn--primary" onClick={() => run(async () => {
                          const created = await request('/v1/literacy/activities', { method: 'POST', body: { prompt_id: id, class_id: classId } })
                          await request(`/v1/literacy/activities/${litField(created, 'id')}/publish`, { method: 'POST', body: {} })
                        })}>Publicar para a turma</button>
                      ) : null}
                    </li>
                  )
                })}
              </ul>
              <ul>
                {rubrics.map((item) => {
                  const id = litField(item, 'id')
                  return (
                    <li key={id}>
                      {litField(item, 'name')} · versão {litField(item, 'version')}
                      {canWrite ? <button type="button" className="pe-btn pe-btn--ghost" onClick={() => run(() => request(`/v1/literacy/rubrics/${id}/versions`, { method: 'POST', body: {} }))}>Nova versão</button> : null}
                      {canWrite ? <button type="button" className="pe-btn pe-btn--ghost" onClick={() => run(() => request(`/v1/literacy/rubrics/${id}/duplicate`, { method: 'POST', body: {} }))}>Duplicar</button> : null}
                    </li>
                  )
                })}
              </ul>
              <ul>
                {activities.map((item) => {
                  const id = litField(item, 'id')
                  const status = litField(item, 'status')
                  return (
                    <li key={id}>
                      Atividade · {activityStatusLabel(status)}
                      {canWrite && status === 'published' ? (
                        <button type="button" className="pe-btn pe-btn--ghost" onClick={() => run(() => request(`/v1/literacy/activities/${id}/close`, { method: 'POST', body: {} }))}>Encerrar</button>
                      ) : null}
                    </li>
                  )
                })}
              </ul>
              <h3 className="lit-section-title">Correções</h3>
              <ul>
                {submissions.map((item) => {
                  const id = litField(item, 'id')
                  const status = litField(item, 'status')
                  return (
                    <li key={id}>
                      {litField(item, 'text') || 'Sem texto'} · {submissionStatusLabel(status)}
                      {canWrite && status === 'submitted' ? (
                        <button type="button" className="pe-btn pe-btn--secondary" onClick={() => run(() => request(`/v1/literacy/writing/submissions/${id}/correct`, { method: 'POST', body: {} }))}>Corrigir com IA</button>
                      ) : null}
                      {canWrite && (status === 'submitted' || status === 'corrected') ? (
                        <button type="button" className="pe-btn pe-btn--ghost" onClick={() => run(() => request(`/v1/literacy/writing/submissions/${id}/manual`, { method: 'POST', body: { feedback: 'Revise a pontuação.', score: 8 } }))}>Correção manual</button>
                      ) : null}
                      {canWrite && status === 'corrected' ? (
                        <button type="button" className="pe-btn pe-btn--primary" onClick={() => run(() => request(`/v1/literacy/writing/submissions/${id}/publish`, { method: 'POST', body: {} }))}>Publicar correção</button>
                      ) : null}
                      {canWrite && activities[0] ? (
                        <button type="button" className="pe-btn pe-btn--ghost" onClick={() => run(async () => {
                          const paper = await request(`/v1/literacy/activities/${litField(activities[0], 'id')}/students/${litField(item, 'student_id')}/submission`, { method: 'POST', body: {} })
                          await request(`/v1/literacy/writing/submissions/${litField(paper, 'id')}/upload`, { method: 'POST', body: { note: 'foto do caderno' } })
                          await request(`/v1/literacy/writing/submissions/${litField(paper, 'id')}/validate-transcription`, { method: 'POST', body: { text: 'Texto transcrito.' } })
                        })}>Envio em papel</button>
                      ) : null}
                    </li>
                  )
                })}
              </ul>
            </>
          )}
        </section>
      ) : null}

      {section === 'leitura' ? (
        <section className="card module-card">
          <h2 className="lit-section-title">{current?.label}</h2>
          {canWrite ? (
            <div className="pl-filters">
              <input value={title} onChange={(event) => setTitle(event.target.value)} placeholder="Título do texto" aria-label="Título do texto" />
              <textarea value={text} onChange={(event) => setText(event.target.value)} rows={4} aria-label="Texto de leitura" />
              <button type="button" className="pe-btn pe-btn--primary" onClick={() => run(async () => {
                const textItem = await request('/v1/literacy/reading/texts', { method: 'POST', body: { title: title || 'Texto de leitura', body: text || 'As crianças brincam no pátio.' } })
                const activity = await request('/v1/literacy/reading/activities', { method: 'POST', body: { text_id: litField(textItem, 'id'), class_id: classId } })
                await request(`/v1/literacy/reading/activities/${litField(activity, 'id')}/publish`, { method: 'POST', body: {} })
              })}>Publicar leitura</button>
            </div>
          ) : null}
          <ul>
            {readings.map((item) => {
              const id = litField(item, 'id')
              return (
                <li key={id}>
                  Leitura · {activityStatusLabel(litField(item, 'status'))}
                  {student ? (
                    <button type="button" className="pe-btn pe-btn--primary" onClick={() => run(async () => {
                      const attempt = await request(`/v1/literacy/reading/activities/${id}/attempts`, { method: 'POST', body: {} })
                      await request(`/v1/literacy/reading/attempts/${litField(attempt, 'id')}/finish`, { method: 'POST', body: { audio: 'li em voz alta', seconds: 42 } })
                    })}>Registrar leitura</button>
                  ) : null}
                </li>
              )
            })}
          </ul>
        </section>
      ) : null}

      {section === 'redacao-enem' ? (
        <section className="card module-card">
          <h2 className="lit-section-title">{current?.label}</h2>
          {canWrite ? (
            <div className="pl-filters">
              <input value={title} onChange={(event) => setTitle(event.target.value)} placeholder="Tema ENEM" aria-label="Tema ENEM" />
              <button type="button" className="pe-btn pe-btn--primary" onClick={() => run(async () => {
                const topic = await request('/v1/literacy/enem/topics', { method: 'POST', body: { title: title || 'Tema ENEM' } })
                if (classId) await request(`/v1/literacy/enem/topics/${litField(topic, 'id')}/use`, { method: 'POST', body: { class_id: classId } })
              })}>Criar tema</button>
            </div>
          ) : null}
          <ul>{topics.map((item) => <li key={litField(item, 'id')}>{litField(item, 'title')}</li>)}</ul>
        </section>
      ) : null}

      {section === 'evolucao' ? (
        <section className="card module-card">
          <h2 className="lit-section-title">{current?.label}</h2>
          <p>{progress ? `${progress.writing ?? 0} produções · ${progress.reading ?? 0} leituras` : 'A evolução aparece depois das primeiras atividades.'}</p>
          {!student ? (
            <>
              <h3 className="lit-section-title">Intervenções de letramento</h3>
              {canWrite && classId ? (
                <button type="button" className="pe-btn pe-btn--primary" onClick={() => run(() => request('/v1/literacy/interventions', { method: 'POST', body: { class_id: classId, student_id: 'e2044b82-8692-4d31-aa79-f8512774879b', skill: 'Fluência' } }))}>
                  Registrar intervenção
                </button>
              ) : null}
              <ul>{interventions.map((item) => <li key={litField(item, 'id')}>{litField(item, 'skill')} · {litField(item, 'status')}</li>)}</ul>
            </>
          ) : null}
        </section>
      ) : null}
    </div>
  )
}
