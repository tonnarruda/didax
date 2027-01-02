/**
 * Inteligência de gestão (F4-05). A API manda os números e a evidência já
 * calculados; aqui ficam só rótulos e agrupamentos da tela.
 */

export function levelInfo(level) {
  return level === 'alto' ? { label: 'Risco alto', tone: 'bad' } : { label: 'Risco moderado', tone: 'warn' }
}

/** Número pt-BR com uma casa ("5,4"); "—" sem valor. */
export function score(v) {
  if (v === null || v === undefined) return '—'
  return (Math.round(v * 10) / 10).toFixed(1).replace('.', ',')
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
    rank(a) - rank(b) || b.critical.length - a.critical.length || a.className.localeCompare(b.className, 'pt-BR', { numeric: true }))
}

/**
 * As linhas do painel: cada turma com um motivo só, o mais grave, já com o
 * número que o sustenta. Turma sem alerta mas com aluno esperando intervenção
 * também entra. `note` junta o que muda a leitura.
 */
export function classRows(data, pending = []) {
  const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`
  const waiting = new Map((pending ?? []).map((c) => [c.class_id, c]))
  const rows = attentionByClass(data).map((e) => {
    const n = waiting.get(e.classId)?.students ?? 0
    waiting.delete(e.classId)
    const reason = e.signals[0]?.text
      ?? (e.critical.length > 0 ? `${plural(e.critical.length, 'habilidade', 'habilidades')} em dificuldade.`
        : `${plural(e.hypothesis.length, 'habilidade', 'habilidades')} em hipótese: pode ser dificuldade, falta confirmar.`)
    const more = e.signals.length - 1
    const note = [
      n > 0 ? `${plural(n, 'aluno', 'alunos')} sem intervenção` : '',
      more > 0 ? `mais ${plural(more, 'alerta', 'alertas')}` : '',
      e.signals[0]?.caveat ? 'amostra pequena' : '',
    ].filter(Boolean).join(' · ')
    return { classId: e.classId, className: e.className, level: e.level, reason, note }
  })
  const extra = [...waiting.values()].map((c) => ({
    classId: c.class_id, className: c.class_name, level: null, reason: `${plural(c.students, 'aluno', 'alunos')} com dificuldade sem intervenção.`, note: '',
  }))
  return [...rows, ...extra]
}

/** Pouca avaliação no período: zero alerta não quer dizer turma bem. */
export function lowEvidence(data) {
  const min = data?.criteria?.min_assessments ?? 2
  return (data?.summary?.assessments ?? 0) < min
}
