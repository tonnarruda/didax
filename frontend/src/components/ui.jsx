import { useEffect, useId, useLayoutEffect, useRef, useState } from 'react'
import { IconChevronDown, IconClose } from './icons/Icons.jsx'
import './ui.css'

/** Peças de interface reaproveitadas pelas telas do módulo. */

export function StatusBadge({ status }) {
  const label = {
    draft: 'Rascunho',
    published: 'Publicado',
    archived: 'Arquivado',
    trashed: 'Na lixeira',
  }[status]
  return <span className={`badge badge--${status}`}>{label ?? status}</span>
}

export function Chip({ children, tone = 'neutral', onClick, title }) {
  const Tag = onClick ? 'button' : 'span'
  return (
    <Tag
      className={`chip chip--${tone}`}
      onClick={onClick}
      title={title}
      type={onClick ? 'button' : undefined}
    >
      {children}
    </Tag>
  )
}

export function Spinner({ label = 'Carregando' }) {
  return <span className="spinner" role="status" aria-label={label} />
}

/** Tempo padrão para mensagens de sucesso e erro sumirem sozinhas. */
export const BANNER_AUTO_CLOSE_MS = 3000

/**
 * Banner de feedback. Mensagens de sucesso e erro que podem ser fechadas
 * (têm `onClose`) somem sozinhas em 3s. Passar o mouse ou focar no banner
 * pausa a contagem, para quem ainda está lendo não perder a mensagem.
 * Banners sem `onClose` descrevem o estado da tela e ficam fixos.
 * `autoCloseMs={0}` desliga o fechamento automático.
 */
export function Banner({ tone = 'info', children, onClose, autoCloseMs }) {
  const delay = autoCloseMs ?? (tone === 'success' || tone === 'error' ? BANNER_AUTO_CLOSE_MS : 0)
  const [paused, setPaused] = useState(false)

  // As telas passam `onClose` como arrow inline; guardar em ref evita que cada
  // re-render da página reinicie o timer e o banner nunca feche.
  const onCloseRef = useRef(onClose)
  useEffect(() => {
    onCloseRef.current = onClose
  })

  // Texto novo reinicia a contagem.
  const text = typeof children === 'string' ? children : null
  const canClose = Boolean(onClose)

  useEffect(() => {
    if (!delay || !canClose || paused) return undefined
    const id = setTimeout(() => onCloseRef.current?.(), delay)
    return () => clearTimeout(id)
  }, [delay, canClose, paused, tone, text])

  return (
    <div
      className={`banner banner--${tone}`}
      role={tone === 'error' ? 'alert' : 'status'}
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
      onFocus={() => setPaused(true)}
      onBlur={() => setPaused(false)}
    >
      <span className="banner__text">{children}</span>
      {onClose && (
        <button type="button" className="banner__close" onClick={onClose} aria-label="Fechar">
          <IconClose />
        </button>
      )}
    </div>
  )
}

/**
 * Resultado de uma ação disparada de dentro de um modal ({ tone, text }).
 * Fica no topo do corpo do modal: o Banner da página ficaria atrás do overlay
 * e ninguém leria. Ao aparecer, rola o corpo até o topo, porque o botão que
 * dispara a ação fica no rodapé.
 */
export function ModalFeedback({ feedback, onDismiss }) {
  const ref = useRef(null)
  useEffect(() => {
    if (feedback) ref.current?.closest('.modal__body')?.scrollTo?.({ top: 0 })
  }, [feedback])
  if (!feedback) return null
  return (
    <div ref={ref} className="modal-feedback">
      <Banner tone={feedback.tone} onClose={onDismiss}>{feedback.text}</Banner>
    </div>
  )
}

/** Fecha o popover em clique fora ou Escape. */
function useDismiss(ref, onDismiss, active) {
  useEffect(() => {
    if (!active) return undefined
    const onPointer = (e) => {
      if (ref.current && !ref.current.contains(e.target)) onDismiss()
    }
    const onKey = (e) => {
      if (e.key === 'Escape') onDismiss()
    }
    document.addEventListener('mousedown', onPointer)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onPointer)
      document.removeEventListener('keydown', onKey)
    }
  }, [ref, onDismiss, active])
}

