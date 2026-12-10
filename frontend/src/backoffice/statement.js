/**
 * Extrato de créditos de IA da escola (SPEC-018 CR-13): o documento mensal
 * que o Didax envia à escola. Só créditos, nunca dinheiro.
 */

import { aiFeatureLabel } from './format.js'

// Como a liberação aparece para a escola. A observação do operador não entra:
// pode ser anotação interna do Didax.
const GRANT_FOR_SCHOOL = {
  pacote_vendido: 'Pacote de créditos contratado',
  cortesia: 'Créditos de cortesia',
  piloto: 'Créditos do piloto',
  compensacao: 'Créditos de compensação',
}

const MONTHS = ['janeiro', 'fevereiro', 'março', 'abril', 'maio', 'junho', 'julho', 'agosto', 'setembro', 'outubro', 'novembro', 'dezembro']

/** "2026-12" → "dezembro de 2026". */
export function monthLong(period = '') {
  const [y, m] = String(period).split('-').map(Number)
  if (!y || !m || m > 12) return period
  return `${MONTHS[m - 1]} de ${y}`
}

/** Dia no fuso da escola (Brasília), para agrupar as linhas: "2026-12-03". */
export function dayKey(iso) {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  return d.toLocaleDateString('sv-SE', { timeZone: 'America/Sao_Paulo' })
}

/** "2026-12-03" → "03/12". */
export function dayLabel(key = '') {
  const [, m, d] = key.split('-')
  return m && d ? `${d}/${m}` : key
}

/**
 * statementLines agrupa as movimentações do mês para a escola ler: os usos
 * da mesma pessoa na mesma funcionalidade no mesmo dia viram uma linha
 * ("3 usos"), e a devolução entra na linha do uso que devolveu. Liberações de
 * pacote e ajustes ficam em linhas próprias. Ordem cronológica.
 *
 * Cada linha: { key, day, kind: 'uso'|'liberacao'|'ajuste', who, what, uses, credits }
 * credits: positivo entra no saldo (liberação), negativo sai (uso, ajuste).
 */
export function statementLines(entries = []) {
  const out = []
  const byKey = new Map()
  for (const e of entries) {
    const day = dayKey(e.at)
    if (e.kind === 'debit' || e.kind === 'overage' || e.kind === 'refund') {
      const key = `uso|${day}|${e.user_id ?? ''}|${e.feature ?? ''}`
      let line = byKey.get(key)
      if (!line) {
        line = { key, day, kind: 'uso', who: e.user_name || 'Pessoa removida', what: aiFeatureLabel(e.feature), uses: 0, credits: 0 }
        byKey.set(key, line)
        out.push(line)
      }
      if (e.kind === 'refund') line.credits += e.credits
      else {
        line.uses += 1
        line.credits -= e.credits
      }
      continue
    }
    if (e.kind === 'grant') {
      out.push({ key: e.id, day, kind: 'liberacao', who: '', what: GRANT_FOR_SCHOOL[e.reason] ?? 'Pacote de créditos', uses: 0, credits: e.credits })
    } else if (e.kind === 'adjust') {
      out.push({ key: e.id, day, kind: 'ajuste', who: '', what: 'Ajuste nos pacotes', uses: 0, credits: -e.credits })
    }
  }
  // Uso todo devolvido (falha da IA) não é consumo: some do extrato.
  return out.filter((l) => !(l.kind === 'uso' && l.credits === 0))
}

/** Parte do uso do mês (0–100, inteiro), para as tabelas por pessoa e funcionalidade. */
export function shareOf(credits, total) {
  if (!total || total <= 0) return 0
  return Math.round((Math.max(credits, 0) / total) * 100)
}

/** Nome sugerido do PDF (o navegador usa o título da página). */
export function statementTitle(schoolName = '', period = '') {
  return `Extrato de créditos de IA - ${schoolName} - ${period}`.trim()
}
