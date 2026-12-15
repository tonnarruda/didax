// Plano de aula na tela (SPEC-005 FR-87, FR-89; SPEC-004 FR-74..FR-76): o
// rascunho editável, o que muda no PATCH, os erros do 422 e o rascunho guardado
// na aba para o 409 de versão não apagar o texto (BR-57).

/** Limites do backend (SPEC-004 domain/briefing.go). */
export const LIMITS = {
  title: 300,
  text: 20000,
  item: 2000,
  minutes: 1440,
  lessonsPerWeek: 40,
  lessonsPerUnit: 400,
  stages: 50,
  skills: 50,
  activities: 100,
  periods: 6,
  units: 20,
}

export const PERIOD_KINDS = [
  { id: 'BIMESTRE', label: 'Bimestres', unit: 'bimestre', count: 4 },
  { id: 'TRIMESTRE', label: 'Trimestres', unit: 'trimestre', count: 3 },
  { id: 'SEMESTRE', label: 'Semestres', unit: 'semestre', count: 2 },
]

const kindOf = (id) => PERIOD_KINDS.find((k) => k.id === id)

/** "1º bimestre", como o backend nomeia (DefaultPeriodName). */
export const periodName = (kind, n) => `${n}º ${kindOf(kind)?.unit ?? 'período'}`

/** Divisão do ano vazia: um período por bimestre/trimestre/semestre. */
export function emptyAnnual(kind = 'BIMESTRE', lessonsPerWeek = 0) {
  const count = kindOf(kind)?.count ?? 4
  return {
    periodKind: kind,
    periodNumber: 0,
    lessonsPerWeek,
    periods: Array.from({ length: count }, (_, i) => ({ name: periodName(kind, i + 1), units: [], assessment: [] })),
  }
}

export const emptyStage = () => ({ name: '', durationMinutes: 10, description: '', teacherScript: '', studentAction: '', skills: [] })
export const emptyActivity = () => ({ title: '', description: '', durationMinutes: 0 })
export const emptyUnit = () => ({ title: '', contents: [], skills: [], lessons: 0, methodology: '' })

const arr = (v) => (Array.isArray(v) ? v : [])
const str = (v) => (typeof v === 'string' ? v : '')
const int = (v) => (Number.isFinite(v) ? v : 0)

/** Conteúdo completo, com listas e textos sempre presentes. */
export function normalizeContent(c = {}) {
  c = c ?? {}
  return {
    summary: str(c.summary),
    objectives: arr(c.objectives).map(str),
    competencies: arr(c.competencies).map((r) => ({ code: str(r?.code), description: str(r?.description) })),
    skills: arr(c.skills).map((r) => ({ code: str(r?.code), description: str(r?.description) })),
    syllabus: str(c.syllabus),
    methodology: str(c.methodology),
    stages: arr(c.stages).map((s) => ({
      name: str(s?.name),
      durationMinutes: int(s?.durationMinutes),
      description: str(s?.description),
      teacherScript: str(s?.teacherScript),
      studentAction: str(s?.studentAction),
      skills: arr(s?.skills).map(str),
    })),
    resources: arr(c.resources).map(str),
    assessment: arr(c.assessment).map(str),
    activities: arr(c.activities).map((a) => ({ title: str(a?.title), description: str(a?.description), durationMinutes: int(a?.durationMinutes) })),
    homework: str(c.homework),
    notes: str(c.notes),
  }
}

export function normalizeAnnual(a) {
  if (!a) return null
  return {
    periodKind: str(a.periodKind) || 'BIMESTRE',
    periodNumber: int(a.periodNumber),
    lessonsPerWeek: int(a.lessonsPerWeek),
    periods: arr(a.periods).map((p) => ({
      name: str(p?.name),
      assessment: arr(p?.assessment).map(str),
      units: arr(p?.units).map((u) => ({
        title: str(u?.title),
        contents: arr(u?.contents).map(str),
        skills: arr(u?.skills).map((r) => ({ code: str(r?.code), description: str(r?.description) })),
        lessons: int(u?.lessons),
        methodology: str(u?.methodology),
      })),
    })),
  }
}

/** O que a tela edita: {title, durationMinutes, content, annual}. */
export function draftFrom(plan) {
  return {
    title: str(plan?.title),
    durationMinutes: int(plan?.durationMinutes),
    content: normalizeContent(plan?.content),
    annual: normalizeAnnual(plan?.annual),
  }
}

const blank = (s) => !String(s ?? '').trim()
const list = (items) => items.filter((s) => !blank(s))

/**
 * Tira o que está vazio antes de enviar: o backend recusa item de lista em
 * branco (SPEC-004 "blank"), e uma etapa ou atividade sem nada é só a linha
 * que a pessoa adicionou e não usou.
 */
