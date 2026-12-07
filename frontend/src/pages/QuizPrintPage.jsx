import { useEffect } from 'react'
import { useParams } from 'react-router-dom'

import * as quizzes from '../api/quizzes.js'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { CHOICE_STYLES, typeLabel } from '../lib/quiz.js'
import '../components/quiz/Quiz.css'

/**
 * Versão para imprimir (QZ-09): as perguntas e, em página separada, o
 * gabarito. O PDF sai pelo "Salvar como PDF" do navegador.
 */
export default function QuizPrintPage() {
  const { id } = useParams()
  const { data: quiz, error, loading } = useAsync((signal) => quizzes.get(id, signal), { deps: [id] })
  useDocumentTitle(quiz ? quiz.title : 'Quiz')
  useEffect(() => {
    if (quiz) setTimeout(() => window.print(), 300)
  }, [quiz])
  if (loading) return <PanelLoading rows={6} />
  if (error) return <PanelError error={error} />
  return (
    <main className="quiz-print">
      <p className="quiz-print__screen-only"><button type="button" className="btn btn--primary" onClick={() => window.print()}>Imprimir ou salvar em PDF</button></p>
      <h1>{quiz.title}</h1>
      <p className="quiz-print__meta">{[quiz.subject, quiz.grade].filter(Boolean).join(' · ')}</p>
      <p className="quiz-print__meta">Nome: ____________________________________________ Data: ____/____/______</p>
      <ol className="quiz-print__list">
        {quiz.questions.map((q) => (
          <li key={q.id}>
            <p>{q.prompt}</p>
            <ol className="quiz-print__choices">
              {q.choices.map((c, i) => <li key={i}><strong>{CHOICE_STYLES[i].letter})</strong> {c}</li>)}
            </ol>
          </li>
        ))}
      </ol>
      <section className="quiz-print__key">
        <h2>Gabarito</h2>
        <ol>
          {quiz.questions.map((q) => (
            <li key={q.id}>{q.type === 'poll' ? `${typeLabel(q.type)} (sem resposta certa)` : `${CHOICE_STYLES[q.correct]?.letter}) ${q.choices[q.correct] ?? ''}`}</li>
          ))}
        </ol>
      </section>
    </main>
  )
}
