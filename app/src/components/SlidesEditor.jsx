import { LAYOUTS, MAX_SLIDES, MAX_SLIDE_ITEMS, blankSlide, changeLayout, layoutOf, moveSlide } from '../lib/slides.js'
import { IconChevronDown, IconPlus, IconTrash } from './icons/Icons.jsx'
import SlideView from './SlideView.jsx'
import '../styles/Slides.css'

// Rótulo da caixa de linhas de cada layout que usa `bullets`.
const LINES_LABEL = {
  bullets: ['Tópicos', 'um por linha'],
  cover: ['Subtítulo', 'uma ou duas linhas'],
  quiz: ['Alternativas', 'uma por linha'],
}

/**
 * Edição dos slides de um material (MAT-S2): layout, rótulo, título, conteúdo
 * do layout e notas do professor; adicionar, remover e reordenar. Cada slide
 * mostra uma prévia com o tema escolhido.
 *
 * As linhas guardam o texto como digitado, inclusive vazias, para o Enter
 * funcionar na caixa; o backend descarta linhas, blocos e slides vazios ao
 * salvar.
 */
export default function SlidesEditor({ slides, onChange, deckTitle = '', theme = 'classico', readOnly = false }) {
  const update = (index, patch) => onChange(slides.map((slide, i) => (i === index ? { ...slide, ...patch } : slide)))
  const remove = (index) => onChange(slides.filter((_, i) => i !== index))
  const add = () => onChange([...slides, blankSlide()])
  const total = slides.length

  return (
    <div className="slides-editor">
      {slides.length === 0 && (
        <p className="slides-editor__empty">Nenhum slide ainda. Gere com IA ou adicione o primeiro slide.</p>
      )}
      <ol className="slides-editor__list">
        {slides.map((slide, index) => {
          const id = `slide-${index}`
          const layout = layoutOf(slide)
          const lines = LINES_LABEL[layout]
          const items = slide.items ?? []
          const setItem = (i, patch) => update(index, { items: items.map((item, j) => (j === i ? { ...item, ...patch } : item)) })
          const choices = (slide.bullets ?? []).map((b) => String(b).trim()).filter(Boolean)
          return (
            <li className="slide-card" key={index}>
              <div className="slide-card__head">
                <span className="slide-card__number">Slide {index + 1}</span>
                <div className="slide-card__actions">
                  <label className="sr-only" htmlFor={`${id}-layout`}>Layout do slide {index + 1}</label>
                  <select
                    id={`${id}-layout`}
                    className="module-select slide-card__layout"
                    value={layout}
                    onChange={(e) => update(index, changeLayout(slide, e.target.value))}
                    disabled={readOnly}
                  >
                    {LAYOUTS.map((item) => <option key={item.value} value={item.value}>{item.label}</option>)}
                  </select>
                  {!readOnly && (
                    <>
                      <button type="button" className="slide-card__icon" aria-label={`Mover slide ${index + 1} para cima`} disabled={index === 0} onClick={() => onChange(moveSlide(slides, index, -1))}>
                        <IconChevronDown className="slide-card__up" />
                      </button>
                      <button type="button" className="slide-card__icon" aria-label={`Mover slide ${index + 1} para baixo`} disabled={index === slides.length - 1} onClick={() => onChange(moveSlide(slides, index, 1))}>
                        <IconChevronDown />
                      </button>
                      <button type="button" className="slide-card__icon slide-card__icon--danger" aria-label={`Remover slide ${index + 1}`} onClick={() => remove(index)}>
                        <IconTrash />
                      </button>
                    </>
                  )}
                </div>
              </div>

              <div className="slide-card__layout-grid">
                <div className="slide-card__fields">
                  <div className="slide-card__row">
                    <div className="slide-card__field slide-card__field--kicker">
                      <label className="slide-card__label" htmlFor={`${id}-kicker`}>Rótulo <span>acima do título</span></label>
                      <input id={`${id}-kicker`} className="module-input" value={slide.kicker ?? ''} placeholder="Ex.: Contexto" maxLength={40} onChange={(e) => update(index, { kicker: e.target.value })} readOnly={readOnly} disabled={readOnly} />
                    </div>
                    <div className="slide-card__field">
                      <label className="slide-card__label" htmlFor={`${id}-title`}>{layout === 'quiz' ? 'Pergunta' : 'Título'}</label>
                      <input
                        id={`${id}-title`}
                        className="module-input slide-card__title"
                        value={slide.title ?? ''}
                        placeholder={layout === 'quiz' ? 'Ex.: Que fração da pizza sobrou?' : 'Ex.: Uma fração divide o todo em partes iguais'}
                        onChange={(e) => update(index, { title: e.target.value })}
                        readOnly={readOnly}
                        disabled={readOnly}
                      />
                    </div>
                  </div>

                  {lines && (
                    <div className="slide-card__field">
                      <label className="slide-card__label" htmlFor={`${id}-bullets`}>{lines[0]} <span>{lines[1]}</span></label>
                      <textarea
                        id={`${id}-bullets`}
                        className="module-textarea"
                        rows={layout === 'cover' ? 2 : 4}
                        value={(slide.bullets ?? []).join('\n')}
                        onChange={(e) => update(index, { bullets: e.target.value.split('\n') })}
                        readOnly={readOnly}
                        disabled={readOnly}
                      />
                    </div>
                  )}

                  {layout === 'quiz' && (
                    <div className="slide-card__field">
                      <label className="slide-card__label" htmlFor={`${id}-answer`}>Resposta certa <span>aparece só quando você revelar</span></label>
                      <select id={`${id}-answer`} className="module-select" value={Number(slide.answer) || 0} onChange={(e) => update(index, { answer: Number(e.target.value) })} disabled={readOnly}>
                        <option value={0}>Sem gabarito</option>
                        {choices.map((choice, i) => <option key={i} value={i + 1}>{'ABCDEFGH'[i]}: {choice}</option>)}
                      </select>
                    </div>
                  )}

                  {(layout === 'cards' || layout === 'compare') && (
                    <fieldset className="slide-card__items">
                      <legend className="slide-card__label">{layout === 'compare' ? 'Os dois lados' : 'Blocos'} <span>rótulo curto e explicação</span></legend>
                      {items.map((item, i) => (
                        <div className="slide-card__item" key={i}>
                          <span className="slide-card__item-num" aria-hidden="true">{layout === 'compare' ? (i === 0 ? 'A' : 'B') : i + 1}</span>
                          <input className="module-input" aria-label={`Rótulo do bloco ${i + 1}`} value={item.label ?? ''} placeholder="Rótulo" onChange={(e) => setItem(i, { label: e.target.value })} readOnly={readOnly} disabled={readOnly} />
                          <input className="module-input" aria-label={`Texto do bloco ${i + 1}`} value={item.text ?? ''} placeholder="Explicação" onChange={(e) => setItem(i, { text: e.target.value })} readOnly={readOnly} disabled={readOnly} />
                          {!readOnly && layout === 'cards' && (
                            <button type="button" className="slide-card__icon slide-card__icon--danger" aria-label={`Remover bloco ${i + 1}`} onClick={() => update(index, { items: items.filter((_, j) => j !== i) })}>
                              <IconTrash />
                            </button>
                          )}
                        </div>
                      ))}
                      {!readOnly && layout === 'cards' && (
                        <button type="button" className="btn btn--ghost slide-card__add-item" disabled={items.length >= MAX_SLIDE_ITEMS} onClick={() => update(index, { items: [...items, { label: '', text: '' }] })}>
                          <IconPlus /> Adicionar bloco
                        </button>
                      )}
                    </fieldset>
                  )}

                  {layout === 'quote' && (
                    <>
                      <div className="slide-card__field">
                        <label className="slide-card__label" htmlFor={`${id}-quote`}>Citação</label>
                        <textarea id={`${id}-quote`} className="module-textarea" rows="3" value={slide.quote ?? ''} onChange={(e) => update(index, { quote: e.target.value })} readOnly={readOnly} disabled={readOnly} />
                      </div>
                      <div className="slide-card__field">
                        <label className="slide-card__label" htmlFor={`${id}-source`}>Autor e obra</label>
                        <input id={`${id}-source`} className="module-input" value={slide.source ?? ''} onChange={(e) => update(index, { source: e.target.value })} readOnly={readOnly} disabled={readOnly} />
                      </div>
                    </>
                  )}

                  <div className="slide-card__field">
                    <label className="slide-card__label" htmlFor={`${id}-notes`}>Notas do professor <span>não aparecem na projeção</span></label>
                    <textarea
                      id={`${id}-notes`}
                      className="module-textarea"
                      rows="3"
                      value={slide.notes ?? ''}
                      onChange={(e) => update(index, { notes: e.target.value })}
                      readOnly={readOnly}
                      disabled={readOnly}
                    />
                  </div>
                </div>

                <div className={`slide-card__preview slide-theme--${theme || 'classico'}`} aria-label={`Prévia do slide ${index + 1}`}>
                  <SlideView slide={slide} deckTitle={deckTitle} index={index} total={total} reveal />
                </div>
              </div>
            </li>
          )
        })}
      </ol>
      {!readOnly && (
        <button type="button" className="btn btn--ghost slides-editor__add" onClick={add} disabled={slides.length >= MAX_SLIDES}>
          <IconPlus /> {slides.length >= MAX_SLIDES ? `Limite de ${MAX_SLIDES} slides` : 'Adicionar slide'}
        </button>
      )}
    </div>
  )
}
