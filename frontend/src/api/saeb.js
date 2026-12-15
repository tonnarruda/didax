import { request } from './client.js'

/**
 * Descritores do Saeb alinhado à BNCC (SPEC-022 SA-01) da disciplina e da
 * série. A série vira o ano da matriz que a cobre (4º ano → matriz do 5º).
 */
export function searchSaeb({ subject = '', grade = '', q = '', limit = 200 } = {}, signal) {
  return request('/saeb/descriptors', { signal, query: { subject, grade, q, limit } })
}

/** Descrição dos descritores pedidos (no máximo 100 por chamada), para o tooltip. */
export function saebByCodes(codes, signal) {
  return request('/saeb/descriptors', { signal, query: { codes: codes.join(',') } })
}
