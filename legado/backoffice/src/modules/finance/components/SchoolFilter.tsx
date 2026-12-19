import { SelectFilter } from '@/components'

/** Escolha de escola a partir das escolas que a própria resposta trouxe. */
export function SchoolFilter({ value, onChange, schools }: { value: string; onChange: (v: string) => void; schools: { school_id: string; school_name: string }[] }) {
  const options = [...schools].sort((a, b) => a.school_name.localeCompare(b.school_name, 'pt-BR')).map((s) => ({ value: s.school_id, label: s.school_name }))
  return <SelectFilter label="Escola" value={value} onChange={onChange} options={options} allLabel="Todas as escolas" />
}
