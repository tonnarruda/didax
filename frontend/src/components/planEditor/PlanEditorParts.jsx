import { createContext, useContext, useLayoutEffect, useRef, useState } from 'react'

import { useConfirm } from '../Confirm.jsx'
import Tuco from '../Tuco.jsx'
import { Spinner } from '../ui.jsx'
import { IconChevronDown, IconPencil, IconPlus, IconSparkles, IconTrash } from '../icons/Icons.jsx'

/**
 * Peças do editor do plano de aula. Mesmo padrão visual do didax-app
 * (features/plans/editor): cartão por seção, texto que vira caixa de edição
 * no lugar, etapas em modo leitura com edição por formulário e o painel do
 * Tuco ao lado. Estilos em pages/PlanEditorPage.css, prefixo `pe-`.
 */

/** Plano somente leitura (papel, arquivado, lixeira): some todo controle de edição. */
export const ReadOnlyContext = createContext(false)

/** Habilidades do plano (código + descrição), para as etapas mostrarem a descrição. */
export const PlanSkillsContext = createContext([])

const cx = (...parts) => parts.filter(Boolean).join(' ')

export function Button({ variant = 'primary', className, type = 'button', ...props }) {
  return <button type={type} className={cx('pe-btn', `pe-btn--${variant}`, className)} {...props} />
}

/** Cartão de uma seção do plano: título, ação à direita e conteúdo. */
export function SectionCard({ id, title, action, children, className }) {
  return (
    <section className={cx('pe-card', className)} id={id}>
      <div className="pe-card__head">
        <h3 className="pe-card__title">{title}</h3>
        {action}
      </div>
      {children}
    </section>
  )
}

/**
 * Título editável com cara de h1, no cabeçalho do editor (plano, avaliação):
 * quebra linha como o título do didax-app em vez de cortar o texto. Enter não
 * cria parágrafo (o título é uma linha só).
 */
export function TitleField({ value, readOnly, onChange, label, placeholder = label, id }) {
  const ref = useRef(null)
  useLayoutEffect(() => {
    const el = ref.current
    if (!el) return undefined
    const fit = () => {
      el.style.height = 'auto'
      el.style.height = `${el.scrollHeight}px`
    }
    fit()
    window.addEventListener('resize', fit)
    return () => window.removeEventListener('resize', fit)
  }, [value])
  return (
    <textarea
      ref={ref}
      id={id}
      rows={1}
      className="pe-head__title"
      value={value}
      readOnly={readOnly}
      onChange={(e) => onChange(e.target.value.replace(/\n/g, ' '))}
      onKeyDown={(e) => e.key === 'Enter' && e.preventDefault()}
      placeholder={placeholder}
      aria-label={label}
    />
  )
}

/** Selo pequeno (status, duração, versão). */
export function Tag({ children, tone = 'neutral' }) {
  return <span className={`pe-tag pe-tag--${tone}`}>{children}</span>
}

/** Rótulo + controle + dica, como o Field do didax-app. */
export function Field({ label, htmlFor, required, optional, hint, children }) {
  return (
    <div className="pe-field">
      <label className="pe-field__label" htmlFor={htmlFor}>
        {label}
        {required && (
          <span className="pe-field__req" aria-hidden="true">
            {' '}
            *
          </span>
        )}
        {optional && <span className="pe-field__opt"> opcional</span>}
      </label>
      {children}
      {hint && <p className="pe-field__hint">{hint}</p>}
    </div>
  )
}

/** Excluir com confirmação: o item some do plano. */
export function DeleteButton({ label, onConfirm, message }) {
  const readOnly = useContext(ReadOnlyContext)
  const confirm = useConfirm()
  if (readOnly) return null
  return (
    <button
      type="button"
      aria-label={`Excluir ${label}`}
      className="pe-icon-btn pe-icon-btn--danger"
      onClick={async () => {
        const ok = await confirm({
          title: `Excluir ${label}?`,
          message: message ?? 'Isso tira o item do plano. Dá para adicionar de novo depois.',
          confirmLabel: 'Excluir',
          cancelLabel: 'Voltar',
          tone: 'danger',
        })
        if (ok) onConfirm()
      }}
    >
      <IconTrash />
    </button>
  )
}

