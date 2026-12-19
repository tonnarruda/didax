import { StatusBadge, type Column } from '@/components'
import { formatNumber } from '@/utils/format'
import type { SpendLine } from '../types'
import { formatMicroUSD, formatTokens, spendBRL } from '../utils/money'

/** Colunas de consumo comuns às tabelas por provedor, modelo e escola. */
export function spendColumns<T extends SpendLine>(): Column<T>[] {
  return [
    { key: 'calls', header: 'Chamadas', render: (l) => formatNumber(l.calls), sortValue: (l) => l.calls, align: 'right' },
    { key: 'in', header: 'Tokens entrada', render: (l) => formatTokens(l.input_tokens), sortValue: (l) => l.input_tokens, align: 'right' },
    { key: 'out', header: 'Tokens saída', render: (l) => formatTokens(l.output_tokens), sortValue: (l) => l.output_tokens, align: 'right' },
    {
      key: 'cache',
      header: 'Cache (lido / gravado)',
      render: (l) => `${formatTokens(l.cache_read_tokens)} / ${formatTokens(l.cache_write_tokens)}`,
      sortValue: (l) => l.cache_read_tokens + l.cache_write_tokens,
      align: 'right',
    },
    {
      key: 'cost',
      header: 'Custo (estimado)',
      render: (l) => (
        <>
          {spendBRL(l.cost_cents, l.cost_micro_usd)}
          <div className="cell-sub">{formatMicroUSD(l.cost_micro_usd)}</div>
        </>
      ),
      sortValue: (l) => l.cost_cents,
      align: 'right',
    },
    {
      key: 'errors',
      header: 'Falhas com consumo',
      render: (l) => (
        <>
          {formatNumber(l.errors)}
          {l.errors > 0 && <div className="cell-sub">{spendBRL(l.error_cost_cents, l.error_cost_micro_usd)}</div>}
        </>
      ),
      sortValue: (l) => l.errors,
      align: 'right',
    },
    {
      key: 'unpriced',
      header: 'Sem contabilização',
      render: (l) => (l.unpriced > 0 ? <StatusBadge tone="warn">{l.unpriced} sem preço</StatusBadge> : '0'),
      sortValue: (l) => l.unpriced,
      align: 'right',
    },
  ]
}