/** Menu de ações ("..."). */
export function Menu({ label = 'Ações', items, align = 'right' }) {
  const [open, setOpen] = useState(false)
  const ref = useRef(null)
  useDismiss(ref, () => setOpen(false), open)

  return (
    <div className="menu" ref={ref}>
      <button
        type="button"
        className="menu__trigger"
        aria-label={label}
        aria-expanded={open}
        onClick={() => setOpen((v) => !v)}
      >
        <span aria-hidden="true">•••</span>
      </button>
      {open && (
        <ul className={`menu__list menu__list--${align}`} role="menu">
          {items
            .filter((item) => !item.hidden)
            .map((item) => (
              <li key={item.label} role="none">
                <button
                  type="button"
                  role="menuitem"
                  className={`menu__item${item.danger ? ' menu__item--danger' : ''}`}
                  disabled={item.disabled}
                  onClick={() => {
                    setOpen(false)
                    item.onSelect()
                  }}
                >
                  {item.label}
                </button>
              </li>
            ))}
        </ul>
      )}
    </div>
  )
}

/**
 * Filtro suspenso com múltipla escolha (Disciplinas, Séries, Turmas) ou escolha
 * única (Status).
 */
export function FilterSelect({ label, options, value, onChange, multiple = false }) {
  const [open, setOpen] = useState(false)
  const ref = useRef(null)
  useDismiss(ref, () => setOpen(false), open)

  const selected = multiple ? value ?? [] : value ? [value] : []
  const summary = selected.length === 0 ? label : selected.length === 1
    ? options.find((o) => o.value === selected[0])?.label ?? label
    : `${label} (${selected.length})`

  const toggle = (optionValue) => {
    if (!multiple) {
      onChange(value === optionValue ? '' : optionValue)
      setOpen(false)
      return
    }
    const next = selected.includes(optionValue)
      ? selected.filter((v) => v !== optionValue)
      : [...selected, optionValue]
    onChange(next)
  }

  return (
    <div className="filter" ref={ref}>
      <button
        type="button"
        className={`filter__trigger${selected.length ? ' filter__trigger--active' : ''}`}
        aria-expanded={open}
        onClick={() => setOpen((v) => !v)}
      >
        <span className="filter__value" title={summary}>{summary}</span>
        <IconChevronDown className="filter__caret" />
      </button>
      {open && (
        <div className="filter__panel">
          {options.map((option) => (
            <label key={option.value} className="filter__option">
              <input
                type={multiple ? 'checkbox' : 'radio'}
                checked={selected.includes(option.value)}
                onChange={() => toggle(option.value)}
              />
              <span>{option.label}</span>
            </label>
          ))}
          {selected.length > 0 && (
            <button
              type="button"
              className="filter__clear"
              onClick={() => {
                onChange(multiple ? [] : '')
                setOpen(false)
              }}
            >
              Limpar
            </button>
          )}
        </div>
      )}
    </div>
  )
}

const FOCUSABLE = 'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), summary, [tabindex]:not([tabindex="-1"])'

/** Tab depois do último volta ao primeiro, e Shift+Tab ao contrário. */
function keepTabInside(e) {
  if (e.key !== 'Tab') return
  const box = e.currentTarget
  const items = [...box.querySelectorAll(FOCUSABLE)].filter((el) => el.getClientRects().length > 0)
  if (items.length === 0) return
  const at = document.activeElement
  const edge = e.shiftKey ? at === items[0] || at === box : at === items[items.length - 1]
  if (!edge) return
  e.preventDefault()
  items[e.shiftKey ? items.length - 1 : 0].focus()
}

