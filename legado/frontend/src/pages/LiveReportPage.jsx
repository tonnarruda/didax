import { Link, useParams } from 'react-router-dom'

import * as quizzes from '../api/quizzes.js'
import { IconChevronLeft, IconDownload } from '../components/icons/Icons.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { ChoiceMark } from '../components/quiz/ChoiceMark.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useRole } from '../hooks/useRole.jsx'
import { relativeDate } from '../lib/format.js'
import { CHOICE_STYLES, distributionPercents, modeLabel, ordinal, typeLabel } from '../lib/quiz.js'
import '../components/quiz/Quiz.css'

/** Relatório da partida (SPEC-020 QZ-40). */
export default function LiveReportPage() {
  const { id, sessionId } = useParams()
  const { href } = useRole()
  const { data: rep, error, loading, reload } = useAsync((signal) => quizzes.report(sessionId, signal), { deps: [sessionId] })
  useDocumentTitle(rep ? `Relatório · ${rep.title}` : 'Relatório do quiz')
  if (loading) return <section className="card module-card"><PanelLoading rows={6} /></section>
  if (error) return <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>
  const scored = rep.mode !== 'no_points'
  const asked = rep.questions.filter((q) => q.correct_rate !== null)
  const avg = asked.length ? Math.round((asked.reduce((a, q) => a + q.correct_rate, 0) / asked.length) * 100) : null
  return (
    <div className="module-page quiz-report">
      <header className="page-head">
        <div>
          <Link className="quiz-setup__back" to={href(`/quizzes/${id}`)}><IconChevronLeft /> Voltar ao editor</Link>
          <h1 className="page-head__title">{rep.title}</h1>
          <p className="page-head__subtitle">{modeLabel(rep.mode)} · {relativeDate(rep.created_at)} · {rep.players.length} {rep.players.length === 1 ? 'jogador' : 'jogadores'}{avg !== null ? ` · ${avg}% de acerto` : ''}</p>
        </div>
        <button type="button" className="btn btn--ghost" onClick={() => quizzes.downloadReportCSV(sessionId)}><IconDownload /> Baixar CSV</button>
      </header>

      {rep.teams.length > 0 && (
        <section className="card module-card">
          <h2 className="quiz-report__h">Times</h2>
          <ol className="quiz-report__teams">
            {rep.teams.map((t, i) => <li key={t.team} style={{ '--team': t.color }}><strong>{ordinal(i + 1)} · Time {t.name}</strong> {t.score} pts · {t.members} {t.members === 1 ? 'jogador' : 'jogadores'}{t.highlight ? ` · destaque: ${t.highlight}` : ''}</li>)}
          </ol>
        </section>
      )}

      <section className="card module-card">
        <h2 className="quiz-report__h">Jogadores</h2>
        <div className="quiz-report__scroll">
          <table className="quiz-report__table">
            <thead>
              <tr>
                {scored && <th scope="col">Posição</th>}
                <th scope="col">Jogador</th>
                {scored && <th scope="col">Pontos</th>}
                <th scope="col">Acertos</th>
                <th scope="col">Respondidas</th>
                <th scope="col">Tempo médio</th>
              </tr>
            </thead>
            <tbody>
              {rep.players.map((p) => (
                <tr key={p.player_id} className={p.status === 'kicked' ? 'is-out' : ''}>
                  {scored && <td>{ordinal(p.position)}</td>}
                  <td>{p.nickname}{p.student ? <span className="quiz-badge">com conta</span> : null}{p.status === 'kicked' ? <span className="quiz-badge quiz-badge--warn">removido</span> : null}</td>
                  {scored && <td>{p.score}</td>}
                  <td>{p.correct}</td>
                  <td>{p.answered}</td>
                  <td>{(p.avg_ms / 1000).toFixed(1).replace('.', ',')} s</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <section className="card module-card">
        <h2 className="quiz-report__h">Perguntas</h2>
        <ol className="quiz-report__questions">
          {rep.questions.map((q) => {
            const pct = distributionPercents(q.distribution)
            return (
              <li key={q.index}>
                <p className="quiz-report__prompt"><strong>{q.index + 1}.</strong> {q.prompt} <small>{typeLabel(q.type)}{q.correct_rate !== null ? ` · ${Math.round(q.correct_rate * 100)}% de acerto` : ''}</small></p>
                <ul className="quiz-report__dist">
                  {q.choices.map((c, i) => (
                    <li key={i} className={q.correct === i ? 'is-correct' : ''} style={{ '--choice': CHOICE_STYLES[i].color }}>
                      <ChoiceMark index={i} size={18} />
                      <span className="quiz-report__choice">{c}{q.correct === i ? ' ✓' : ''}</span>
                      <span className="quiz-report__bar"><span style={{ width: `${pct[i]}%` }} /></span>
                      <span className="quiz-report__n">{q.distribution[i]} ({pct[i]}%)</span>
                    </li>
                  ))}
                </ul>
              </li>
            )
          })}
        </ol>
      </section>
    </div>
  )
}