export function cleanContent(c) {
  return {
    ...c,
    objectives: list(c.objectives),
    resources: list(c.resources),
    assessment: list(c.assessment),
    competencies: c.competencies.filter((r) => !blank(r.code) || !blank(r.description)),
    stages: c.stages.filter((s) => !(blank(s.name) && blank(s.description) && blank(s.teacherScript) && blank(s.studentAction))),
    activities: c.activities.filter((a) => !(blank(a.title) && blank(a.description))),
  }
}

export function cleanAnnual(a) {
  if (!a) return a
  return {
    ...a,
    periods: a.periods.map((p) => ({
      ...p,
      assessment: list(p.assessment),
      units: p.units.filter((u) => !(blank(u.title) && list(u.contents).length === 0)).map((u) => ({ ...u, contents: list(u.contents) })),
    })),
  }
}

const same = (a, b) => JSON.stringify(a) === JSON.stringify(b)

/** Há mudança em relação ao que veio do servidor? */
export const isDirty = (draft, base) => !same(draft, base)

/**
 * Corpo do PATCH: só os blocos que mudaram, com a versão em que a pessoa
 * começou a editar (SPEC-004 FR-76). null quando não há o que enviar.
 */
export function patchFor(draft, base, version) {
  const body = { expectedVersion: version }
  if (draft.title !== base.title) body.title = draft.title
  if (draft.durationMinutes !== base.durationMinutes) body.durationMinutes = Number(draft.durationMinutes) || 0
  if (!same(draft.content, base.content)) body.content = cleanContent(draft.content)
  if (!same(draft.annual, base.annual) && draft.annual) body.annual = cleanAnnual(draft.annual)
  return Object.keys(body).length > 1 ? body : null
}

/**
 * Erros do 422 por caminho ("content.stages[0].name" → texto). Os caminhos
 * vêm do corpo enviado, já sem as linhas vazias: por isso a tela limpa o
 * rascunho com o mesmo cleanContent antes de mostrar. Habilidade fora da série
 * chega como "bnccSkills.EF06MA01" e vira {skills: {codigo: texto}}.
 */
export function planErrors(details, reasonText) {
  const fields = {}
  const skills = {}
  for (const d of details ?? []) {
    if (!d?.field) continue
    const text = reasonText(d.reason)
    if (d.field.startsWith('bnccSkills.')) skills[d.field.slice('bnccSkills.'.length)] = text
    else if (!fields[d.field]) fields[d.field] = text
  }
  return { fields, skills }
}

/** Primeira mensagem cujo caminho começa com prefix (o bloco inteiro de uma etapa, por exemplo). */
export function errorUnder(fields, prefix) {
  for (const [k, v] of Object.entries(fields ?? {})) {
    if (k === prefix || k.startsWith(prefix + '.') || k.startsWith(prefix + '[')) return v
  }
  return undefined
}

const SECTION_NAMES = {
  title: 'título',
  durationMinutes: 'duração',
  summary: 'resumo',
  objectives: 'objetivos',
  competencies: 'competências',
  skills: 'habilidades BNCC',
  syllabus: 'conteúdo',
  methodology: 'metodologia',
  stages: 'etapas',
  resources: 'recursos',
  assessment: 'avaliação',
  activities: 'atividades',
  homework: 'tarefa de casa',
  notes: 'observações',
  annual: 'divisão do ano',
}

/**
 * Junta o meu rascunho com a versão que outra aba salvou (409 de versão), por
 * seção: o que eu não mexi fica com a versão nova; o que eu mexi fica com o
 * meu. both: seções que as duas mexeram (fica o meu; a tela avisa).
 * Sem mine0 (a versão em que comecei) não dá para saber o que mexi: fica tudo meu.
 */
export function rebase(mine, mine0, theirs) {
  if (!mine0) return { draft: mine, both: [] }
  const both = []
  const pick = (key, a, a0, b) => {
    if (same(a, a0)) return b
    if (!same(b, a0) && !same(a, b)) both.push(SECTION_NAMES[key] ?? key)
    return a
  }
  // Na ordem da tela, para o aviso listar as seções como a pessoa as vê.
  const title = pick('title', mine.title, mine0.title, theirs.title)
  const durationMinutes = pick('durationMinutes', mine.durationMinutes, mine0.durationMinutes, theirs.durationMinutes)
  const content = {}
  for (const k of Object.keys(mine.content)) content[k] = pick(k, mine.content[k], mine0.content[k], theirs.content[k])
  const annual = pick('annual', mine.annual, mine0.annual, theirs.annual)
  return { draft: { title, durationMinutes, content, annual }, both }
}

// --- abas do plano de aula (como na main) ---------------------------------------------------

/** Abas do plano de aula, na ordem da main. */
export const LESSON_TABS = [
  { id: 'visao', label: 'Visão geral' },
  { id: 'roteiro', label: 'Roteiro da aula' },
  { id: 'avaliacao', label: 'Avaliação' },
  { id: 'recursos', label: 'Recursos' },
]

const FIELD_TAB = {
  summary: 'visao',
  objectives: 'visao',
  skills: 'visao',
  competencies: 'visao',
  syllabus: 'visao',
  methodology: 'visao',
  stages: 'roteiro',
  activities: 'roteiro',
  homework: 'roteiro',
  assessment: 'avaliacao',
  resources: 'recursos',
  notes: 'recursos',
}

