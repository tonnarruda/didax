export interface DateRange {
  from: string
  to: string
}

/** Intervalo de datas (AAAA-MM-DD). Com mode="month", escolhe um mês (AAAA-MM). */
export function DateRangePicker({ value, onChange, label = 'Período' }: { value: DateRange; onChange: (r: DateRange) => void; label?: string }) {
  const invalid = value.from && value.to && value.from > value.to
  return (
    <fieldset className="filter daterange">
      <legend className="filter__label">{label}</legend>
      <input type="date" className="input" aria-label="De" value={value.from} max={value.to || undefined} onChange={(e) => onChange({ ...value, from: e.target.value })} />
      <span aria-hidden>até</span>
      <input type="date" className="input" aria-label="Até" value={value.to} min={value.from || undefined} onChange={(e) => onChange({ ...value, to: e.target.value })} />
      {invalid && <span className="field__error">A data inicial é depois da final.</span>}
    </fieldset>
  )
}

/** Escolha de mês (AAAA-MM), usada nos relatórios mensais da API. */
export function MonthPicker({ value, onChange, label = 'Mês' }: { value: string; onChange: (v: string) => void; label?: string }) {
  return (
    <label className="filter">
      <span className="filter__label">{label}</span>
      <input type="month" className="input" value={value} onChange={(e) => onChange(e.target.value)} />
    </label>
  )
}
