import { formatDateTime } from '@/utils/format'
import { actionLabel, RESULT_LABELS, type AuditEntry } from '../types'

function cell(v: string | undefined): string {
  const s = (v ?? '').replace(/\r?\n/g, ' ')
  return /[";]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s
}

/** CSV da auditoria filtrada: `;` e BOM, para abrir no Excel em português. */
export function auditCsv(rows: AuditEntry[]): string {
  const head = ['Data e hora', 'Administrador', 'Ação', 'Código da ação', 'Escola', 'Recurso afetado', 'Detalhe', 'Resultado', 'Origem']
  const lines = rows.map((a) =>
    [formatDateTime(a.at), a.operator_email, actionLabel(a.action), a.action, a.school_id, a.target, a.detail, RESULT_LABELS[a.result] ?? a.result, a.origin]
      .map(cell)
      .join(';'),
  )
  return '﻿' + [head.join(';'), ...lines].join('\r\n')
}

export function downloadText(content: string, filename: string, type = 'text/csv;charset=utf-8') {
  const url = URL.createObjectURL(new Blob([content], { type }))
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}