/** Diálogo modal. */
/** `side` abre como painel à direita (detalhe de um item da lista). */
export function Modal({ title, children, onClose, footer, wide = false, side = false }) {
  const titleId = useId()
  const boxRef = useRef(null)
  // Lido na primeira renderização, antes de um campo com autoFocus tomar o foco.
  const [opener] = useState(() => document.activeElement)

  // O foco entra no diálogo ao abrir e volta a quem abriu ao fechar. Sem isto,
  // quem usa teclado ou leitor de tela continuava na página de trás. Campo com
  // autoFocus já está focado aqui e fica como está.
  useEffect(() => {
    const box = boxRef.current
    if (!box.contains(document.activeElement)) box.focus()
    return () => {
      if (opener instanceof HTMLElement && opener.isConnected) opener.focus()
    }
  }, [opener])

  useEffect(() => {
    const onKey = (e) => {
      if (e.key === 'Escape') onClose()
    }
    document.addEventListener('keydown', onKey)
    // Trava o scroll do fundo enquanto o diálogo está aberto.
    const previous = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.removeEventListener('keydown', onKey)
      document.body.style.overflow = previous
    }
  }, [onClose])

  return (
    <div className={`overlay${side ? ' overlay--side' : ''}`} onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
      <div
        className={`modal${side ? ' modal--side' : ''}${wide ? ' modal--wide' : ''}`}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        ref={boxRef}
        tabIndex={-1}
        onKeyDown={keepTabInside}
      >
        <header className="modal__head">
          <h2 className="modal__title" id={titleId}>
            {title}
          </h2>
          <button type="button" className="modal__close" onClick={onClose} aria-label="Fechar">
            <IconClose />
          </button>
        </header>
        <div className="modal__body">{children}</div>
        {footer && <footer className="modal__foot">{footer}</footer>}
      </div>
    </div>
  )
}

/** Campo de texto rotulado. */
export function Field({ label, hint, error, children, htmlFor }) {
  return (
    <div className={`field${error ? ' field--error' : ''}`}>
      <label className="field__label" htmlFor={htmlFor}>
        {label}
      </label>
      {children}
      {error ? (
        <span className="field__error">{error}</span>
      ) : (
        hint && <span className="field__hint">{hint}</span>
      )}
    </div>
  )
}

/**
 * Textarea de uma linha que cresce com o texto. Ajusta ao montar, a cada
 * mudança de valor e no redimensionamento: texto vindo da IA com mais de uma
 * linha abria cortado, porque a altura só mudava quando o professor digitava
 * (QA IA-PROFESSOR A-12).
 */
function AutoGrowTextarea({ value, ...props }) {
  const ref = useRef(null)
  useLayoutEffect(() => {
    const el = ref.current
    if (!el) return undefined
    const fit = () => {
      el.style.height = 'auto'
      // border-box: a altura inclui a borda, que o scrollHeight não conta.
      const border = el.offsetHeight - el.clientHeight
      el.style.height = `${el.scrollHeight + border}px`
    }
    fit()
    window.addEventListener('resize', fit)
    return () => window.removeEventListener('resize', fit)
  }, [value])
  return <textarea ref={ref} rows={1} value={value} {...props} />
}
/**
 * Lista editável de textos (objetivos, recursos, critérios).
 *
 * Vira exatamente o array que o backend guarda — sem editor de texto rico, que
 * está fora do escopo desta iteração.
 */
export function EditableList({ items, onChange, placeholder, addLabel = 'Adicionar item' }) {
  const update = (index, text) => {
    const next = [...items]
    next[index] = text
    onChange(next)
  }
  const remove = (index) => onChange(items.filter((_, i) => i !== index))

  return (
    <div className="editable-list">
      {items.map((item, index) => (
        <div className="editable-list__row" key={index}>
          <AutoGrowTextarea
            className="editable-list__input"
            value={item}
            placeholder={placeholder}
            onChange={(e) => update(index, e.target.value)}
          />
          <button
            type="button"
            className="editable-list__remove"
            onClick={() => remove(index)}
            aria-label="Remover item"
          >
            <IconClose />
          </button>
        </div>
      ))}
      <button type="button" className="editable-list__add" onClick={() => onChange([...items, ''])}>
        + {addLabel}
      </button>
    </div>
  )
}
