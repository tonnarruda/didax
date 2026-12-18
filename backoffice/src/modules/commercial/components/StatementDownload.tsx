import { useState } from 'react'
import { Button, MonthPicker } from '@/components'
import { useMutation } from '@/hooks/useMutation'
import { currentMonth } from '@/utils/format'
import { commercialApi } from '../services/api'

/** Baixa o extrato de créditos de IA do mês em CSV (GET /credits/statement.csv). */
export function StatementDownload({ schoolId }: { schoolId: string }) {
  const [period, setPeriod] = useState(currentMonth())
  const { run, busy } = useMutation((p: string) => commercialApi.downloadStatement(schoolId, p))
  return (
    <div className="filter-bar">
      <div className="filter-bar__fields">
        <MonthPicker label="Mês do extrato" value={period} onChange={setPeriod} />
      </div>
      <div className="filter-bar__actions">
        <Button onClick={() => run(period)} busy={busy} disabled={!period}>
          Baixar extrato (CSV)
        </Button>
      </div>
    </div>
  )
}
