/**
 * Módulos pagos da escola (SPEC-022). A sessão traz `user.modules`, sempre
 * explícita; o backend é quem bloqueia (403 module_disabled). Aqui só se
 * decide o que esconder.
 */

export const Module = {
  engajamento: 'engajamento',
  familia: 'familia',
  vidaEscolar: 'vida_escolar',
  fluencia: 'fluencia',
}

/** Ordem e nomes mostrados à escola (MD-35). O Essencial não é módulo. */
export const MODULE_LABELS = [
  { id: Module.engajamento, label: 'Engajamento', detail: 'Materiais, quizzes e partidas ao vivo' },
  { id: Module.familia, label: 'Família', detail: 'Portal dos responsáveis' },
  { id: Module.vidaEscolar, label: 'Vida escolar', detail: 'Frequência e boletim' },
  { id: Module.fluencia, label: 'Fluência', detail: 'Fluência leitora' },
]

/** Texto do link direto para recurso fora do plano (MD-33): só some, sem venda. */
export const MODULE_DISABLED_MESSAGE = 'Este recurso não faz parte do plano da sua escola.'

/**
 * O módulo está ligado para a sessão? Sessão sem o campo (anterior à
 * SPEC-022, ou sem usuário) vale "todos": esconder sem o backend bloquear só
 * criaria tela faltando.
 */
export function hasModule(user, module) {
  const mods = user?.modules
  if (!Array.isArray(mods)) return true
  return mods.includes(module)
}

/** Itens de menu visíveis: item com `module` só aparece com o módulo ligado (MD-32). */
export function filterByModule(items, user) {
  return items.filter((item) => !item.module || hasModule(user, item.module))
}

/** Módulos ligados, na ordem de MODULE_LABELS, para a lista só de leitura (MD-35). */
export function enabledModuleLabels(user) {
  return MODULE_LABELS.filter((m) => hasModule(user, m.id))
}

/** Releitura de /me quando a aba volta depois de tanto tempo parada (MD-31). */
export const MODULES_STALE_MS = 5 * 60 * 1000

/** A releitura vale a pena? `last` é o instante da última leitura (ms). */
export function modulesStale(last, now = Date.now()) {
  return !last || now - last >= MODULES_STALE_MS
}

/**
 * Texto do jogador quando a escola da partida não tem o Engajamento (MD-33):
 * quem joga pode nem ser da escola, então não fala em "sua escola".
 */
export const LIVE_MODULE_DISABLED_MESSAGE = 'O quiz ao vivo não está disponível para esta escola.'

/** Mensagem de erro do quiz ao vivo para o jogador. */
export function livePlayErrorMessage(err) {
  if (err?.code === 'module_disabled') return LIVE_MODULE_DISABLED_MESSAGE
  return err?.userMessage || err?.message || 'Não foi possível entrar na partida.'
}
