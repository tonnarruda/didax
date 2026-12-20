import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { request } from '../api/client.js'
import QuestionCard from '../components/QuestionCard.jsx'
import QuestionEditor from '../components/QuestionEditor.jsx'
import QuestionBankPicker, { bankQuestionToItem } from '../components/QuestionBankPicker.jsx'
import { Banner, Empty, Loading, Menu } from '../components/ui.jsx'
import { Button, Field, SectionCard, Tag, TitleField } from '../components/planEditor/PlanEditorParts.jsx'
import { IconChevronLeft, IconDownload, IconPlus, IconQuestionBank } from '../components/icons/Icons.jsx'
import {
  applicationLabel,
  assessmentEditorMeta,
  assessmentStatusLabel,
  canManageAssessments,
  canReadAssessments,
  canTakeAssessment,
} from '../lib/assessments.js'
import { compositionLabel, pointsLabel, questionCountLabel, totalPoints } from '../lib/questionLabels.js'
import { itemProblems } from '../lib/questionEdit.js'

const blankItem = {
  prompt: '',
  type: 'mcq',
  choices: ['', '', '', ''],
  answer: '',
  points: 1,
  skill_codes: [],
}

export default function AssessmentEditorPage({ role, support }) {
  const { id } = useParams()
  const navigate = useNavigate()
  const manage = canManageAssessments(role, support)
  const read = canReadAssessments(role, support)
  const take = canTakeAssessment(role)
  const [item, setItem] = useState(null)
  const [classes, setClasses] = useState([])
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [loading, setLoading] = useState(true)
  const [title, setTitle] = useState('')
  const [subject, setSubject] = useState('')
  const [grade, setGrade] = useState('')
  const [classIds, setClassIds] = useState([])
  const [questions, setQuestions] = useState([])
  const [application, setApplication] = useState('digital')
  const [answers, setAnswers] = useState({})
  const [attempt, setAttempt] = useState(null)
  const [sheets, setSheets] = useState([])
  const [results, setResults] = useState([])
  const [editingIndex, setEditingIndex] = useState(null)
  const [pickingFromBank, setPickingFromBank] = useState(false)

  useEffect(() => {
    if (!read && !take) {
      setLoading(false)
      return undefined
    }
    let cancelled = false
    async function boot() {
      setLoading(true)
      try {
        const data = await request(`/v1/assessments/${id}`)
        if (cancelled) return
        setItem(data)
        setTitle(data.title ?? '')
        setSubject(data.subject ?? '')
        setGrade(data.grade ?? '')
        setClassIds(data.class_ids ?? [])
        setQuestions(data.items ?? [])
        setApplication(data.application || 'digital')
        setError('')
        if (read) {
          const classData = await request('/v1/classes').catch(() => ({ items: [] }))
          if (!cancelled) setClasses(classData.items ?? [])
        }
        if (take) {
          try {
            const saved = await request(`/v1/assessments/${id}/attempt`)
            if (!cancelled) {
              setAttempt(saved)
              const next = {}
              for (const answer of saved.answers ?? []) next[answer.item_index] = answer.text
              setAnswers(next)
            }
          } catch (err) {
            if (err.status !== 404 && !cancelled) setError(err.message)
          }
        }
        if (read && data.status === 'published') {
          const skill = await request(`/v1/assessments/${id}/skill-results`)
          if (!cancelled) setResults(skill.items ?? [])
        }
      } catch (err) {
        if (!cancelled) setError(err.message)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    boot()
    return () => { cancelled = true }
  }, [id, read, take])

  function classNames(ids) {
    return (ids ?? []).map((classId) => classes.find((row) => row.id === classId)?.name).filter(Boolean)
  }

  async function saveDraft(event) {
    event?.preventDefault()
    const invalid = questions.find((question) => itemProblems(question).length > 0)
    if (invalid) {
      setError('Conclua as questões antes de salvar.')
      return false
    }
    try {
      const updated = await request(`/v1/assessments/${id}`, {
        method: 'PATCH',
        body: { title, subject, grade, class_ids: classIds, application, items: questions },
      })
      setItem(updated)
      setQuestions(updated.items ?? [])
      setNotice('Avaliação salva.')
      setError('')
      return true
    } catch (err) {
      setError(err.message)
      return false
    }
  }

  async function publish() {
    try {
      const saved = await saveDraft()
      if (!saved) return
      const updated = await request(`/v1/assessments/${id}/publish`, {
        method: 'POST',
        body: { application },
      })
      setItem(updated)
      setNotice('Avaliação publicada para a turma.')
      setError('')
    } catch (err) {
      setError(err.message)
    }
  }

  async function remove() {
    try {
      await request(`/v1/assessments/${id}`, { method: 'DELETE', body: {} })
      navigate('/avaliacoes')
    } catch (err) {
      setError(err.message)
    }
  }

  async function loadSheets() {
    try {
      const data = await request(`/v1/assessments/${id}/sheets`)
      setSheets(data.items ?? [])
      setError('')
    } catch (err) {
      setError(err.message)
    }
  }

  async function exportExam() {
    try {
      const data = await request(`/v1/assessments/${id}/export`)
      const win = window.open('', '_blank')
      if (!win) return
      const lines = (data.items ?? []).map((question, index) => `<p>${index + 1}. ${question.prompt}</p>`).join('')
      win.document.write(`<html><head><title>${data.title}</title></head><body><h1>${data.title}</h1><p>${data.subject} · ${data.grade}</p>${lines}</body></html>`)
      win.document.close()
      win.print()
      setError('')
    } catch (err) {
      setError(err.message)
    }
  }

  async function saveAttempt(submit) {
    try {
      const payload = Object.entries(answers).map(([itemIndex, text]) => ({
        item_index: Number(itemIndex),
        text,
      }))
      const saved = await request(`/v1/assessments/${id}/attempt`, {
        method: 'PUT',
        body: { answers: payload, submit },
      })
      setAttempt(saved)
      setNotice(submit ? 'Prova enviada.' : 'Rascunho salvo.')
      setError('')
    } catch (err) {
      setError(err.message)
    }
  }

  if (!read && !take) {
    return <Empty title="Sem permissão" text="Esta avaliação não está disponível para o seu papel." />
  }
  if (loading) return <Loading text="Carregando avaliação…" />
  if (!item) return <Empty title="Avaliação não encontrada" text={error || 'Volte para a lista e escolha outra prova.'} />

  const submitted = attempt?.status === 'submitted'
  const digital = item.application === 'digital' || item.application === 'hybrid'
  const canSubmit = questions.length > 0 && questions.every((_, index) => String(answers[index] ?? '').trim() !== '')

  if (take) {
    return (
      <div className="module-page">
        <header className="page-head">
          <div className="module-actions">
            <Link className="class-detail__back" to="/avaliacoes" aria-label="Voltar"><IconChevronLeft /></Link>
            <div>
              <h1 className="page-head__title">{item.title}</h1>
              <p className="page-head__subtitle">
                {[item.subject, item.grade].filter(Boolean).join(' · ')}
                {submitted ? ' · Prova enviada' : ' · Responda e envie'}
              </p>
            </div>
          </div>
          {!submitted && digital ? (
            <button className="btn btn--primary" type="button" disabled={!canSubmit} onClick={() => saveAttempt(true)}>Enviar prova</button>
          ) : null}
        </header>
        {error ? <Banner tone="error">{error}</Banner> : null}
        {notice ? <Banner>{notice}</Banner> : null}
        {!digital ? (
          <Empty title="Prova impressa" text="Esta aplicação é no papel. Use a folha com QR entregue pelo professor." />
        ) : questions.length === 0 ? (
          <Empty title="Prova sem questão" text="Aguarde o professor publicar as questões." />
        ) : (
          <section className="card module-card">
            <div className="qcard-list">
              {questions.map((question, index) => (
                <QuestionCard
                  key={`${question.prompt}-${index}`}
                  question={{ ...question, answer: '' }}
                  index={index}
                  mode="take"
                  value={answers[index] ?? ''}
                  disabled={submitted}
                  onAnswerChange={(value) => setAnswers((current) => ({ ...current, [index]: value }))}
                />
              ))}
            </div>
            {submitted ? <p>Nota das objetivas: {attempt.score}</p> : null}
          </section>
        )}
      </div>
    )
  }

  const readOnly = !manage || item.status !== 'draft'
  const n = questions.length
  const missingSkills = questions.filter((question) => (question.skill_codes ?? []).length === 0).length

  return (
    <div className="pe ae">
      <nav aria-label="Caminho" className="pe-crumbs">
        <Link to="/avaliacoes">Avaliações</Link> / <span className="pe-crumbs__here">{readOnly ? 'Ver avaliação' : 'Editar avaliação'}</span>
      </nav>
      <header className="pe-head">
        <div className="pe-head__main">
          <TitleField label="Título da avaliação" value={title} readOnly={readOnly} onChange={setTitle} />
          <div className="pe-head__meta">
            <span>{assessmentEditorMeta({ ...item, subject, grade, items: questions }, classNames(classIds))}</span>
            <Tag>{assessmentStatusLabel(item.status)}</Tag>
          </div>
        </div>
        <div className="pe-head__actions">
          {!readOnly ? <Button variant="secondary" onClick={saveDraft}>Salvar</Button> : null}
          {!readOnly ? <Button disabled={n === 0} onClick={publish}>Publicar</Button> : null}
          {n > 0 ? (
            <Button variant="secondary" onClick={exportExam}>
              <IconDownload /> Imprimir
            </Button>
          ) : null}
          <Menu
            label="Mais ações da avaliação"
            items={[
              { label: 'Gerar folhas com QR', hidden: !(manage && item.status === 'published' && (item.application === 'print' || item.application === 'hybrid')), onSelect: loadSheets },
              { label: 'Apagar rascunho', hidden: !(manage && item.status === 'draft'), danger: true, onSelect: remove },
            ]}
          />
        </div>
      </header>
      {error ? <Banner tone="error">{error}</Banner> : null}
      {notice ? <Banner>{notice}</Banner> : null}

      <form id="assessment-form" className="ae-workspace" onSubmit={readOnly ? (e) => e.preventDefault() : saveDraft}>
        <aside className="ae-aside" aria-label="Dados da avaliação">
          <SectionCard title="Dados da avaliação">
            <div className="ae-fields">
              <div className="ae-fields__pair">
                <Field label="Disciplina" htmlFor="assessment-subject" required={!readOnly}>
                  <input id="assessment-subject" className="pe-input" value={subject} onChange={(e) => setSubject(e.target.value)} required readOnly={readOnly} disabled={readOnly} />
                </Field>
                <Field label="Série" htmlFor="assessment-grade" required={!readOnly}>
                  <input id="assessment-grade" className="pe-input" value={grade} onChange={(e) => setGrade(e.target.value)} required readOnly={readOnly} disabled={readOnly} />
                </Field>
              </div>
              <fieldset className="ae-group">
                <legend className="pe-field__label">Turmas</legend>
                {readOnly ? (
                  <p className="ae-readonly">{classNames(classIds).join(', ') || 'Nenhuma turma vinculada.'}</p>
                ) : classes.length === 0 ? (
                  <p className="pe-field__hint">Você ainda não tem turmas.</p>
                ) : (
                  <div className="ae-chips">
                    {classes.map((row) => (
                      <label className="ae-chip" key={row.id}>
                        <input
                          type="checkbox"
                          checked={classIds.includes(row.id)}
                          onChange={() => setClassIds((current) => (current.includes(row.id) ? current.filter((id) => id !== row.id) : [...current, row.id]))}
                        />
                        {row.name}
                      </label>
                    ))}
                  </div>
                )}
              </fieldset>
            </div>
          </SectionCard>

          <SectionCard title="Aplicação">
            <fieldset className="ae-order" disabled={readOnly}>
              <legend className="pe-field__label">Como a turma faz a prova</legend>
              {[
                { value: 'digital', title: 'Digital', desc: 'O aluno responde na plataforma.' },
                { value: 'print', title: 'Impressa', desc: 'A turma faz no papel, com folha e QR.' },
                { value: 'hybrid', title: 'Híbrida', desc: 'Parte digital e parte impressa.' },
              ].map((opt) => (
                <label key={opt.value} className={`ae-order__opt${application === opt.value ? ' is-on' : ''}`}>
                  <input
                    type="radio"
                    name="assessment-application"
                    checked={application === opt.value}
                    onChange={() => setApplication(opt.value)}
                  />
                  <span className="ae-order__text">
                    <span className="ae-order__title">{opt.title}</span>
                    <span className="ae-order__desc">{opt.desc}</span>
                  </span>
                </label>
              ))}
            </fieldset>
            <p className="pe-field__hint">{applicationLabel(application)}</p>
          </SectionCard>
        </aside>

        <div className="pe-canvas ae-canvas">
          <SectionCard
            title="Questões"
            action={!readOnly ? (
              <div className="pe-head__actions">
                <Button variant="secondary" onClick={() => setPickingFromBank(true)}>
                  <IconQuestionBank /> Adicionar do banco
                </Button>
                <Button
                  variant="secondary"
                  onClick={() => {
                    setQuestions((current) => [...current, { ...blankItem }])
                    setEditingIndex(questions.length)
                  }}
                >
                  <IconPlus /> Escrever questão
                </Button>
              </div>
            ) : null}
          >
            {n > 0 ? (
              <div className="ae-summary" aria-label="Resumo da prova">
                <p className="ae-summary__main">
                  <strong>{questionCountLabel(n)}</strong>
                  <span aria-hidden="true"> · </span>
                  <strong>{pointsLabel(totalPoints(questions))}</strong>
                </p>
                <p className="ae-summary__sub">{compositionLabel(questions)}</p>
                <p className="ae-summary__sub">A nota vai para a escala de 0 a 10, proporcional aos pontos de cada questão.</p>
              </div>
            ) : null}
            {missingSkills > 0 && !readOnly ? (
              <p className="ae-note ae-note--warn">
                {missingSkills === 1 ? 'A questão 1 não tem habilidade BNCC e fica fora do resultado por habilidade.' : `${missingSkills} questões não têm habilidade BNCC e ficam fora do resultado por habilidade.`}
              </p>
            ) : null}
            {n === 0 ? (
              <div className="ae-empty">
                <p className="ae-empty__title">{readOnly ? 'Nenhuma questão nesta avaliação.' : 'Nenhuma questão ainda'}</p>
                {!readOnly ? (
                  <p className="ae-empty__desc">Adicione do banco de questões ou escreva a sua. É preciso ao menos uma questão para publicar.</p>
                ) : null}
              </div>
            ) : (
              <div className="qcard-list">
                {questions.map((question, index) => (
                  !readOnly && (editingIndex === index || !String(question.prompt ?? '').trim()) ? (
                    <QuestionEditor
                      key={index}
                      item={question}
                      index={index}
                      subject={subject}
                      grade={grade}
                      onChange={(next) => setQuestions((current) => current.map((row, i) => (i === index ? next : row)))}
                      onDone={() => setEditingIndex(null)}
                      onRemove={() => {
                        setQuestions((current) => current.filter((_, i) => i !== index))
                        setEditingIndex(null)
                      }}
                    />
                  ) : (
                    <QuestionCard
                      key={`${question.prompt}-${index}`}
                      question={question}
                      index={index}
                      showPoints
                      onEdit={!readOnly ? () => setEditingIndex(index) : undefined}
                      onRemove={!readOnly ? () => setQuestions((current) => current.filter((_, i) => i !== index)) : undefined}
                    />
                  )
                ))}
              </div>
            )}
          </SectionCard>

          {results.length > 0 ? (
            <SectionCard title="Resultado por habilidade">
              <ul className="pe-divided">
                {results.map((row) => (
                  <li key={row.code}><strong>{row.code}</strong> · {row.correct} de {row.total} acertos</li>
                ))}
              </ul>
            </SectionCard>
          ) : null}

          {sheets.length > 0 ? (
            <div className="stack">
              {sheets.map((sheet) => (
                <article key={sheet.token} className="panel print-sheet">
                  <h2>Folha de {sheet.student_name}</h2>
                  <p>QR: {sheet.qr_text}</p>
                  {sheet.qr_png ? <div className="qr-box"><img alt={`QR de ${sheet.student_name}`} src={`data:image/png;base64,${sheet.qr_png}`} /></div> : null}
                  <p>Token {sheet.token}</p>
                </article>
              ))}
            </div>
          ) : null}
        </div>
      </form>

      {pickingFromBank ? (
        <QuestionBankPicker
          subject={subject}
          grade={grade}
          usedIds={questions.map((question) => question.question_id)}
          onClose={() => setPickingFromBank(false)}
          onAdd={(picked) => {
            setQuestions((current) => [...current, ...picked.map(bankQuestionToItem)])
            setPickingFromBank(false)
          }}
        />
      ) : null}
    </div>
  )
}