export function EditButton({ label, onClick }) {
  return (
    <button type="button" aria-label={`Editar ${label}`} className="pe-icon-btn" onClick={onClick}>
      <IconPencil />
    </button>
  )
}

/**
 * Texto que vira caixa de edição no lugar. Em lista (objetivo, critério),
 * salvar vazio é recusado: para apagar, use o botão de excluir. Em campo
 * único (metodologia, tarefa de casa), `allowEmpty` deixa limpar.
 */
export function EditableText({
  value,
  onSave,
  label,
  rows = 2,
  onDelete,
  placeholder,
  emptyText,
  startEditing = false,
  allowEmpty = false,
  maxLength,
}) {
  const readOnly = useContext(ReadOnlyContext)
  const [editing, setEditing] = useState(startEditing)
  const [draft, setDraft] = useState(value)
  const shown = value?.trim() ? value : null

  if (readOnly) {
    return <p className={cx('pe-text', !shown && 'pe-text--muted')}>{shown ?? emptyText ?? '—'}</p>
  }

  if (editing) {
    const cancel = () => {
      setDraft(value)
      setEditing(false)
      if (!value) onDelete?.()
    }
    return (
      <div className="pe-edit">
        <textarea
          className="pe-textarea"
          aria-label={label}
          rows={rows}
          value={draft}
          placeholder={placeholder}
          maxLength={maxLength}
          autoFocus
          onChange={(e) => setDraft(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Escape') {
              e.stopPropagation()
              cancel()
            }
          }}
        />
        <div className="pe-actions">
          <Button variant="ghost" onClick={cancel}>
            Cancelar
          </Button>
          <Button
            disabled={!allowEmpty && !draft.trim()}
            onClick={() => {
              onSave(draft.trim())
              setEditing(false)
            }}
          >
            Salvar
          </Button>
        </div>
      </div>
    )
  }

  return (
    <div className="pe-editable">
      <p className={cx('pe-text', 'pe-editable__text', !shown && 'pe-text--muted')}>{shown ?? emptyText ?? '—'}</p>
      <EditButton
        label={label}
        onClick={() => {
          setDraft(value ?? '')
          setEditing(true)
        }}
      />
      {onDelete && <DeleteButton label={label} onConfirm={onDelete} />}
    </div>
  )
}

/**
 * Lista de textos (objetivos, critérios, recursos): cada linha edita no
 * lugar; "Adicionar" abre uma caixa nova no fim.
 */
export function TextList({ items, onChange, itemLabel, addLabel, placeholder, emptyText, grid = false }) {
  const readOnly = useContext(ReadOnlyContext)
  const [adding, setAdding] = useState(false)
  return (
    <>
      <ul className={grid ? 'pe-grid-list' : 'pe-divided'}>
        {items.map((item, i) => (
          <li key={`${i}-${item}`}>
            <EditableText
              label={`${itemLabel} ${i + 1}`}
              value={item}
              placeholder={placeholder}
              onSave={(v) => onChange(items.map((x, j) => (j === i ? v : x)))}
              onDelete={() => onChange(items.filter((_, j) => j !== i))}
            />
          </li>
        ))}
        {adding && (
          <li>
            <EditableText
              label={`novo ${itemLabel}`}
              value=""
              startEditing
              placeholder={placeholder}
              onSave={(v) => {
                onChange([...items, v])
                setAdding(false)
              }}
              onDelete={() => setAdding(false)}
            />
          </li>
        )}
      </ul>
      {items.length === 0 && !adding && <p className="pe-empty">{emptyText}</p>}
      {!readOnly && !adding && (
        <Button variant="secondary" className="pe-self-start" onClick={() => setAdding(true)}>
          <IconPlus /> {addLabel}
        </Button>
      )}
    </>
  )
}

/** Código BNCC com a descrição oficial à vista (no celular não há hover). */
export function SkillList({ codes }) {
  const skills = useContext(PlanSkillsContext)
  return (
    <ul className="pe-skills">
      {codes.map((code) => {
        const description = skills.find((s) => s.code === code)?.description
        return (
          <li key={code} className="pe-skills__item">
            <SkillCode code={code} />
            {description && <span className="pe-skills__desc">{description}</span>}
          </li>
        )
      })}
    </ul>
  )
}

