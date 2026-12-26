import { LEVEL_OPTIONS, aptitude, comparison } from '../../lib/readingDiagnosis.js'
import { bareWord } from '../../lib/readingReview.js'
import { Banner, Chip } from '../ui.jsx'

/**
 * Diagnóstico da leitura, só para a escola. edit é a mudança de categoria em
 * aberto ({ level, reason }); sem onEdit, a tela é só de consulta.
 */
export default function ReadingDiagnosis({ attempt, edit, onEdit, onSave, onRetry, busy }) {
  const d = attempt.diagnosis
  if (!d && !onRetry) return null
  const verdict = aptitude(d)
  const rows = comparison(d, attempt.parts.find((p) => p.part === 'texto'))
  const done = d?.status === 'pronto'
  return (
    <section className="lit-crit" aria-label="Diagnóstico">
      <h3 className="lit-h3">Diagnóstico</h3>
      <div aria-live="polite" className="lit-diag__head">
        {!d && <p className="lit-muted">Esta leitura foi medida antes de o diagnóstico existir.</p>}
        {d?.status === 'pendente' && <p className="lit-muted">A IA está analisando a leitura. O resultado aparece aqui em instantes.</p>}
        {d?.status === 'falhou' && <p className="lit-muted">A IA não conseguiu analisar esta leitura. As medidas abaixo continuam valendo.</p>}
        {done && <span className="lit-level">{d.level_label}</span>}
        {done && verdict && <Chip tone={verdict.tone}>{verdict.label}</Chip>}
        {done && d.set_by_teacher && <Chip tone="amber">Categoria definida pelo professor</Chip>}
      </div>
      {onRetry && (!d || d.status === 'falhou') && (
        <div className="lit-actions">
          <button type="button" className="btn btn--ghost" onClick={onRetry} disabled={busy}>
            {d ? 'Tentar de novo' : 'Gerar diagnóstico'}
          </button>
        </div>
      )}
      {done && d.summary && <p className="lit-diag__text">{d.summary}</p>}
      {rows.length > 0 && (
        <ul className="lit-diag__marks" aria-label="Comparação com a referência da série">
          {rows.map((r) => (
            <li key={r.label}>
              <span>
                <strong>{r.label}:</strong> {r.value}
              </span>
              <span className="lit-muted">
                {r.met ? '✓ atingiu' : '✗ não atingiu'} a referência ({r.goal})
              </span>
            </li>
          ))}
        </ul>
      )}
      {done && d.cautions.map((c) => (
        <Banner key={c} tone="info">
          {c}
        </Banner>
      ))}
      {done && <Points title="O que o aluno já faz bem" items={d.strengths} />}
      {done && <Points title="Dificuldades" items={d.difficulties.map((x) => (x.words.length ? `${x.text} (${x.words.map(bareWord).join(', ')})` : x.text))} />}
      {done && <Points title="Próximos passos" items={d.next_steps} />}
      {onEdit && !edit && d?.status !== 'pendente' && (
        <div className="lit-actions">
          <button type="button" className="btn btn--subtle" onClick={() => onEdit({ level: verdict ? d.level : '', reason: '' })}>
            {verdict ? 'Mudar categoria' : 'Definir categoria'}
          </button>
        </div>
      )}
      {onEdit && edit && (
        <div className="lit-diag__edit">
          <label className="field">
            <span className="field__label">Categoria</span>
            <select className="select" value={edit.level} onChange={(e) => onEdit({ ...edit, level: e.target.value })}>
              <option value="" disabled>
                Escolha
              </option>
              {LEVEL_OPTIONS.map(([v, l]) => (
                <option key={v} value={v}>
                  {l}
                </option>
              ))}
            </select>
          </label>
          <label className="field">
            <span className="field__label">Motivo</span>
            <input className="input" value={edit.reason} onChange={(e) => onEdit({ ...edit, reason: e.target.value })} />
          </label>
          <div className="lit-actions">
            <button type="button" className="btn btn--primary" onClick={() => onSave(edit)} disabled={busy || !edit.level || !edit.reason.trim()}>
              Salvar categoria
            </button>
            <button type="button" className="btn btn--ghost" onClick={() => onEdit(null)} disabled={busy}>
              Cancelar
            </button>
          </div>
        </div>
      )}
      {d?.mark && <p className="lit-ai-note">Referência: {d.mark.source}. É uma meta para o fim do ano. {d.model && 'Análise feita por IA a partir das medidas; ouça a gravação antes de decidir.'}</p>}
    </section>
  )
}

function Points({ title, items }) {
  if (!items.length) return null
  return (
    <div>
      <h4 className="field__label">{title}</h4>
      <ul className="lit-list">
        {items.map((x, i) => (
          <li key={i}>{x}</li>
        ))}
      </ul>
    </div>
  )
}
