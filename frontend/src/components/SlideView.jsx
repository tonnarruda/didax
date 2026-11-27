import { filledLines, layoutOf } from '../lib/slides.js'

const LETTERS = 'ABCDEFGH'

/**
 * Desenha um slide conforme o layout. É o mesmo componente na apresentação e
 * na prévia do editor; o tamanho do texto acompanha a largura do slide
 * (container query), então serve para miniatura e tela cheia.
 *
 * `reveal` controla o gabarito do quiz: na apresentação começa escondido; na
 * prévia do editor o professor vê a alternativa certa marcada.
 */
export default function SlideView({ slide, deckTitle, index, total, reveal = false }) {
  const layout = layoutOf(slide)
  const kicker = String(slide?.kicker ?? '').trim()
  const title = String(slide?.title ?? '').trim()
  const bullets = filledLines(slide?.bullets)
  const items = (slide?.items ?? []).filter((item) => String(item?.label ?? '').trim() || String(item?.text ?? '').trim())
  const answer = Number(slide?.answer) || 0

  return (
    <article className={`deck-slide deck-slide--${layout}`} aria-roledescription="slide">
      <div className="deck-slide__body">
        {kicker && <p className="deck-slide__kicker">{kicker}</p>}
        {layout === 'cover' ? (
          <>
            <h1 className="deck-slide__cover-title">{title || deckTitle}</h1>
            {bullets.map((line, i) => <p key={i} className="deck-slide__sub">{line}</p>)}
          </>
        ) : (
          title && <h2 className="deck-slide__title">{title}</h2>
        )}

        {layout === 'bullets' && bullets.length > 0 && (
          <ul className="deck-slide__bullets">{bullets.map((b, i) => <li key={i}>{b}</li>)}</ul>
        )}

        {layout === 'cards' && items.length > 0 && (
          <ol className="deck-slide__cards" style={{ '--cols': Math.min(items.length, 4) }}>
            {items.map((item, i) => (
              <li key={i} className="deck-slide__card">
                <span className="deck-slide__num" aria-hidden="true">{i + 1}</span>
                {item.label && <strong>{item.label}</strong>}
                {item.text && <p>{item.text}</p>}
              </li>
            ))}
          </ol>
        )}

        {layout === 'compare' && items.length > 0 && (
          <div className="deck-slide__compare">
            {items.slice(0, 2).map((item, i) => (
              <div key={i} className="deck-slide__card">
                {item.label && <strong>{item.label}</strong>}
                {item.text && <p>{item.text}</p>}
              </div>
            ))}
            {items.length > 1 && <span className="deck-slide__vs" aria-hidden="true">×</span>}
          </div>
        )}

        {layout === 'quote' && (
          <figure className="deck-slide__quote">
            {slide?.quote && <blockquote>{slide.quote}</blockquote>}
            {slide?.source && <figcaption>— {slide.source}</figcaption>}
          </figure>
        )}

        {layout === 'quiz' && bullets.length > 0 && (
          <ol className={`deck-slide__quiz${reveal && answer ? ' deck-slide__quiz--revealed' : ''}`}>
            {bullets.map((choice, i) => {
              const correct = reveal && answer === i + 1
              return (
                <li key={i} className={correct ? 'is-correct' : undefined}>
                  <span className="deck-slide__letter" aria-hidden="true">{LETTERS[i] ?? i + 1}</span>
                  <span>{choice}</span>
                  {correct && <span className="sr-only"> (resposta correta)</span>}
                </li>
              )
            })}
          </ol>
        )}
      </div>
      {total > 0 && (
        <footer className="deck-slide__footer"><span>{deckTitle}</span><span>{index + 1} / {total}</span></footer>
      )}
    </article>
  )
}