export function SkillCode({ code }) {
  return <span className="pe-skill-code">{code}</span>
}

/** Ajustes do Tuco: o professor vê o que a IA sugere e decide. */
export function TucoBox({ title, children }) {
  return (
    <div className="pe-tuco">
      <Tuco className="pe-tuco__img" />
      <div className="pe-tuco__body">
        <p className="pe-tuco__title">{title}</p>
        {children}
      </div>
    </div>
  )
}

/* --------------------------------------------------------------- roteiro -- */

// Cor de cada etapa na linha do tempo. O plano do legado não tem tipo de
// etapa, então a cor segue a ordem: abertura, meio, prática, fechamento.
const BAR_TONES = ['violet', 'primary', 'positive', 'warning']
const barTone = (i, n) => (i === 0 ? 'violet' : i === n - 1 && n > 1 ? 'warning' : BAR_TONES[1 + ((i - 1) % 2)])

export function Timeline({ stages, total }) {
  const sum = stages.reduce((n, s) => n + (Number(s.duration_minutes) || 0), 0)
  const mismatch = total > 0 && stages.length > 0 && sum !== total
  return (
    <div className="pe-timeline">
      <div className="pe-timeline__head">
        <p className="pe-timeline__total">Tempo total: {total || 0} min</p>
        {mismatch && (
          <p role="status" className="pe-timeline__warn">
            As etapas somam {sum} min; a aula tem {total} min.{' '}
            {sum > total ? `Sobram ${sum - total} min.` : `Faltam ${total - sum} min.`}
          </p>
        )}
      </div>
      <div className="pe-timeline__bar" aria-hidden="true">
        {stages.map((s, i) => (
          <span
            key={i}
            className={`pe-bar--${barTone(i, stages.length)}`}
            style={{ flexGrow: Math.max(Number(s.duration_minutes) || 0, 1) }}
          />
        ))}
      </div>
      <ul className="pe-timeline__legend">
        {stages.map((s, i) => (
          <li key={i}>
            <span aria-hidden="true" className={`pe-dot pe-bar--${barTone(i, stages.length)}`} />
            {i + 1}. {s.name || 'Etapa sem nome'} · {Number(s.duration_minutes) || 0} min
          </li>
        ))}
      </ul>
    </div>
  )
}

function StageForm({ stage, index, onSave, onCancel }) {
  const [d, setD] = useState(stage)
  const set = (patch) => setD((x) => ({ ...x, ...patch }))
  const id = (f) => `pe-stage-${index}-${f}`
  return (
    <div className="pe-form">
      <div className="pe-form__row">
        <Field label="Nome da etapa" htmlFor={id('name')} required>
          <input
            id={id('name')}
            className="pe-input"
            value={d.name}
            autoFocus
            onChange={(e) => set({ name: e.target.value })}
            placeholder="Ex.: Abertura com pergunta-problema"
          />
        </Field>
        <Field label="Duração (min)" htmlFor={id('dur')}>
          <input
            id={id('dur')}
            className="pe-input"
            type="number"
            inputMode="numeric"
            min={0}
            max={300}
            value={d.duration_minutes || ''}
            placeholder="0"
            onChange={(e) => set({ duration_minutes: Number(e.target.value) || 0 })}
          />
        </Field>
      </div>
      <Field label="O que acontece na etapa" htmlFor={id('desc')} optional>
        <textarea id={id('desc')} className="pe-textarea" rows={2} value={d.description ?? ''} onChange={(e) => set({ description: e.target.value })} />
      </Field>
      <Field label="Fala ou instrução do professor" htmlFor={id('teacher')} optional>
        <textarea
          id={id('teacher')}
          className="pe-textarea"
          rows={3}
          value={d.teacher_script ?? ''}
          placeholder='Ex.: Pergunte: "Quem já dividiu uma pizza com alguém?"'
          onChange={(e) => set({ teacher_script: e.target.value })}
        />
      </Field>
      <Field label="O que os alunos fazem" htmlFor={id('students')} optional>
        <textarea
          id={id('students')}
          className="pe-textarea"
          rows={3}
          value={d.student_action ?? ''}
          placeholder="Ex.: Em duplas, dobram a tira em 4 partes e pintam 2"
          onChange={(e) => set({ student_action: e.target.value })}
        />
      </Field>
      <Field label="Habilidades BNCC da etapa" htmlFor={id('skills')} optional hint="Códigos separados por vírgula.">
        <input
          id={id('skills')}
          className="pe-input"
          value={(d.skills ?? []).join(', ')}
          placeholder="Ex.: EF05MA03"
          onChange={(e) =>
            set({
              skills: e.target.value
                .split(',')
                .map((c) => c.trim())
                .filter(Boolean),
            })
          }
        />
      </Field>
      <div className="pe-actions">
        <Button variant="ghost" onClick={onCancel}>
          Cancelar
        </Button>
        <Button disabled={!d.name?.trim()} onClick={() => onSave({ ...d, name: d.name.trim() })}>
          Salvar etapa
        </Button>
      </div>
    </div>
  )
}

