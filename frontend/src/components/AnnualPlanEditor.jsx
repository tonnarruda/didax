import { useState } from 'react'

import { EditableList } from './ui.jsx'
import { IconPlus, IconSparkles, IconTrash } from './icons/Icons.jsx'
import { annualTotals, isSinglePeriod, periodKind, periodLessons, periodsLabel } from '../lib/annual.js'
import './AnnualPlanEditor.css'

/**
 * Editor do plano anual (FR-41): objetivos e competências do ano, uma aba por
 * período com as unidades (título, conteúdos, habilidades BNCC, aulas
 * previstas, metodologia) e a avaliação do período.
 *
 * Recebe o rascunho e `patch(mutate)` do editor de planos: cada mudança muta
 * uma cópia do rascunho, e o salvamento automático envia `content.annual`
 * inteiro, como o backend espera.
 */
export default function AnnualPlanEditor({ draft, patch, readOnly, onGenerateLessons }) {
  const annual = draft.content.annual
  const [periodIdx, setPeriodIdx] = useState(0)
  const idx = Math.min(periodIdx, Math.max(0, annual.periods.length - 1))
  const period = annual.periods[idx]
  const totals = annualTotals(annual)

  const editPeriod = (mutate) =>
    patch((d) => {
      mutate(d.content.annual.periods[idx])
      return d
    })

  return (
    <div className="ap" data-testid="annual-editor">
      <section className="ie-card ap-card" aria-labelledby="ap-overview">
        <h2 className="ie-card__title" id="ap-overview">
          {isSinglePeriod(annual) ? `Organização do ${periodKind(annual)}` : 'Organização do ano'}
        </h2>
        <dl className="ap-stats">
          <div>
            <dt>{isSinglePeriod(annual) ? 'Período' : 'Períodos'}</dt>
            <dd>{periodsLabel(annual)}</dd>
          </div>
          <div>
            <dt>Aulas por semana</dt>
            <dd>
              {readOnly ? (
                annual.lessons_per_week
              ) : (
                <input
                  className="input ap-num"
                  type="number"
                  min={0}
                  max={40}
                  aria-label="Aulas por semana"
                  value={annual.lessons_per_week}
                  onChange={(e) =>
                    patch((d) => {
                      d.content.annual.lessons_per_week = clampInt(e.target.value, 0, 40)
                      return d
                    })
                  }
                />
              )}
            </dd>
          </div>
          <div>
            <dt>Aulas previstas</dt>
            <dd data-testid="annual-total-lessons">{totals.lessons}</dd>
          </div>
          <div>
            <dt>Unidades</dt>
            <dd>{totals.units}</dd>
          </div>
          <div>
            <dt>Habilidades BNCC</dt>
            <dd>{totals.skills}</dd>
          </div>
        </dl>
      </section>

      <section className="ie-card ap-card" aria-labelledby="ap-objectives">
        <h2 className="ie-card__title" id="ap-objectives">
          Objetivos do ano
        </h2>
        {readOnly ? (
          <ul className="ap-list">
            {(draft.content.objectives ?? []).map((o, i) => (
              <li key={i}>{o}</li>
            ))}
          </ul>
        ) : (
          <EditableList
            items={draft.content.objectives ?? []}
            placeholder="Ex.: Resolver problemas com números racionais"
            addLabel="Adicionar objetivo"
            onChange={(objectives) => patch((d) => ((d.content.objectives = objectives), d))}
          />
        )}
      </section>

      <nav className="ap-periods" role="tablist" aria-label="Períodos do ano">
        {annual.periods.map((p, i) => (
          <button
            key={i}
            type="button"
            role="tab"
            aria-selected={i === idx}
            className={`ap-periods__tab${i === idx ? ' ap-periods__tab--on' : ''}`}
            onClick={() => setPeriodIdx(i)}
          >
            <span>{p.name}</span>
            <span className="ap-periods__sub">{lessonsLabel(periodLessons(p))}</span>
          </button>
        ))}
      </nav>

      {period && (
        <section className="ie-card ap-card" role="tabpanel" aria-label={period.name} data-testid="annual-period">
          <header className="ap-period-head">
            <h2 className="ie-card__title">{period.name}</h2>
            {period.start && period.end && (
              <span className="ap-muted">
                {brDate(period.start)} a {brDate(period.end)}
              </span>
            )}
          </header>

          {period.units.length === 0 && <p className="ap-muted">Nenhuma unidade neste período.</p>}

          <ol className="ap-units">
            {period.units.map((u, ui) => (
              <li key={ui} className="ap-unit" data-testid="annual-unit">
                <div className="ap-unit__row">
                  <label className="ap-field ap-field--grow">
                    <span className="ap-label">Unidade {ui + 1}</span>
                    <input
                      className="input"
                      value={u.title}
                      readOnly={readOnly}
                      aria-label={`Título da unidade ${ui + 1}`}
                      onChange={(e) => editPeriod((p) => (p.units[ui].title = e.target.value))}
                    />
                  </label>
                  <label className="ap-field">
                    <span className="ap-label">Aulas</span>
                    <input
                      className="input ap-num"
                      type="number"
                      min={0}
                      max={400}
                      readOnly={readOnly}
                      aria-label={`Aulas previstas da unidade ${ui + 1}`}
                      value={u.lessons}
                      onChange={(e) => editPeriod((p) => (p.units[ui].lessons = clampInt(e.target.value, 0, 400)))}
                    />
                  </label>
                  {!readOnly && (
                    <button
                      type="button"
                      className="ap-icon"
                      aria-label={`Remover unidade ${ui + 1}`}
                      onClick={() => editPeriod((p) => p.units.splice(ui, 1))}
                    >
                      <IconTrash />
                    </button>
                  )}
                </div>

                <div className="ap-field">
                  <span className="ap-label">Conteúdos</span>
                  {readOnly ? (
                    <ul className="ap-list">
                      {u.contents.map((c, ci) => (
                        <li key={ci}>{c}</li>
                      ))}
                    </ul>
                  ) : (
                    <EditableList
                      items={u.contents}
                      placeholder="Ex.: Frações equivalentes"
                      addLabel="Adicionar conteúdo"
                      onChange={(contents) => editPeriod((p) => (p.units[ui].contents = contents))}
                    />
                  )}
                </div>

                <SkillChips
                  skills={u.skills}
                  readOnly={readOnly}
                  unitLabel={`unidade ${ui + 1}`}
                  onChange={(skills) => editPeriod((p) => (p.units[ui].skills = skills))}
                />

                <label className="ap-field">
                  <span className="ap-label">
                    Metodologia <span className="ap-muted">opcional</span>
                  </span>
                  <textarea
                    className="textarea"
                    rows={2}
                    readOnly={readOnly}
                    value={u.methodology}
                    aria-label={`Metodologia da unidade ${ui + 1}`}
                    onChange={(e) => editPeriod((p) => (p.units[ui].methodology = e.target.value))}
                  />
                </label>

                {onGenerateLessons && (
                  <div className="ap-unit__actions">
                    <button type="button" className="btn btn--ai" onClick={() => onGenerateLessons(idx, ui)}>
                      <IconSparkles /> Gerar aulas desta unidade
                    </button>
                  </div>
                )}
              </li>
            ))}
          </ol>

          {!readOnly && (
            <button
              type="button"
              className="btn btn--ghost ap-add"
              onClick={() =>
                editPeriod((p) => p.units.push({ title: 'Nova unidade', contents: [], skills: [], lessons: 0, methodology: '' }))
              }
            >
              <IconPlus /> Adicionar unidade
            </button>
          )}

          <div className="ap-field ap-assessment">
            <span className="ap-label">Avaliação do período</span>
            {readOnly ? (
              <ul className="ap-list">
                {period.assessment.map((a, ai) => (
                  <li key={ai}>{a}</li>
                ))}
              </ul>
            ) : (
              <EditableList
                items={period.assessment}
                placeholder="Ex.: Avaliação escrita"
                addLabel="Adicionar instrumento"
                onChange={(assessment) => editPeriod((p) => (p.assessment = assessment))}
              />
            )}
          </div>
        </section>
      )}

      <section className="ie-card ap-card" aria-labelledby="ap-resources">
        <h2 className="ie-card__title" id="ap-resources">
          Recursos e observações
        </h2>
        {readOnly ? (
          <ul className="ap-list">
            {(draft.content.resources ?? []).map((r, i) => (
              <li key={i}>{r}</li>
            ))}
          </ul>
        ) : (
          <EditableList
            items={draft.content.resources ?? []}
            placeholder="Ex.: Livro didático"
            addLabel="Adicionar recurso"
            onChange={(resources) => patch((d) => ((d.content.resources = resources), d))}
          />
        )}
        <label className="ap-field">
          <span className="ap-label">Observações</span>
          <textarea
            className="textarea"
            rows={3}
            readOnly={readOnly}
            value={draft.content.notes ?? ''}
            onChange={(e) => patch((d) => ((d.content.notes = e.target.value), d))}
          />
        </label>
      </section>
    </div>
  )
}

