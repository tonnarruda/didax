/**
 * Inteligência de gestão (F4-05). A API manda os números e a evidência já
 * calculados; aqui ficam só rótulos e agrupamentos da tela.
 */

const DIRECTIONS = {
  queda: { label: 'Queda', tone: 'bad', arrow: '↓' },
  alta: { label: 'Alta', tone: 'good', arrow: '↑' },
  estavel: { label: 'Estável', tone: 'muted', arrow: '→' },
  sem_dados: { label: 'Sem comparação', tone: 'muted', arrow: '·' },
}

export function directionInfo(d) {
  return DIRECTIONS[d] ?? DIRECTIONS.sem_dados
}

const SIGNALS = {
  abaixo_media: 'Abaixo da média mínima',
  queda: 'Queda de desempenho',
  atencao: 'Muitos alunos em atenção',
  recorrente: 'Dificuldade recorrente',
}

export function signalLabel(kind) {
  return SIGNALS[kind] ?? kind
}

export function levelInfo(level) {
  return level === 'alto' ? { label: 'Risco alto', tone: 'bad' } : { label: 'Risco moderado', tone: 'warn' }
}

/** Número pt-BR com uma casa ("5,4"); "—" sem valor. */
export function score(v) {
  if (v === null || v === undefined) return '—'
  return (Math.round(v * 10) / 10).toFixed(1).replace('.', ',')
}

/** Diferença com sinal ("+1,2", "−7,0", "0,0"); "—" sem valor. */
export function delta(v) {
  if (v === null || v === undefined) return '—'
  const r = Math.round(v * 10) / 10
  if (r > 0) return `+${score(r)}`
  if (r < 0) return `−${score(-r)}`
  return '0,0'
}

/** Tendências por seção, na ordem da API; "sem dados" vai para o fim de cada seção. */
export function trendSections(trends = []) {
  const order = []
  const by = {}
  for (const t of trends) {
    if (!by[t.section]) {
      by[t.section] = []
      order.push(t.section)
    }
    by[t.section].push(t)
  }
  return order.map((section) => ({
    section,
    items: [...by[section]].sort((a, b) => (a.direction === 'sem_dados') - (b.direction === 'sem_dados')),
  }))
}

/** Cuidados de leitura de uma tendência. */
export function trendCaveats(t) {
  const out = []
  if (t.unequal_assessments) out.push('Quantidades diferentes de avaliações nos dois períodos')
  if (t.small_sample) out.push('Amostra pequena')
  return out
}

/** "3 de 5 turmas" para o resumo. */
export function ofTotal(n, total, one, many) {
  return `${n} de ${total} ${total === 1 ? one : many}`
}