export function StageCard({ stage, index, onSave, onDelete, startEditing = false, onCancelNew }) {
  const readOnly = useContext(ReadOnlyContext)
  const [editing, setEditing] = useState(startEditing)
  return (
    <li className="pe-card pe-item">
      <div className="pe-item__head">
        <div className="pe-item__title-wrap">
          <h3 className="pe-card__title">
            Etapa {index + 1}: {stage.name || 'Nova etapa'}
          </h3>
          <div>
            <Tag tone="primary">{Number(stage.duration_minutes) || 0} min</Tag>
          </div>
        </div>
        {!editing && !readOnly && (
          <div className="pe-item__tools">
            <EditButton label={`etapa ${index + 1}`} onClick={() => setEditing(true)} />
            <DeleteButton label={`etapa ${index + 1}`} onConfirm={onDelete} />
          </div>
        )}
      </div>

      {editing ? (
        <StageForm
          stage={stage}
          index={index}
          onCancel={() => {
            setEditing(false)
            onCancelNew?.()
          }}
          onSave={(s) => {
            onSave(s)
            setEditing(false)
          }}
        />
      ) : (
        <>
          {stage.description && <p className="pe-text pe-text--strong">{stage.description}</p>}
          {(stage.teacher_script || stage.student_action) && (
            <div className="pe-two-col">
              <div className="pe-stack-1">
                <p className="pe-overline">Fala do professor</p>
                <p className="pe-text">{stage.teacher_script || '—'}</p>
              </div>
              <div className="pe-stack-1">
                <p className="pe-overline">O que os alunos fazem</p>
                <p className="pe-text">{stage.student_action || '—'}</p>
              </div>
            </div>
          )}
          {(stage.skills ?? []).length > 0 && (
            <div className="pe-stack-1">
              <p className="pe-overline">Habilidades BNCC</p>
              <SkillList codes={stage.skills} />
            </div>
          )}
        </>
      )}
    </li>
  )
}

function ActivityForm({ activity, index, onSave, onCancel }) {
  const [d, setD] = useState(activity)
  const set = (patch) => setD((x) => ({ ...x, ...patch }))
  const id = (f) => `pe-act-${index}-${f}`
  return (
    <div className="pe-form">
      <div className="pe-form__row">
        <Field label="Título da atividade" htmlFor={id('title')} required>
          <input id={id('title')} className="pe-input" value={d.title} autoFocus onChange={(e) => set({ title: e.target.value })} />
        </Field>
        <Field label="Duração (min)" htmlFor={id('dur')}>
          <input
            id={id('dur')}
            className="pe-input"
            type="number"
            inputMode="numeric"
            min={0}
            value={d.duration_minutes || ''}
            placeholder="0"
            onChange={(e) => set({ duration_minutes: Number(e.target.value) || 0 })}
          />
        </Field>
      </div>
      <Field label="Como a atividade funciona" htmlFor={id('desc')} optional>
        <textarea id={id('desc')} className="pe-textarea" rows={3} value={d.description ?? ''} onChange={(e) => set({ description: e.target.value })} />
      </Field>
      <div className="pe-actions">
        <Button variant="ghost" onClick={onCancel}>
          Cancelar
        </Button>
        <Button disabled={!d.title?.trim()} onClick={() => onSave({ ...d, title: d.title.trim() })}>
          Salvar atividade
        </Button>
      </div>
    </div>
  )
}

