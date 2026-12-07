import { CHOICE_STYLES, ordinal } from '../../lib/quiz.js'
import Countdown from './Countdown.jsx'
import { ChoiceMark, choiceLabel } from './ChoiceMark.jsx'

/**
 * Telas do celular do aluno (SPEC-020 seção 5, item 5). A pergunta nunca traz
 * a resposta certa antes da revelação (princípio 2): quem marca certo/errado
 * é a visão que o servidor manda depois.
 */

/** Pergunta com as alternativas em botões grandes. */
export function PlayerQuestion({ question, preview = false, offset = 0, answered = false, myChoice = -1, onAnswer, busy = false, imageSrc = '' }) {
  const locked = preview || answered || busy
  return (
    <div className="player-question">
      <div className="player-question__head">
        <span className="player-question__count">Pergunta {question.index + 1} de {question.total}</span>
        {!preview && question.deadline && <Countdown deadline={question.deadline} offset={offset} total={question.time_limit} />}
        {preview && <span className="player-question__count">{question.time_limit}s</span>}
      </div>
      <p className="player-question__prompt">{question.prompt || <em>Sem enunciado</em>}</p>
      {imageSrc && <img className="player-question__image" src={imageSrc} alt="Imagem da pergunta" />}
      <div className={`player-choices player-choices--${question.choices.length}`}>
        {question.choices.map((text, i) => (
          <button
            key={i}
            type="button"
            className={`player-choice${myChoice === i ? ' is-mine' : ''}${answered && myChoice !== i ? ' is-dim' : ''}`}
            style={{ '--choice': CHOICE_STYLES[i].color }}
            disabled={locked}
            aria-pressed={myChoice === i}
            aria-label={`${choiceLabel(i)}: ${text}`}
            onClick={() => onAnswer?.(i)}
          >
            <ChoiceMark index={i} size={32} />
            <span className="player-choice__text">{text}</span>
          </button>
        ))}
      </div>
      {answered && <p className="player-note" role="status">Resposta enviada. Espere o professor revelar.</p>}
    </div>
  )
}

/** Resultado da rodada no celular. */
export function PlayerReveal({ view }) {
  const poll = view.question?.type === 'poll'
  const correct = view.reveal?.correct
  let tone = 'neutral'
  let title = 'Obrigado pela resposta!'
  if (!poll) {
    if (view.was_correct) {
      tone = 'good'
      title = 'Acertou!'
    } else {
      tone = 'bad'
      title = view.answered ? 'Não foi desta vez' : 'O tempo acabou'
    }
  }
  return (
    <div className={`player-result player-result--${tone}`} role="status">
      <p className="player-result__title">{title}</p>
      {!poll && correct !== null && correct !== undefined && (
        <p className="player-result__answer">
          Resposta certa: <strong>{CHOICE_STYLES[correct].letter} · {view.question.choices[correct]}</strong>
        </p>
      )}
      {view.mode !== 'no_points' && !poll && view.was_correct && <p className="player-result__points">+{view.round_points} pontos</p>}
      {view.mode !== 'no_points' && view.position > 0 && (
        <p className="player-result__rank">Você está em {ordinal(view.position)} de {view.players} · {view.score} pontos</p>
      )}
      {view.mode === 'survival' && view.status === 'eliminated' && <p className="player-result__rank">Você saiu desta rodada e agora assiste até o fim.</p>}
      {view.mode === 'teams' && view.team_name && (
        <p className="player-team" style={{ '--team': view.team_color }}>Time {view.team_name}</p>
      )}
    </div>
  )
}

/** Pódio no celular. */
export function PlayerPodium({ view }) {
  if (view.mode === 'no_points') {
    return (
      <div className="player-result player-result--neutral" role="status">
        <p className="player-result__title">Fim do quiz!</p>
        <p className="player-result__rank">Você acertou {view.correct_count} {view.correct_count === 1 ? 'pergunta' : 'perguntas'}.</p>
      </div>
    )
  }
  if (view.mode === 'teams') {
    const mine = view.team_rank?.findIndex((t) => t.team === view.team) ?? -1
    return (
      <div className="player-result player-result--neutral" role="status">
        <p className="player-result__title">Fim do quiz!</p>
        {mine >= 0 && <p className="player-team" style={{ '--team': view.team_color }}>Time {view.team_name}: {ordinal(mine + 1)} lugar</p>}
        <p className="player-result__rank">Você fez {view.score} pontos e ficou em {ordinal(view.position)}.</p>
      </div>
    )
  }
  return (
    <div className="player-result player-result--neutral" role="status">
      <p className="player-result__title">Fim do quiz!</p>
      <ol className="player-podium">
        {view.podium?.map((p) => <li key={p.player_id}><span>{ordinal(p.position)}</span> {p.nickname} <small>{p.score}</small></li>)}
      </ol>
      <p className="player-result__rank">Você ficou em {ordinal(view.position)} de {view.players}, com {view.score} pontos.</p>
    </div>
  )
}
