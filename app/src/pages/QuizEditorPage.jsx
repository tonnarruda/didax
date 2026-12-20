import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { request } from '../api/client.js'
import { Banner, Spinner } from '../components/ui.jsx'
import { quizReady } from '../lib/quiz.js'

export default function QuizEditorPage({ role }) {
  const { id } = useParams()
  const navigate = useNavigate()
  const canWrite = role === 'professor' || role === 'coordenador' || role === 'administrador'
  const [quiz, setQuiz] = useState(null)
  const [prompt, setPrompt] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)

  async function load() {
    setLoading(true)
    try {
      setQuiz(await request(`/v1/quizzes/${id}`))
      setError('')
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => { load() }, [id]) // eslint-disable-line react-hooks/exhaustive-deps

  async function save(questions) {
    const saved = await request(`/v1/quizzes/${id}`, { method: 'PATCH', body: { title: quiz.title, questions } })
    setQuiz(saved)
  }

  async function addQuestion() {
    const questions = [...(quiz.questions ?? []), { id: crypto.randomUUID(), type: 'quiz', prompt: prompt || 'Nova pergunta', choices: ['A', 'B', 'C'], correct: 0, time_limit: 20 }]
    await save(questions)
    setPrompt('')
  }

  async function importBank() {
    const bank = await request('/v1/questions')
    const ids = (bank.items ?? []).slice(0, 3).map((item) => item.id)
    setQuiz(await request(`/v1/quizzes/${id}/import-questions`, { method: 'POST', body: { question_ids: ids } }))
  }

  async function openRoom() {
    const session = await request(`/v1/quizzes/${id}/sessions`, { method: 'POST', body: {} })
    navigate(`/quizzes/${id}/partidas/${session.id}`)
  }

  if (loading) return <p role="status"><Spinner /> Carregando o quiz…</p>
  if (error) return <Banner tone="error">{error}</Banner>
  if (!quiz) return null

  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">{quiz.title}</h1>
          <p className="page-head__subtitle">Monte as perguntas, projete na sala e a turma responde pelo celular.</p>
        </div>
        <Link className="pe-btn pe-btn--ghost" to="/materiais?aba=quiz">Voltar</Link>
      </header>
      {canWrite ? (
        <div className="pl-filters">
          <input value={prompt} onChange={(event) => setPrompt(event.target.value)} placeholder="Pergunta" aria-label="Pergunta" />
          <button type="button" className="pe-btn pe-btn--primary" onClick={addQuestion}>Adicionar pergunta</button>
          <button type="button" className="pe-btn pe-btn--secondary" onClick={importBank}>Importar do banco</button>
          <button type="button" className="pe-btn pe-btn--ghost" onClick={() => request(`/v1/quizzes/${id}/questions/${quiz.questions?.[0]?.id}/image`, { method: 'POST', body: { image_id: 'img-demo' } }).then(setQuiz)}>Colocar imagem</button>
          <a className="pe-btn pe-btn--ghost" href={`/v1/quizzes/${id}/export.pdf`}>Exportar PDF</a>
          {quizReady(quiz) ? <button type="button" className="pe-btn pe-btn--primary" onClick={openRoom}>Abrir partida</button> : null}
        </div>
      ) : null}
      <ul>
        {(quiz.questions ?? []).map((question, index) => (
          <li key={question.id}>{index + 1}. {question.prompt} · {(question.choices ?? []).join(' / ')}</li>
        ))}
      </ul>
    </div>
  )
}
