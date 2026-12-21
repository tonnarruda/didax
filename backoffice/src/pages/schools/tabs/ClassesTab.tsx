import { useMemo, useState } from 'react'
import { schoolOpsApi } from '@/api/schoolOps'
import { useAsync } from '@/hooks/useAsync'
import { DataTable, matches, SearchInput } from '@/ui'
import { formatNumber } from '@/utils/format'

/** Aba Turmas: só consulta. Quem monta as turmas é a escola. */
export function ClassesTab({ schoolId }: { schoolId: string }) {
  const state = useAsync(() => schoolOpsApi.classes(schoolId), [schoolId])
  const [q, setQ] = useState('')
  const rows = useMemo(() => state.data?.filter((c) => matches(q, c.name, c.grade, c.subject, c.owner_name)), [state.data, q])
  return (
    <DataTable
      rows={rows}
      rowKey={(c) => c.id}
      loading={state.loading}
      error={state.error}
      onRetry={state.reload}
      exportName={`turmas-${schoolId}`}
      caption="Turmas da escola"
      emptyTitle={q ? 'Nenhuma turma com essa busca' : 'Nenhuma turma cadastrada'}
      emptyMessage={q ? undefined : 'A escola ainda não montou as turmas.'}
      toolbar={<SearchInput value={q} onChange={setQ} placeholder="Turma, série, disciplina ou professor" label="Buscar turma" />}
      columns={[
        { key: 'name', header: 'Turma', primary: true, sort: (c) => c.name.toLowerCase(), csv: (c) => c.name, render: (c) => <span className="cell-title">{c.name}</span> },
        { key: 'grade', header: 'Série', sort: (c) => c.grade ?? '', csv: (c) => c.grade, render: (c) => c.grade || '—' },
        { key: 'subject', header: 'Disciplina', hideOnMobile: true, sort: (c) => c.subject ?? '', csv: (c) => c.subject, render: (c) => c.subject || '—' },
        { key: 'owner', header: 'Responsável', sort: (c) => c.owner_name.toLowerCase(), csv: (c) => c.owner_name, render: (c) => c.owner_name || '—' },
        { key: 'students', header: 'Alunos', align: 'right', sort: (c) => c.students, csv: (c) => c.students, render: (c) => formatNumber(c.students) },
      ]}
    />
  )
}
