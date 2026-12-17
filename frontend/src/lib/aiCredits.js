/**
 * Créditos de IA na tela da escola (SPEC-018 CR-12). Regras puras, sem DOM.
 * A escola vê créditos, nunca dinheiro.
 */

export const AI_FEATURE_NAME = {
  plano_gerar: 'Planos de aula',
  plano_perguntas: 'Perguntas antes do plano',
  plano_revisar: 'Revisões e adaptações',
  plano_anual: 'Planos anuais',
  plano_sequencia: 'Aulas da unidade',
  prova: 'Avaliações',
  questoes: 'Banco de questões',
  material: 'Materiais e slides',
  recuperacao: 'Recuperação pelo diagnóstico',
  correcao_scan: 'Correção por foto',
  correcao_aberta: 'Correção de discursivas',
  correcao_aberta_lote: 'Correção de discursivas por questão',
  correcao_transcricao: 'Leitura das discursivas no papel',
  feedback: 'Feedback de correção',
  chat: 'Conversas com o Tuco',
  quiz: 'Quiz',
  quiz_editar: 'Mudanças em quiz pela IA',
  letramento_proposta: 'Propostas de produção textual',
  letramento_transcricao: 'Transcrição de redações manuscritas',
  letramento_correcao: 'Correção de produções textuais',
  letramento_enem: 'Correção de redações ENEM',
}

export const featureName = (key) => AI_FEATURE_NAME[key] ?? key

/** Uso da franquia em % (0–100) para a barra; null sem franquia. */
export function usagePercent(used, allowance) {
  if (!allowance || allowance <= 0) return null
  return Math.max(0, Math.min(100, Math.round((Number(used ?? 0) * 100) / allowance)))
}

/** Faixa da barra: ok (<80), warn (80–99), out (100). */
export function usageTone(percent) {
  if (percent === null || percent === undefined) return 'ok'
  if (percent >= 100) return 'out'
  if (percent >= 80) return 'warn'
  return 'ok'
}

export function formatCredits(n) {
  return Number(n ?? 0).toLocaleString('pt-BR')
}

/** "2026-11" → "novembro de 2026". */
export function monthName(period = '') {
  const [y, m] = period.split('-').map(Number)
  if (!y || !m) return period
  const names = ['janeiro', 'fevereiro', 'março', 'abril', 'maio', 'junho', 'julho', 'agosto', 'setembro', 'outubro', 'novembro', 'dezembro']
  return `${names[m - 1]} de ${y}`
}

/**
 * Frase de situação do saldo para a coordenação. Sombra não bloqueia: o texto
 * não pode dizer que a IA vai parar.
 */
export function creditsStatus(data) {
  if (!data) return ''
  const extra = (data.grants ?? []).reduce((sum, g) => sum + (g.remaining ?? 0), 0)
  if (data.blocked) return 'A IA está bloqueada: a franquia do mês e os créditos extras acabaram. Fale com o Didax para liberar mais créditos.'
  if (data.allowance > 0 && data.used >= data.allowance) {
    if (extra > 0) return `A franquia do mês acabou. A escola está usando os créditos extras (${formatCredits(extra)} restantes).`
    if (data.mode !== 'ativo') return 'A franquia do mês acabou. Por enquanto a IA continua liberada.'
  }
  const p = usagePercent(data.used, data.allowance)
  if (p !== null && p >= 80) return `A escola já usou ${p}% da franquia deste mês.`
  return 'A franquia renova no dia 1 de cada mês. O que sobra não passa para o mês seguinte.'
}

/** Papel de quem não é professor, na lista da coordenação. */
export function staffRole(role) {
  if (role === 'coordenador') return 'Coordenação'
  if (role === 'administrador') return 'Administração'
  if (role === 'diretor') return 'Direção'
  return 'Usuário removido'
}