/** Atividades em classe: lista com edição por formulário, como as etapas. */
export function ActivityList({ activities, onChange }) {
  const readOnly = useContext(ReadOnlyContext)
  const [editing, setEditing] = useState(null) // índice, ou 'new'
  const blank = { title: '', description: '', duration_minutes: 0 }
  return (
    <>
      <ul className="pe-divided">
        {activities.map((a, i) => (
          <li key={i} className="pe-activity">
            {editing === i ? (
              <ActivityForm
                activity={a}
                index={i}
                onCancel={() => setEditing(null)}
                onSave={(next) => {
                  onChange(activities.map((x, j) => (j === i ? next : x)))
                  setEditing(null)
                }}
              />
            ) : (
              <div className="pe-activity__row">
                <div className="pe-activity__main">
                  <p className="pe-activity__title">
                    {a.title || 'Atividade sem título'} {Number(a.duration_minutes) > 0 && <Tag>{a.duration_minutes} min</Tag>}
                  </p>
                  {a.description && <p className="pe-text">{a.description}</p>}
                </div>
                {!readOnly && (
                  <div className="pe-item__tools">
                    <EditButton label={`atividade ${i + 1}`} onClick={() => setEditing(i)} />
                    <DeleteButton
                      label={`atividade ${i + 1}`}
                      onConfirm={() => onChange(activities.filter((_, j) => j !== i))}
                    />
                  </div>
                )}
              </div>
            )}
          </li>
        ))}
        {editing === 'new' && (
          <li className="pe-activity">
            <ActivityForm
              activity={blank}
              index={activities.length}
              onCancel={() => setEditing(null)}
              onSave={(next) => {
                onChange([...activities, next])
                setEditing(null)
              }}
            />
          </li>
        )}
      </ul>
      {activities.length === 0 && editing !== 'new' && <p className="pe-empty">Nenhuma atividade em classe.</p>}
      {!readOnly && editing === null && (
        <Button variant="secondary" className="pe-self-start" onClick={() => setEditing('new')}>
          <IconPlus /> Adicionar atividade
        </Button>
      )}
    </>
  )
}

/* ------------------------------------------------- BNCC, critérios, recursos -- */

/**
 * Habilidades BNCC como no BnccField do didax-app: caixa com cada habilidade
 * em destaque (código em negrito + descrição) e "Vincular nova habilidade".
 * O legado não tem busca no catálogo: vincular abre código + descrição.
 */
export function BnccBox({ locked = [], skills, onChange }) {
  const readOnly = useContext(ReadOnlyContext)
  const [adding, setAdding] = useState(false)
  const [code, setCode] = useState('')
  const [description, setDescription] = useState('')
  const reset = () => {
    setAdding(false)
    setCode('')
    setDescription('')
  }
  const empty = locked.length === 0 && skills.length === 0
  return (
    <div className="pe-bncc">
      {empty && <p className="pe-bncc__empty">Nenhuma habilidade vinculada a este plano.</p>}
      {!empty && (
        <ul className="pe-bncc__list">
          {locked.map((s) => (
            <li key={`c-${s.code}`} className="pe-bncc__item">
              <p className="pe-bncc__text">
                <strong>{s.code}</strong> {s.description}
              </p>
            </li>
          ))}
          {skills.map((s, i) => (
            <li key={`s-${i}-${s.code}`} className="pe-bncc__item">
              <p className="pe-bncc__text">
                <strong>{s.code}</strong> {s.description}
              </p>
              {!readOnly && (
                <button
                  type="button"
                  aria-label={`Remover ${s.code}`}
                  className="pe-icon-btn pe-icon-btn--danger pe-icon-btn--lg"
                  onClick={() => onChange(skills.filter((_, j) => j !== i))}
                >
                  <IconTrash />
                </button>
              )}
            </li>
          ))}
        </ul>
      )}
      {!readOnly && adding && (
        <div className="pe-bncc__form">
          <div className="pe-skill-row">
            <input
              className="pe-input pe-skill-row__code"
              value={code}
              autoFocus
              placeholder="Código"
              aria-label="Código da habilidade"
              onChange={(e) => setCode(e.target.value)}
            />
            <input
              className="pe-input"
              value={description}
              placeholder="Descrição da habilidade"
              aria-label="Descrição da habilidade"
              onChange={(e) => setDescription(e.target.value)}
            />
          </div>
          <div className="pe-actions">
            <Button variant="ghost" onClick={reset}>
              Cancelar
            </Button>
            <Button
              disabled={!code.trim()}
              onClick={() => {
                onChange([...skills, { code: code.trim().toUpperCase(), description: description.trim() }])
                reset()
              }}
            >
              Vincular
            </Button>
          </div>
        </div>
      )}
      {!readOnly && !adding && (
        <Button variant="ghost" className="pe-self-start" onClick={() => setAdding(true)}>
          <IconPlus /> Vincular nova habilidade
        </Button>
      )}
    </div>
  )
}

