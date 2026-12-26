// Relatório da Fluência Leitora (PRD FL-001 FL-013). Funções puras, testadas em
// readingReport.test.js.
import { PROSODY_LABEL } from './literacy.js'

const number = (v) => v.toLocaleString('pt-BR', { maximumFractionDigits: 1 })

/** Média com uma casa; travessão sem leitura. */
export const average = (v) => (v == null ? '—' : number(v))

/** Variação com sinal: "+8,2", "−3", "0". */
export function signed(v) {
  const r = Math.round(v * 10) / 10
  return r > 0 ? `+${number(r)}` : r < 0 ? `−${number(-r)}` : '0'
}

/** "Boa 3 · Média 2", só com o que aparece. */
export const prosodyCounts = (counts = {}) =>
  ['boa', 'media', 'baixa']
    .filter((k) => counts[k])
    .map((k) => `${PROSODY_LABEL[k]} ${counts[k]}`)
    .join(' · ') || '—'

/** Evolução de uma turma ou série: variação média e de quantos alunos ela vem. */
export function groupChange(s) {
  if (!s.compared) return { main: '—', note: s.students ? 'sem leituras comparáveis' : '' }
  return {
    main: `${signed(s.words_per_minute_change)} palavras/min`,
    note: `${s.compared} ${s.compared === 1 ? 'aluno comparado' : 'alunos comparados'}${s.same_text ? `, ${s.same_text === s.compared ? 'todos' : s.same_text} no mesmo texto` : ''}`,
  }
}

const WHY = { uma_leitura: 'só uma leitura no período', textos_nao_equivalentes: 'leu textos que não se comparam' }

/** Do início ao fim de um aluno, com os avisos que mudam a interpretação. */
export function studentChange(st) {
  const c = st.comparison
  if (!c) return { main: '—', note: WHY[st.no_comparison] ?? '' }
  const points = Math.round((c.last.accuracy - c.first.accuracy) * 100)
  const from = PROSODY_LABEL[c.first.prosody_label]
  const to = PROSODY_LABEL[c.last.prosody_label]
  return {
    main: `${signed(c.last.words_per_minute - c.first.words_per_minute)} palavras/min`,
    note: [
      `precisão ${signed(points)} ${Math.abs(points) === 1 ? 'ponto' : 'pontos'}`,
      from && to && from !== to && `expressividade de ${from.toLowerCase()} para ${to.toLowerCase()}`,
      c.same_text && 'mesmo texto relido',
      c.other_rule && 'medidas por versões diferentes do sistema',
    ]
      .filter(Boolean)
      .join(' · '),
  }
}
