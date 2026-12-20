import { useCallback, useEffect, useState } from 'react'
import { Link, useParams, useSearchParams } from 'react-router-dom'
import { request } from '../api/client.js'
import { Tabs } from '../components/Tabs.jsx'
import { Banner, Button, Empty, Field, List, Loading, Modal } from '../components/ui.jsx'
import {
  canGradeCorrections,
  canSeeCorrectionQueue,
  correctionDetailTabs,
  correctionStatusLabel,
  scanReasonLabel,
  scanStatusLabel,
} from '../lib/corrections.js'

export default function CorrectionDetailPage({ role, support }) {
  const { id } = useParams()
  const [params, setParams] = useSearchParams()
  const queue = canSeeCorrectionQueue(role, support)
  const grade = canGradeCorrections(role, support)
  const [exam, setExam] = useState(null)
  const [items, setItems] = useState([])
  const [current, setCurrent] = useState(null)
  const [byQuestion, setByQuestion] = useState([])
  const [questionIndex, setQuestionIndex] = useState(0)
  const [batch, setBatch] = useState(null)
  const [pages, setPages] = useState([])
  const [scores, setScores] = useState({})
  const [feedback, setFeedback] = useState('')
  const [qrText, setQrText] = useState('')
  const [studentId, setStudentId] = useState('')
  const [students, setStudents] = useState([])
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [loading, setLoading] = useState(true)

  const load = useCallback(async () => {
    const examData = await request(`/v1/assessments/${id}`)
    const listed = await request(`/v1/corrections?assessment_id=${id}`)
    setExam(examData)
    setItems(listed.corrections ?? [])
    if (grade) {
      const batches = await request(`/v1/assessments/${id}/scan-batches`)
      const first = (batches.items ?? [])[0]
      if (first) {
        const detail = await request(`/v1/scan-batches/${first.id}`)
        setBatch(detail)
        setPages(detail.pages ?? [])
      }
      const studentData = await request('/v1/school/students')
      setStudents(studentData.items ?? [])
      if ((studentData.items ?? [])[0]) setStudentId(studentData.items[0].id)
    }
  }, [grade, id])

  useEffect(() => {
    if (!grade) return undefined
    let cancelled = false
    async function loadQuestion() {
      try {
        const question = await request(`/v1/corrections/by-question?assessment_id=${id}&item_index=${questionIndex}`)
        if (!cancelled) setByQuestion(question.items ?? [])
      } catch (err) {
        if (!cancelled) setError(err.message)
      }
    }
    loadQuestion()
    return () => { cancelled = true }
  }, [grade, id, questionIndex])

  useEffect(() => {
    if (!queue) {
      setLoading(false)
      return undefined
    }
    let cancelled = false
    async function boot() {
      setLoading(true)
      try {
        await load()
        if (!cancelled) setError('')
      } catch (err) {
        if (!cancelled) setError(err.message)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    boot()
    return () => { cancelled = true }
  }, [load, queue])

  async function openCorrection(correctionId) {
    try {
      const data = await request(`/v1/corrections/${correctionId}`)
      setCurrent(data)
      const next = {}
      for (const [index, item] of (data.items ?? []).entries()) next[index] = String(item.score ?? 0)
      setScores(next)
      setFeedback(data.feedback ?? '')
      setNotice('')
    } catch (err) {
      setError(err.message)
    }
  }

  async function suggest() {
    try {
      const data = await request(`/v1/corrections/${current.id}/feedback`, { method: 'POST', body: {} })
      setCurrent(data)
      setNotice('A IA sugeriu um comentário. A nota final continua com você.')
    } catch (err) {
      setError(err.message)
    }
  }

  async function saveGrade(event) {
    event.preventDefault()
    try {
      const payload = {
        feedback,
        items: (current.items ?? []).map((item, index) => ({
          index,
          score: Number(scores[index] ?? item.score ?? 0),
          feedback: item.feedback ?? '',
        })),
      }
      const data = await request(`/v1/corrections/${current.id}/grade`, { method: 'POST', body: payload })
      setCurrent(data)
      setNotice('Correção concluída.')
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  async function startBatch() {
    try {
      const created = await request(`/v1/assessments/${id}/scan-batches`, { method: 'POST', body: {} })
      const detail = await request(`/v1/scan-batches/${created.id}`)
      setBatch(detail)
      setPages(detail.pages ?? [])
    } catch (err) {
      setError(err.message)
    }
  }

  async function sendFile(event) {
    event.preventDefault()
    const file = event.target.file.files[0]
    if (!file || !batch) return
    const body = new FormData()
    body.append('file', file)
    body.append('qr_text', qrText)
    body.append('readable', file.name.toLowerCase().includes('ilegivel') ? 'false' : 'true')
    try {
      const response = await fetch(`/v1/scan-batches/${batch.id}/files`, { method: 'POST', body, credentials: 'include' })
      if (!response.ok) {
        const data = await response.json().catch(() => ({}))
        throw new Error(data.error?.message || 'Não foi possível enviar a folha.')
      }
      const detail = await request(`/v1/scan-batches/${batch.id}`)
      setPages(detail.pages ?? [])
      event.target.reset()
    } catch (err) {
      setError(err.message)
    }
  }

  async function reviewPage(pageId) {
    try {
      await request(`/v1/scan-pages/${pageId}/review`, { method: 'POST', body: { student_id: studentId } })
      const detail = await request(`/v1/scan-batches/${batch.id}`)
      setPages(detail.pages ?? [])
    } catch (err) {
      setError(err.message)
    }
  }

  async function reprocessPage(pageId) {
    try {
      await request(`/v1/scan-pages/${pageId}/reprocess`, { method: 'POST', body: {} })
      const detail = await request(`/v1/scan-batches/${batch.id}`)
      setPages(detail.pages ?? [])
    } catch (err) {
      setError(err.message)
    }
  }

  async function discardPage(pageId) {
    try {
      await request(`/v1/scan-pages/${pageId}/discard`, { method: 'POST', body: {} })
      const detail = await request(`/v1/scan-batches/${batch.id}`)
      setPages(detail.pages ?? [])
    } catch (err) {
      setError(err.message)
    }
  }

  if (!queue) {
    return <Empty title="Sem permissão" text="A correção fica com professor e coordenação." />
  }
  if (loading) return <Loading text="Carregando entregas…" />
  if (!exam) return <Empty title="Avaliação não encontrada" text="Volte para a fila e escolha outra prova." />

  const tabs = correctionDetailTabs(grade)
  const tab = tabs.some((item) => item.id === params.get('aba')) ? params.get('aba') : 'alunos'
  const pendingOpen = items.filter((item) => item.status !== 'graded').length

  return (
    <div className="pe co ac">
      <nav aria-label="Caminho" className="pe-crumbs">
        <Link to="/correcoes">Correções</Link> / <span className="pe-crumbs__here">{exam.title}</span>
      </nav>
      <header className="ac-head">
        <div className="ac-head__main">
          <h1 className="co-title">{exam.title}</h1>
          <div className="ac-head__meta">
            <span>{items.length} {items.length === 1 ? 'entrega' : 'entregas'} · {pendingOpen} a corrigir</span>
          </div>
        </div>
        {grade ? (
          <div className="ac-head__actions">
            <button type="button" className="pe-btn pe-btn--primary" onClick={() => setParams({ aba: 'folhas' }, { replace: true })}>
              Enviar fotos das provas
            </button>
          </div>
        ) : null}
      </header>
      {error ? <Banner tone="error">{error}</Banner> : null}
      {notice ? <Banner>{notice}</Banner> : null}

      <div className="pl-tabs-row">
        <Tabs
          tabs={tabs.map((item) => ({ ...item, count: item.id === 'discursivas' ? pendingOpen : item.id === 'folhas' ? pages.filter((page) => page.status === 'needs_review' || page.status === 'duplicate').length : undefined }))}
          active={tab}
          onChange={(next) => setParams(next === 'alunos' ? {} : { aba: next }, { replace: true })}
          idPrefix="ac"
          label="Correção da turma"
          panels={false}
          className="pe-tabs pl-tabs"
        />
      </div>

      {tab === 'alunos' ? (
        items.length === 0 ? (
          <div className="pl-empty">
            <div className="pl-empty__text">
              <h2 className="pl-empty__title">Nenhum aluno recebeu esta avaliação nesta turma</h2>
              <p className="pl-empty__desc">Quando o aluno enviar ou a folha for lida, ela aparece aqui.</p>
            </div>
          </div>
        ) : (
          <section className="pe-card ac-roster" aria-label="Alunos">
            <ul className="ac-list">
              {items.map((item) => (
                <li key={item.id} className="ac-row">
                  <div className="ac-row__who">
                    <strong>{item.student_name || 'Aluno'}</strong>
                    <span>{correctionStatusLabel(item.status)}</span>
                  </div>
                  <span className="ac-row__score">{item.score != null ? `Nota ${item.score}` : '—'}</span>
                  <div className="ac-row__action">
                    <button type="button" className="btn btn--ghost" onClick={() => openCorrection(item.id)}>
                      {item.status === 'graded' ? 'Ver' : 'Abrir'}
                    </button>
                  </div>
                </li>
              ))}
            </ul>
          </section>
        )
      ) : null}

      {current ? (
        <Modal
          title={`${exam.title} — ${current.student_name || 'aluno'}`}
          onClose={() => setCurrent(null)}
          footer={(
            <>
              <button className="btn btn--ghost" type="button" onClick={() => setCurrent(null)}>
                {grade ? 'Cancelar' : 'Fechar'}
              </button>
              {grade ? (
                <button className="btn btn--primary" type="submit" form="grade-form">Salvar correção</button>
              ) : null}
            </>
          )}
        >
          <form id="grade-form" className="module-form" onSubmit={saveGrade}>
            <section>
              <h3 className="module-section-title">{current.status === 'graded' ? 'Prova corrigida' : 'Correção para revisar'}</h3>
              {(current.items ?? []).map((item, index) => (
                <div key={`${current.id}-${index}`} className="correction-question">
                  <strong>Questão {index + 1}</strong>
                  <p>{item.prompt}</p>
                  <div className="correction-student-answer">
                    <strong>Resposta do aluno</strong>
                    <p>{item.student_answer || 'Em branco'}</p>
                  </div>
                  {grade ? (
                    <Field
                      id={`score-${index}`}
                      label={`Nota (máx. ${item.points})`}
                      type="number"
                      min="0"
                      max={item.points}
                      step="0.5"
                      value={scores[index] ?? ''}
                      onChange={(event) => setScores((prev) => ({ ...prev, [index]: event.target.value }))}
                    />
                  ) : (
                    <p>Nota: {item.score}</p>
                  )}
                </div>
              ))}
            </section>
            {grade ? (
              <>
                {current.suggested_feedback ? <Banner>Sugestão da IA: {current.suggested_feedback}</Banner> : null}
                <Field id="correction-feedback" label="Comentário final" value={feedback} onChange={(event) => setFeedback(event.target.value)} />
                <Button type="button" ghost onClick={suggest}>Sugerir comentário</Button>
              </>
            ) : current.feedback ? <p>{current.feedback}</p> : null}
          </form>
        </Modal>
      ) : null}

      {tab === 'discursivas' && !grade ? (
        <div className="pl-empty">
          <div className="pl-empty__text">
            <h2 className="pl-empty__title">A coordenação acompanha as discursivas</h2>
            <p className="pl-empty__desc">A correção fica com o professor da turma.</p>
          </div>
        </div>
      ) : null}

      {tab === 'discursivas' && grade ? (
        <section className="pe-card">
          <h2>Correção por questão</h2>
          <label className="field" htmlFor="question-index">
            <span>Questão</span>
            <select id="question-index" value={questionIndex} onChange={(event) => setQuestionIndex(Number(event.target.value))}>
              {(exam.items ?? []).map((item, index) => (
                <option key={item.prompt + index} value={index}>Questão {index + 1}</option>
              ))}
            </select>
          </label>
          {byQuestion.length === 0 ? (
            <Empty title="Nenhuma resposta nesta questão" text="As entregas aparecem aqui depois do envio." />
          ) : (
            <List
              items={byQuestion.map((item) => ({ ...item, id: item.correction_id }))}
              renderItem={(item) => (
                <button type="button" className="row-link" onClick={() => openCorrection(item.correction_id)}>
                  <strong>{item.student_name || 'Aluno'}</strong>
                  <span>{item.answer || 'Em branco'} · nota {item.score}</span>
                </button>
              )}
            />
          )}
        </section>
      ) : null}

      {tab === 'folhas' && grade ? (
        <section className="pe-card">
          <h2>Folhas fotografadas</h2>
          {!batch ? <Button type="button" onClick={startBatch}>Abrir lote</Button> : (
            <>
              <form onSubmit={sendFile}>
                <label className="field" htmlFor="scan-file">
                  <span>Folha</span>
                  <input id="scan-file" name="file" type="file" accept="image/*,.pdf" required />
                </label>
                <Field id="scan-qr" label="QR da folha" value={qrText} onChange={(event) => setQrText(event.target.value)} />
                <Button type="submit">Enviar folha</Button>
              </form>
              {pages.length === 0 ? (
                <Empty title="Nenhuma folha neste lote" text="Envie a foto da folha com o QR." />
              ) : (
                <List
                  items={pages}
                  renderItem={(page) => (
                    <div className="row-link">
                      <strong>{page.filename}</strong>
                      <span>{scanStatusLabel(page.status)}{page.reason ? ` · ${scanReasonLabel(page.reason)}` : ''}</span>
                      {page.status === 'needs_review' || page.status === 'duplicate' ? (
                        <div className="actions">
                          {page.reason === 'unidentified' ? (
                            <label className="field" htmlFor={`student-${page.id}`}>
                              <span>Aluno</span>
                              <select id={`student-${page.id}`} value={studentId} onChange={(event) => setStudentId(event.target.value)}>
                                {students.map((item) => (
                                  <option key={item.id} value={item.id}>{item.name}</option>
                                ))}
                              </select>
                            </label>
                          ) : null}
                          {page.reason === 'unidentified' ? <Button type="button" onClick={() => reviewPage(page.id)}>Identificar aluno</Button> : null}
                          <Button type="button" ghost onClick={() => reprocessPage(page.id)}>Reprocessar</Button>
                          <Button type="button" ghost onClick={() => discardPage(page.id)}>Descartar</Button>
                        </div>
                      ) : null}
                    </div>
                  )}
                />
              )}
            </>
          )}
        </section>
      ) : null}
    </div>
  )
}
