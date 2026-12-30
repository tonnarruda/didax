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
  atencao: 'Muitos alunos abaixo da média mínima',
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

const LEVEL_RANK = { alto: 0, moderado: 1 }

/**
 * Turmas com alerta ou dificuldade (Gestão): uma entrada por turma, juntando o que a API
 * manda espalhado em três listas (alertas da turma, habilidades críticas e
 * hipóteses, cada habilidade com as turmas dela). Ordem: risco alto, risco
 * moderado, só habilidades; no empate, mais habilidades em dificuldade
 * primeiro e depois o nome.
 */
export function attentionByClass(data) {
  const by = new Map()
  const entry = (id, name) => {
    if (!by.has(id)) by.set(id, { classId: id, className: name, level: null, signals: [], critical: [], hypothesis: [] })
    return by.get(id)
  }
  for (const r of data?.risks ?? []) {
    const e = entry(r.class_id, r.class_name)
    e.level = r.level
    e.signals = r.signals ?? []
  }
  for (const [list, key] of [[data?.critical_skills, 'critical'], [data?.hypothesis_skills, 'hypothesis']]) {
    for (const s of list ?? []) {
      for (const c of s.classes ?? []) {
        if (!c.class_id) continue
        entry(c.class_id, c.class_name)[key].push({ skill_code: s.skill_code, description: s.description, percent: c.percent, link: s.link })
      }
    }
  }
  const rank = (e) => (e.level in LEVEL_RANK ? LEVEL_RANK[e.level] : e.level ? 1 : 2)
  return [...by.values()].sort((a, b) =>
    rank(a) - rank(b) || b.critical.length - a.critical.length || a.className.localeCompare(b.className, 'pt-BR'))
}

/** Pouca avaliação no período: zero alerta não quer dizer turma bem. */
export function lowEvidence(data) {
  const min = data?.criteria?.min_assessments ?? 2
  return (data?.summary?.assessments ?? 0) < min
}