/** Aba de um campo do 422 ("content.stages[0].name" → roteiro); título e duração ficam fora das abas. */
export function tabOfField(path) {
  if (path === 'durationMinutes') return 'roteiro'
  if (path.startsWith('bnccSkills.')) return 'visao'
  const m = /^content\.([a-zA-Z]+)/.exec(path)
  return m ? (FIELD_TAB[m[1]] ?? null) : null
}

/** Abas que têm erro, na ordem das abas. */
export function tabsWithErrors(fields, skills) {
  const set = new Set([...Object.keys(fields ?? {}), ...Object.keys(skills ?? {}).map((c) => `bnccSkills.${c}`)].map(tabOfField).filter(Boolean))
  return LESSON_TABS.filter((t) => set.has(t.id)).map((t) => t.id)
}

// --- rascunho na aba (BR-57) ------------------------------------------------------------------

const draftKey = (id) => `didax.plan-draft.${id}`

/**
 * Guarda o rascunho não salvo na aba (sessionStorage: some quando a aba
 * fecha e não passa para outra aba). version e base são a versão e o plano em
 * que a pessoa começou a editar (base serve para o rebase depois de um 409).
 */
export function saveDraft(storage, id, version, draft, base) {
  try {
    storage?.setItem(draftKey(id), JSON.stringify({ version, draft, base, savedAt: Date.now() }))
  } catch {
    // Cota cheia ou armazenamento bloqueado: o texto continua na tela.
  }
}

export function loadDraft(storage, id) {
  try {
    const raw = storage?.getItem(draftKey(id))
    if (!raw) return null
    const v = JSON.parse(raw)
    if (!v || typeof v.version !== 'number' || !v.draft) return null
    const norm = (d) => (d ? { ...d, content: normalizeContent(d.content), annual: normalizeAnnual(d.annual) } : null)
    return { version: v.version, draft: norm(v.draft), base: norm(v.base) }
  } catch {
    return null
  }
}

export function clearDraft(storage, id) {
  try {
    storage?.removeItem(draftKey(id))
  } catch {
    // nada a fazer
  }
}

/** Texto do rascunho para copiar (o "copia para a área de transferência" da BR-57). */
export function draftText(draft) {
  const c = draft.content
  const lines = [draft.title]
  const section = (name, body) => {
    if (Array.isArray(body) ? body.length : !blank(body)) lines.push('', name, ...(Array.isArray(body) ? body.map((b) => `- ${b}`) : [body]))
  }
  section('Resumo', c.summary)
  section('Objetivos', list(c.objectives))
  section(
    'Habilidades BNCC',
    c.skills.map((s) => s.code),
  )
  section('Conteúdo', c.syllabus)
  section('Metodologia', c.methodology)
  for (const s of c.stages)
    section(`Etapa: ${s.name} (${s.durationMinutes} min)`, [s.description, s.teacherScript, s.studentAction].filter((t) => !blank(t)).join('\n'))
  section('Recursos', list(c.resources))
  section('Avaliação', list(c.assessment))
  for (const a of c.activities) section(`Atividade: ${a.title}`, a.description)
  section('Tarefa de casa', c.homework)
  section('Observações', c.notes)
  for (const p of draft.annual?.periods ?? []) {
    section(
      p.name,
      p.units.map((u) => `${u.title} (${u.lessons} aulas)`),
    )
  }
  return lines.join('\n')
}

// --- lista ------------------------------------------------------------------------------------

/** Turmas por id e disciplinas por id, para a lista mostrar nomes (a API devolve só ids). */
export function directory(groups) {
  const byGroup = new Map()
  const bySubject = new Map()
  for (const g of groups ?? []) {
    byGroup.set(g.id, g)
    for (const s of g.subjects ?? []) if (!bySubject.has(s.subjectId)) bySubject.set(s.subjectId, s.name)
  }
  return { group: (id) => byGroup.get(id), subjectName: (id) => bySubject.get(id) }
}

/** Disciplinas para o filtro: as da turma escolhida, ou de todas, sem repetir, por nome. */
export function subjectOptions(groups, groupId) {
  const src = groupId ? (groups ?? []).filter((g) => g.id === groupId) : (groups ?? [])
  const seen = new Map()
  for (const g of src) for (const s of g.subjects ?? []) if (!seen.has(s.subjectId)) seen.set(s.subjectId, s.name)
  return [...seen].map(([id, name]) => ({ id, name })).sort((a, b) => a.name.localeCompare(b.name, 'pt-BR'))
}

/** Quem pode o quê no plano (SPEC-004 FR-76): só o autor edita; apagar é do autor ou da direção. */
export function planRights(plan, user) {
  const author = Boolean(plan && user?.id && plan.authorUserId === user.id)
  return { edit: author, remove: author || user?.role === 'SCHOOL_ADMIN' }
}