/**
 * Professores para a tabela da coordenação (CR-11, CR-18). filter: 'todos',
 * 'aguardando' (sem liberação), 'no-limite' (usou tudo o que tem no mês) ou
 * 'sem-uso' (não usou a IA no mês). Devolve as linhas e as contagens para os
 * botões do filtro; desativado só aparece em 'todos'.
 */
export function teacherRows(data, filter = 'todos', query = '') {
  const all = data?.by_teacher ?? []
  const active = all.filter((t) => t.active !== false)
  const groups = {
    todos: all,
    aguardando: active.filter(isPending),
    // Aguardando tem 0 de 0: "usou tudo" é só de quem tinha crédito.
    'no-limite': active.filter((t) => t.cap_reached && !isPending(t) && teacherUsage(t).total > 0),
    'sem-uso': active.filter((t) => !t.credits),
  }
  const q = fold(query)
  const byFilter = groups[filter] ?? all
  return {
    rows: q ? byFilter.filter((t) => fold(t.name).includes(q)) : byFilter,
    total: all.length,
    pending: groups.aguardando.length,
    atLimit: groups['no-limite'].length,
    unused: groups['sem-uso'].length,
  }
}

/** Professor ativo que ainda não recebeu liberação (CR-18). */
export function isPending(t) {
  return t?.active !== false && t?.cap_source === 'aguardando'
}

/** Texto sem acento e em minúsculas, para a busca por nome. */
function fold(text = '') {
  return String(text ?? '')
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .trim()
}

/**
 * Saldo a liberar da escola (CR-18): pool = franquia + pacotes válidos,
 * allocated = soma liberada aos ativos, free = o que ainda dá para liberar e
 * over = quanto a soma passa do saldo (a franquia caiu ou um pacote venceu).
 * inactiveSpent é o que professores já desativados gastaram no mês: a
 * liberação deles voltou, mas esse gasto já saiu da franquia e só volta no
 * mês seguinte.
 */
export function allocationSummary(data) {
  const pool = Number(data?.pool ?? 0)
  const allocated = Number(data?.allocated ?? 0)
  const inactiveSpent = Number(data?.inactive_spent ?? 0)
  const room = pool - inactiveSpent
  return {
    pool,
    allocated,
    inactiveSpent,
    free: Math.max(room - allocated, 0),
    over: Math.max(allocated - room, 0),
    packages: Number(data?.packages_available ?? 0),
    percent: usagePercent(allocated, pool),
  }
}

/**
 * Liberação em lote: 'cada' dá amount a cada professor; 'dividir' reparte
 * amount igualmente, para baixo (o resto fica livre). Devolve os itens para a
 * API, quanto cada um recebe, o liberado depois e quanto passa do saldo.
 */
export function batchPlan(data, teachers, mode, amount) {
  const n = teachers.length
  const value = Number(amount) || 0
  const each = mode === 'dividir' ? (n ? Math.floor(value / n) : 0) : value
  const { pool, allocated, inactiveSpent } = allocationSummary(data)
  const room = pool - inactiveSpent
  const before = teachers.reduce((sum, t) => sum + Number(t.cap ?? 0), 0)
  const after = allocated - before + each * n
  return {
    items: teachers.map((t) => ({ user_id: t.user_id, credits: each })),
    each,
    after,
    leftover: mode === 'dividir' && n ? value - each * n : 0,
    // Reduzir é sempre aceito; só recusa subir acima do saldo (como o servidor).
    excess: after > room && after > allocated ? after - room : 0,
  }
}

/**
 * Quanto dá para liberar a estes professores sem passar do saldo: o livre
 * mais o que eles já têm (a liberação nova substitui a atual).
 */
export function freeFor(data, teachers) {
  const { free } = allocationSummary(data)
  return free + teachers.reduce((sum, t) => sum + Number(t.cap ?? 0), 0)
}

/** Percentual com uma casa, em pt-BR: 3 de 83 → "3,6%". */
export function percentLabel(used = 0, total = 0) {
  if (!total) return ''
  return `${(Math.round((used / total) * 1000) / 10).toLocaleString('pt-BR')}%`
}