/** Critérios de avaliação: um cartão por critério, como no didax-app. */
export function CriteriaList({ items, onChange, adding, setAdding }) {
  return (
    <ul className="pe-stack-4">
      {items.map((item, i) => (
        <CriterionCard
          key={`${i}-${item}`}
          value={item}
          index={i}
          onSave={(v) => onChange(items.map((x, j) => (j === i ? v : x)))}
          onDelete={() => onChange(items.filter((_, j) => j !== i))}
        />
      ))}
      {adding && (
        <CriterionCard
          key="new"
          value=""
          index={items.length}
          startEditing
          onSave={(v) => {
            onChange([...items, v])
            setAdding(false)
          }}
          onDelete={() => setAdding(false)}
        />
      )}
    </ul>
  )
}

function CriterionCard({ value, index, onSave, onDelete, startEditing = false }) {
  const readOnly = useContext(ReadOnlyContext)
  const [editing, setEditing] = useState(startEditing)
  const [draft, setDraft] = useState(value)
  const id = `pe-crit-${index}`
  return (
    <li className="pe-card pe-item">
      {editing ? (
        <div className="pe-form">
          <Field label="Critério" htmlFor={id} required>
            <textarea
              id={id}
              className="pe-textarea"
              rows={2}
              autoFocus
              value={draft}
              placeholder="Ex.: Participação nas atividades"
              onChange={(e) => setDraft(e.target.value)}
            />
          </Field>
          <div className="pe-actions">
            <Button
              variant="ghost"
              onClick={() => {
                setDraft(value)
                setEditing(false)
                if (!value) onDelete()
              }}
            >
              Cancelar
            </Button>
            <Button
              disabled={!draft.trim()}
              onClick={() => {
                onSave(draft.trim())
                setEditing(false)
              }}
            >
              Salvar critério
            </Button>
          </div>
        </div>
      ) : (
        <div className="pe-item__head">
          <h3 className="pe-card__title pe-item__title-wrap">{value}</h3>
          {!readOnly && (
            <div className="pe-item__tools">
              <EditButton
                label={`critério ${index + 1}`}
                onClick={() => {
                  setDraft(value)
                  setEditing(true)
                }}
              />
              <DeleteButton label={`o critério ${index + 1}`} onConfirm={onDelete} />
            </div>
          )}
        </div>
      )}
    </li>
  )
}

/** Recursos da aula em grade de cartões pequenos, só com excluir (didax-app). */
export function ResourceGrid({ items, onChange, adding, setAdding }) {
  const [name, setName] = useState('')
  return (
    <>
      {adding && (
        <div className="pe-subform">
          <Field label="Recurso" htmlFor="pe-res-new" required>
            <input
              id="pe-res-new"
              className="pe-input"
              autoFocus
              value={name}
              placeholder="Ex.: Mapa da Europa"
              onChange={(e) => setName(e.target.value)}
            />
          </Field>
          <div className="pe-actions">
            <Button
              variant="ghost"
              onClick={() => {
                setName('')
                setAdding(false)
              }}
            >
              Cancelar
            </Button>
            <Button
              disabled={!name.trim()}
              onClick={() => {
                onChange([...items, name.trim()])
                setName('')
                setAdding(false)
              }}
            >
              Adicionar
            </Button>
          </div>
        </div>
      )}
      {items.length === 0 && <p className="pe-empty">Nenhum recurso listado.</p>}
      {items.length > 0 && (
        <ul className="pe-res-grid">
          {items.map((r, i) => (
            <li key={`${i}-${r}`} className="pe-res">
              <p className="pe-res__name">{r}</p>
              <DeleteButton label={`o recurso "${r}"`} onConfirm={() => onChange(items.filter((_, j) => j !== i))} />
            </li>
          ))}
        </ul>
      )}
    </>
  )
}