/** Habilidades BNCC da unidade: chips com remover e campo para adicionar por código. */
function SkillChips({ skills, onChange, readOnly, unitLabel }) {
  const [draft, setDraft] = useState('')
  const add = () => {
    const code = draft.trim().toUpperCase()
    if (!code || skills.some((s) => s.code.toUpperCase() === code)) {
      setDraft('')
      return
    }
    onChange([...skills, { code, description: '' }])
    setDraft('')
  }
  return (
    <div className="ap-field">
      <span className="ap-label">Habilidades BNCC</span>
      <div className="ap-chips">
        {skills.map((s) => (
          <span key={s.code} className="ap-chip" title={s.description || s.code}>
            {s.code}
            {!readOnly && (
              <button type="button" aria-label={`Remover ${s.code} da ${unitLabel}`} onClick={() => onChange(skills.filter((x) => x.code !== s.code))}>
                ×
              </button>
            )}
          </span>
        ))}
        {skills.length === 0 && <span className="ap-muted">Nenhuma habilidade.</span>}
      </div>
      {!readOnly && (
        <div className="ap-chip-add">
          <input
            className="input"
            value={draft}
            placeholder="Código BNCC, ex.: EF05MA03"
            aria-label={`Adicionar habilidade à ${unitLabel}`}
            onChange={(e) => setDraft(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter') {
                e.preventDefault()
                add()
              }
            }}
          />
          <button type="button" className="btn btn--ghost btn--sm" onClick={add}>
            Adicionar
          </button>
        </div>
      )}
    </div>
  )
}

function clampInt(raw, min, max) {
  const n = Math.round(Number(raw))
  if (!Number.isFinite(n)) return min
  return Math.max(min, Math.min(max, n))
}

function lessonsLabel(n) {
  return n === 1 ? '1 aula' : `${n} aulas`
}

function brDate(iso) {
  const [y, m, d] = String(iso).split('-')
  return d && m && y ? `${d}/${m}/${y}` : iso
}