/**
 * Comparação com o mês anterior: "+5", "−3", "igual", "novo" (não usou no mês
 * anterior) ou vazio quando nenhum dos dois meses teve uso.
 */
export function usageDelta(current = 0, previous = 0) {
  if (!current && !previous) return { label: '', tone: 'none' }
  if (!previous) return { label: 'novo', tone: 'up' }
  const d = current - previous
  if (d === 0) return { label: 'igual', tone: 'same' }
  return d > 0 ? { label: `+${formatCredits(d)}`, tone: 'up' } : { label: `−${formatCredits(-d)}`, tone: 'down' }
}

/**
 * Uso do professor no mês contra o que ele tem, para uma célula só: "33 de
 * 100", a barra e os ajustes do mês ("+ 20 recebidos", "− 20 transferidos",
 * "+ 10 extra"). moved é o saldo das transferências do mês (CR-19). Sem
 * crédito nenhum no mês, noQuota é true e não há barra.
 */
export function teacherUsage(t) {
  const used = Number(t?.credits ?? 0)
  const base = Number(t?.cap ?? 0)
  const moved = Number(t?.moved ?? 0)
  const extra = Number(t?.extra ?? 0)
  const total = Math.max(base + moved, 0) + extra
  const notes = []
  if (moved > 0) notes.push(`+ ${formatCredits(moved)} recebidos`)
  if (moved < 0) notes.push(`− ${formatCredits(-moved)} transferidos`)
  if (extra > 0) notes.push(`+ ${formatCredits(extra)} extra`)
  const percent = total > 0 ? Math.min(100, Math.round((used / total) * 100)) : null
  return {
    used,
    total,
    remaining: Math.max(total - used, 0),
    percent,
    tone: percent === null ? 'ok' : usageTone(percent),
    notes,
    noQuota: total === 0,
  }
}

/**
 * Quanto o professor ainda pode transferir no mês: o liberado mais as
 * transferências, menos o que gastou. O extra antigo não se transfere.
 */
export function transferable(t) {
  const franchise = Math.max(Number(t?.cap ?? 0) + Number(t?.moved ?? 0), 0)
  return Math.max(franchise - Number(t?.credits ?? 0), 0)
}

/**
 * Exemplos de custo para o rodapé, a partir da tabela do servidor (não do
 * texto fixo): "gerar um plano de aula usa 8, uma avaliação 3, uma mensagem
 * ao Tuco 5". Vazio se o servidor não mandar os custos.
 */
export function costExamples(costs) {
  if (!costs) return ''
  const examples = [
    ['plano_gerar', 'gerar um plano de aula usa'],
    ['prova', 'uma avaliação'],
    ['chat', 'uma mensagem ao Tuco'],
  ]
    .filter(([f]) => Number.isFinite(costs[f]))
    .map(([f, label]) => `${label} ${formatCredits(costs[f])}`)
  return examples.join(', ')
}

/** Texto digitado → créditos inteiros de 0 a 100.000, ou { error }. */
export function parseCap(text = '') {
  const t = String(text).trim().replace(/\./g, '')
  if (!/^\d+$/.test(t)) return { error: 'Informe um número inteiro de créditos.' }
  const n = Number(t)
  if (n > 100000) return { error: 'O valor vai até 100.000 créditos.' }
  return { value: n }
}

/**
 * Ações de IA na língua do professor, na ordem em que aparecem no app. A
 * quantidade de créditos vem do servidor (credits_per_action). noun: ação
 * cobrada por quantidade (questões por lote, correções por bloco); o tamanho
 * do lote ou do bloco também vem do servidor (credits_per_units).
 */
