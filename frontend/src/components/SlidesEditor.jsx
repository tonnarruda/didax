import { MAX_SLIDES, blankSlide, moveSlide } from '../lib/slides.js'
import { IconChevronDown, IconPlus, IconTrash } from './icons/Icons.jsx'
import './Slides.css'

/**
 * Edição dos slides de um material (MAT-S2): título, tópicos (um por linha) e
 * notas do professor; adicionar, remover e reordenar.
 *
 * Os tópicos guardam as linhas como digitadas, inclusive vazias, para o Enter
 * funcionar na caixa; o backend descarta linhas e slides vazios ao salvar.
 */
export default function SlidesEditor({ slides, onChange, readOnly = false }) {
  const update = (index, patch) => onChange(slides.map((slide, i) => (i === index ? { ...slide, ...patch } : slide)))
  const remove = (index) => onChange(slides.filter((_, i) => i !== index))
  const add = () => onChange([...slides, blankSlide()])

  return (
    <div className="slides-editor">
      {slides.length === 0 && (
        <p className="slides-editor__empty">Nenhum slide ainda. Gere com IA ou adicione o primeiro slide.</p>
      )}
      <ol className="slides-editor__list">
        {slides.map((slide, index) => {
          const id = `slide-${index}`
          return (
            <li className="slide-card" key={index}>
              <div className="slide-card__head">
                <span className="slide-card__number">Slide {index + 1}</span>
                {!readOnly && (
                  <div className="slide-card__actions">
                    <button type="button" className="slide-card__icon" aria-label={`Mover slide ${index + 1} para cima`} disabled={index === 0} onClick={() => onChange(moveSlide(slides, index, -1))}>
                      <IconChevronDown className="slide-card__up" />
                    </button>
                    <button type="button" className="slide-card__icon" aria-label={`Mover slide ${index + 1} para baixo`} disabled={index === slides.length - 1} onClick={() => onChange(moveSlide(slides, index, 1))}>
                      <IconChevronDown />
                    </button>
                    <button type="button" className="slide-card__icon slide-card__icon--danger" aria-label={`Remover slide ${index + 1}`} onClick={() => remove(index)}>
                      <IconTrash />
                    </button>
                  </div>
                )}
              </div>
              <label className="slide-card__label" htmlFor={`${id}-title`}>Título</label>
              <input
                id={`${id}-title`}
                className="module-input slide-card__title"
                value={slide.title}
                placeholder="Ex.: O que é uma fração"
                onChange={(e) => update(index, { title: e.target.value })}
                readOnly={readOnly}
                disabled={readOnly}
              />
              <div className="slide-card__grid">
                <div className="slide-card__field">
                  <label className="slide-card__label" htmlFor={`${id}-bullets`}>Tópicos <span>um por linha</span></label>
                  <textarea
                    id={`${id}-bullets`}
                    className="module-textarea"
                    rows="4"
                    value={(slide.bullets ?? []).join('\n')}
                    onChange={(e) => update(index, { bullets: e.target.value.split('\n') })}
                    readOnly={readOnly}
                    disabled={readOnly}
                  />
                </div>
                <div className="slide-card__field">
                  <label className="slide-card__label" htmlFor={`${id}-notes`}>Notas do professor <span>não aparecem na projeção</span></label>
                  <textarea
                    id={`${id}-notes`}
                    className="module-textarea"
                    rows="4"
                    value={slide.notes ?? ''}
                    onChange={(e) => update(index, { notes: e.target.value })}
                    readOnly={readOnly}
                    disabled={readOnly}
                  />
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
