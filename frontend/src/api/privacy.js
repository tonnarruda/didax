import { request } from './client.js'

/** Registro de finalidade e base legal dos dados do aluno (F4-03). */
export function getPrivacyCatalog(signal) {
  return request('/privacy/catalog', { signal })
}

/** Baixa os dados do aluno em JSON (acesso e portabilidade, LGPD art. 18). */
export async function downloadStudentData(studentId) {
  const response = await request(`/privacy/students/${encodeURIComponent(studentId)}/export`, { raw: true })
  const blob = await response.blob()
  const disposition = response.headers.get('Content-Disposition') ?? ''
  const filename = disposition.match(/filename="([^"]+)"/)?.[1] ?? `dados-aluno-${studentId}.json`
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
  return filename
}

/** Anonimiza o aluno; confirm é o nome dele, digitado pela administração. */
export function anonymizeStudent(studentId, confirm) {
  return request(`/privacy/students/${encodeURIComponent(studentId)}/anonymize`, { method: 'POST', body: { confirm } })
}

/** Exclui o cadastro de um aluno sem histórico (cadastro por engano). */
export function deleteStudent(studentId, confirm) {
  return request(`/privacy/students/${encodeURIComponent(studentId)}/delete`, { method: 'POST', body: { confirm } })
}