export const AI_ACTIONS = [
  { feature: 'plano_perguntas', label: 'Perguntas do Tuco antes do plano' },
  { feature: 'plano_gerar', label: 'Gerar um plano de aula' },
  { feature: 'plano_revisar', label: 'Revisar ou adaptar um plano' },
  { feature: 'plano_sequencia', label: 'Gerar as aulas de uma unidade' },
  { feature: 'plano_anual', label: 'Gerar um plano anual' },
  { feature: 'prova', label: 'Gerar uma avaliação', noun: 'questões' },
  { feature: 'questoes', label: 'Gerar questões para o banco', noun: 'questões' },
  { feature: 'material', label: 'Gerar um material ou slides' },
  { feature: 'recuperacao', label: 'Gerar recuperação pelo diagnóstico', noun: 'questões' },
  // Desde a v9 (calibração de dez/2026), por folha e por entrega, sem bloco.
  { feature: 'correcao_scan', label: 'Corrigir prova por foto', noun: 'folhas', unit: 'por folha' },
  { feature: 'correcao_aberta', label: 'Corrigir discursivas pelo gabarito', noun: 'entregas', unit: 'por entrega' },
  // Correção por questão para a turma (P3): por bloco de 10 respostas novas;
  // resposta repetida, em branco ou já corrigida na escola não conta.
  { feature: 'correcao_aberta_lote', label: 'Corrigir uma discursiva para a turma', noun: 'respostas novas' },
  // Leitura da letra do aluno na página de respostas discursivas do caderno.
  // Por bloco de 10 páginas do professor no mês (credits_per_units).
  { feature: 'correcao_transcricao', label: 'Ler as discursivas das provas impressas', noun: 'páginas', block: true },
  { feature: 'feedback', label: 'Sugerir devolutiva de correção' },
  { feature: 'chat', label: 'Mensagem ao Tuco' },
  { feature: 'quiz', label: 'Gerar um quiz' },
  { feature: 'quiz_editar', label: 'Pedir uma mudança no quiz à IA' },
  { feature: 'letramento_proposta', label: 'Gerar uma proposta de produção textual' },
  { feature: 'letramento_transcricao', label: 'Transcrever uma redação manuscrita', noun: 'redações' },
  { feature: 'letramento_correcao', label: 'Corrigir uma produção textual', noun: 'produções' },
  { feature: 'letramento_enem', label: 'Corrigir uma redação ENEM', noun: 'redações' },
]

const actionOf = (feature) => AI_ACTIONS.find((a) => a.feature === feature)

/** "1 crédito", "8 créditos", "4 créditos a cada 10 questões". */
export function costLabel(n, per = 0, noun = '') {
  const v = Number(n ?? 0)
  const base = `${formatCredits(v)} ${v === 1 ? 'crédito' : 'créditos'}`
  return per > 1 && noun ? `${base} a cada ${per} ${noun}` : base
}

/** Custo de uma ação pela tabela do servidor: o rótulo com a regra de quantidade. */
export function actionCostLabel(feature, costs, perUnits) {
  const n = costs?.[feature]
  if (!Number.isFinite(n)) return ''
  const per = perUnits?.[feature]
  const unit = actionOf(feature)?.unit
  if (!(per > 1) && unit) return `${costLabel(n)} ${unit}`
  return costLabel(n, per, actionOf(feature)?.noun)
}

/**
 * Créditos de uma geração de quantity questões: o peso vale por lote de N
 * (credits_per_units). "8 créditos (20 questões)". Sem quantidade, o rótulo
 * da regra.
 */
export function quantityCostLabel(feature, quantity, costs, perUnits) {
  const n = costs?.[feature]
  const per = perUnits?.[feature]
  const q = Number(quantity)
  if (!Number.isFinite(n)) return ''
  // Cobrança por unidade (folha, entrega): o total da quantidade.
  if (!(per > 1) && actionOf(feature)?.unit && q > 0) return `${costLabel(n * q)} (${q} ${actionOf(feature).noun})`
  if (!(per > 1) || !(q > 0) || actionOf(feature)?.block) return actionCostLabel(feature, costs, perUnits)
  return `${costLabel(n * Math.ceil(q / per))} (${q} ${actionOf(feature)?.noun ?? ''})`.replace(' )', ')')
}