/* ------------------------------------------------------------ Tuco Copilot -- */

/**
 * Tuco Copilot como no didax-app: onde aplicar, ações rápidas da aba e
 * pedido livre. As demais ações do legado ficam em "Mais ações", fechado.
 * As ações aplicam direto no plano (versão nova no histórico); o resumo
 * aparece no aviso do topo da página.
 */
export function Copilot({
  quick,
  more = [],
  scope,
  setScope,
  tabLabel,
  aiBusy,
  busyLabel,
  disabled,
  onRun,
  instruction,
  setInstruction,
  onAsk,
  askKey,
  maxInstruction,
  chatHref,
  ChatLink,
  showTitle = true,
  idSuffix = '',
}) {
  const action = (item) => (
    <li key={item.key}>
      <Button variant="secondary" className="pe-btn--block" disabled={disabled} onClick={() => onRun(item)}>
        {aiBusy === item.key ? <Spinner /> : null}
        {item.label}
      </Button>
    </li>
  )
  return (
    <div className="pe-copilot">
      {showTitle && (
        <div className="pe-copilot__title">
          <IconSparkles />
          <h2>Tuco Copilot</h2>
        </div>
      )}

      {setScope && (
        <Field label="Aplicar ação em" htmlFor={`pe-scope${idSuffix}`}>
          <div className="pe-select-wrap">
            <select id={`pe-scope${idSuffix}`} className="pe-select" value={scope} onChange={(e) => setScope(e.target.value)}>
              <option value="plano">Todo o plano</option>
              <option value="aba">Só esta aba ({tabLabel})</option>
            </select>
            <IconChevronDown className="pe-select-wrap__icon" />
          </div>
        </Field>
      )}

      <div className="pe-copilot__group">
        <p className="pe-copilot__group-title">Ações rápidas</p>
        <ul className="pe-copilot__list">{quick.map(action)}</ul>
      </div>

      {more.length > 0 && (
        <details className="pe-more">
          <summary className="pe-more__summary">
            <IconChevronDown className="pe-more__chev" /> Mais ações
          </summary>
          <div className="pe-more__body">
            {more.map((group) => (
              <div key={group.title} className="pe-copilot__group">
                <p className="pe-overline">{group.title}</p>
                <ul className="pe-copilot__list">{group.items.map(action)}</ul>
              </div>
            ))}
          </div>
        </details>
      )}

      <form
        className="pe-copilot__ask"
        onSubmit={(e) => {
          e.preventDefault()
          if (instruction.trim() && !disabled) onAsk()
        }}
      >
        <Field label="Peça algo específico" htmlFor={`pe-ask${idSuffix}`}>
          <textarea
            id={`pe-ask${idSuffix}`}
            className="pe-textarea"
            rows={3}
            maxLength={maxInstruction}
            value={instruction}
            disabled={disabled}
            onChange={(e) => setInstruction(e.target.value)}
            placeholder="Ex.: transforme a introdução em um quiz rápido"
          />
        </Field>
        <Button type="submit" className="pe-self-end" disabled={disabled || !instruction.trim()}>
          {aiBusy === askKey ? <Spinner /> : null}
          Pedir ao Tuco
        </Button>
      </form>

      <div aria-live="polite">
        {busyLabel && (
          <p className="pe-copilot__busy">
            <Spinner /> O Tuco está preparando: {busyLabel}…
          </p>
        )}
      </div>

      {chatHref && ChatLink && (
        <ChatLink className="pe-link" to={chatHref}>
          Conversar com o Tuco sobre este plano
        </ChatLink>
      )}
    </div>
  )
}
