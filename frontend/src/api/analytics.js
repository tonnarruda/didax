import { request } from './client.js'

/**
 * Indicadores (F1-08). period vazio é o período atual; "2026-2" um período;
 * "2026" o ano todo. Os outros filtros são opcionais.
 */
export function getAnalytics({ period, classId, subject, grade, teacherId, studentId, assessmentId } = {}, signal) {
  return request('/analytics', {
    signal,
    query: {
      period: period || undefined, class_id: classId || undefined, subject: subject || undefined, grade: grade || undefined,
      teacher_id: teacherId || undefined, student_id: studentId || undefined, assessment_id: assessmentId || undefined,
    },
  })
}

function reportQuery({ period, compare, classId, subject, teacherId, studentId } = {}) {
  return {
    period: period || undefined, class_id: classId || undefined, subject: subject || undefined,
    teacher_id: teacherId || undefined, student_id: studentId || undefined,
    // Comparativo (F4-04): o segundo período.
    compare: compare || undefined,
  }
}

/** Um dos seis relatórios (F1-12), já em tabela. */
export function getReport(kind, filters, signal) {
  return request(`/analytics/reports/${encodeURIComponent(kind)}`, { signal, query: reportQuery(filters) })
}

/** Baixa o PDF do relatório (F1-13), com os mesmos filtros da tela. */
export async function downloadReportPDF(kind, filters) {
  const response = await request(`/analytics/reports/${encodeURIComponent(kind)}/pdf`, { query: reportQuery(filters), raw: true })
  const blob = await response.blob()
  const disposition = response.headers.get('Content-Disposition') ?? ''
  const filename = disposition.match(/filename="([^"]+)"/)?.[1] ?? `relatorio-${kind}.pdf`
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}

/** Inteligência de gestão (F4-05): tendências, habilidades críticas e alertas do período. */
export function getManagement(period, signal) {
  return request('/analytics/management', { signal, query: { period: period || undefined } })
}

/** Baixa o relatório executivo (F4-05). Gerar entra no histórico da escola. */
export async function downloadExecutivePDF(period) {
  const response = await request('/analytics/management/pdf', { query: { period: period || undefined }, raw: true })
  const blob = await response.blob()
  const disposition = response.headers.get('Content-Disposition') ?? ''
  const filename = disposition.match(/filename="([^"]+)"/)?.[1] ?? 'relatorio-executivo.pdf'
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}