/**
 * Custo total de um fluxo cobrado em duas etapas (ex.: perguntas do Tuco agora,
 * geração do plano depois), para o professor saber o preço inteiro antes de
 * começar. now 0 (a primeira etapa não vai cobrar de novo) soma só a seguinte.
 * Sem nenhum valor válido, ''.
 */
export function flowCostLabel(now, next) {
  const parts = [now, next].filter((n) => Number.isFinite(n))
  if (parts.length === 0) return ''
  return costLabel(parts.reduce((a, b) => a + b, 0))
}

/**
 * Falta de crédito para um fluxo inteiro, antes da primeira cobrança: o
 * assistente do plano cobra as perguntas e depois o plano, e o servidor vê cada
 * cobrança sozinha. Sem a checagem, 1 crédito paga as perguntas e o plano bate
 * no limite. Devolve a mensagem, ou '' quando cabe, no modo sombra (não
 * bloqueia) ou sem saldo conhecido (o servidor decide).
 */
export function creditShortfall(data, cost) {
  if (!data || data.mode !== 'ativo' || !Number.isFinite(cost) || cost <= 0) return ''
  const left = Number.isFinite(data.my_remaining) ? data.my_remaining : data.available
  if (!Number.isFinite(left) || left >= cost) return ''
  const have = left === 1 ? '1 crédito disponível' : `${formatCredits(Math.max(left, 0))} créditos disponíveis`
  return `Esta ação custa ${costLabel(cost)} e você tem ${have}. Fale com a coordenação.`
}

/**
 * Custo total das etapas que uma ação vai cobrar, pela tabela do servidor.
 * steps: [{ feature, units = 1 }]; units é a quantidade (questões, folhas).
 * Questões são cobradas por lote (perUnits). Correção por bloco pode não
 * cobrar nada (bloco já aberto no mês): aí é NaN e o servidor decide. NaN
 * também se faltar o preço de alguma etapa (não se bloqueia por suposição).
 */
export function flowCost(costs, steps = [], perUnits = {}) {
  if (!costs) return NaN
  return steps.reduce((sum, { feature, units = 1 }) => {
    if (!Number.isFinite(costs[feature]) || actionOf(feature)?.block) return NaN
    const per = perUnits?.[feature]
    return sum + costs[feature] * (per > 1 ? Math.ceil(Math.max(units, 1) / per) : units)
  }, 0)
}

/** Lista de custos para mostrar ao professor; ignora ação sem preço no servidor. */
export function actionCosts(costs, perUnits = {}) {
  if (!costs) return []
  return AI_ACTIONS.filter((a) => Number.isFinite(costs[a.feature])).map((a) => ({ ...a, credits: costs[a.feature], costText: actionCostLabel(a.feature, costs, perUnits) }))
}

/**
 * Saldo do professor no mês: total (liberado + transferências + extra), usado,
 * restante e % usado; null se a resposta não é a do professor.
 */
export function teacherBalance(data) {
  if (!data || data.my_base === undefined) return null
  const total = Math.max(Number(data.my_base ?? 0) + Number(data.my_moved ?? 0), 0) + Number(data.my_extra ?? 0)
  const used = Number(data.my_used ?? 0)
  const remaining = Number(data.my_remaining ?? Math.max(total - used, 0))
  return { total, used, remaining, percent: usagePercent(used, total), base: data.my_base, moved: data.my_moved ?? 0, extra: data.my_extra ?? 0, source: data.my_source }
}

/**
 * Professor ativo, já liberado, com menos que a liberação padrão do contrato
 * (SPEC-024 CP-05: entrou no meio do mês sem sobra, ou a coordenação baixou).
 * defaultCap 0 = escola sem padrão: nunca marca.
 */
export function belowDefault(t, defaultCap = 0) {
  return defaultCap > 0 && t?.active !== false && !isPending(t) && Number(t?.cap ?? 0) < defaultCap
}
