// Textos e regras da tela de folhas com QR (SPEC-021). Fica fora dos
// componentes para ser testado sem DOM.

export const statusLabel = {
  queued: 'Na fila',
  processing: 'Lendo',
  needs_review: 'Em revisão',
  committed: 'Nota lançada',
  duplicate: 'Repetida',
  failed: 'Não lida',
  discarded: 'Descartada',
}

export const statusTone = {
  queued: 'neutral',
  processing: 'neutral',
  needs_review: 'warning',
  committed: 'success',
  duplicate: 'neutral',
  failed: 'danger',
  discarded: 'neutral',
}

const reasons = {
  invalid_qr: 'QR Code não encontrado ou não reconhecido. Fotografe a folha inteira, com o QR visível; folha impressa antes de a prova mudar também cai aqui.',
  wrong_assessment: 'Esta folha é de outra avaliação.',
  student_removed: 'O aluno da folha não está mais na turma ou não recebe esta avaliação.',
  no_markers: 'Não achei os 4 quadrados pretos dos cantos. Fotografe a folha inteira, sem cortar os cantos.',
  layout_changed: 'A prova mudou depois da impressão. Baixe e imprima as folhas de novo.',
  old_sheet_version: 'Folha de um modelo antigo, que não é mais lido. Baixe e imprima as folhas de novo.',
  unsupported_image: 'Arquivo não suportado.',
  pdf_page_without_image: 'Página do PDF sem imagem: envie o PDF do scanner ou fotos.',
  blurry: 'Foto tremida: confira a leitura antes de lançar.',
  ai_budget: 'A IA da escola atingiu o limite do mês: digite as respostas discursivas.',
  pending_items: 'Há questões com leitura duvidosa ou nota do professor em branco para você decidir.',
  commit_blocked: 'A nota não pôde ser lançada.',
  already_graded: 'Esta página já foi lançada, ou a correção do aluno já está concluída: não foi lançada de novo.',
  processing_error: 'Falha ao ler a página. Tente reprocessar.',
  illegible: 'Há resposta escrita difícil de ler: confira com a foto e digite o que o aluno escreveu.',
}

// Motivos em que o detalhe do servidor só repete o texto acima.
const selfExplained = new Set(['pdf_page_without_image'])

/** Motivo da página em português, com o detalhe do servidor quando acrescenta algo. */
export function reasonText(page) {
  const base = reasons[page.reason] ?? ''
  const msg = (page.message ?? '').trim()
  if (!msg || selfExplained.has(page.reason)) return base
  if (!base) return msg
  return `${base} (${msg})`
}

export const stateLabel = {
  recognized: 'Lida',
  blank: 'Em branco',
  multiple: 'Mais de uma marcada',
  ambiguous: 'Duvidosa',
  unreadable: 'Ilegível',
  over_max: 'Acima da nota máxima',
}

/** Estado da linha de nota do professor (Área do professor, folha v3). */
export const gradeStateLabel = {
  recognized: 'Lida',
  blank: 'Nota em branco: não vira zero',
  multiple: 'Duas notas pintadas',
  ambiguous: 'Marca duvidosa',
  unreadable: 'Ilegível',
  over_max: 'Nota pintada acima da máxima',
}

/** Nota em português: 3 → "3", 3.5 → "3,5". */
export function pointsLabel(points) {
  if (points == null) return '—'
  return String(Math.round(points * 10) / 10).replace('.', ',')
}

/** Notas possíveis na revisão da linha: de 0 à máxima, de meio em meio ponto. */
export function gradeOptions(max) {
  const out = []
  for (let v = 0; v <= max + 1e-9; v += 0.5) out.push(Math.round(v * 10) / 10)
  return out
}

/** Rótulo da alternativa: A, B, C… ou V/F. */
export function optionLabel(type, index) {
  if (index == null) return 'Em branco'
  if (type === 'true_false') return index === 0 ? 'V' : 'F'
  return String.fromCharCode(65 + index)
}

/** A lista ainda muda sozinha (página na fila ou sendo lida)? */
export function isWorking(batch) {
  const c = batch?.counts ?? {}
  return (c.queued ?? 0) + (c.processing ?? 0) > 0
}

/** Resumo do lote numa linha. */
export function batchSummary(batch) {
  const c = batch?.counts ?? {}
  const parts = []
  if (c.committed) parts.push(`${c.committed} ${c.committed === 1 ? 'nota lançada' : 'notas lançadas'}`)
  if (c.needs_review) parts.push(`${c.needs_review} para revisar`)
  if (c.failed) parts.push(`${c.failed} não ${c.failed === 1 ? 'lida' : 'lidas'}`)
  if (c.duplicate) parts.push(`${c.duplicate} ${c.duplicate === 1 ? 'repetida' : 'repetidas'}`)
  const waiting = (c.queued ?? 0) + (c.processing ?? 0)
  if (waiting) parts.push(`${waiting} na fila`)
  return parts.join(' · ') || 'Nenhuma página'
}

/** Ordem da revisão: pendentes primeiro, depois na ordem da prova. */
export function reviewOrder(answers) {
  // Na prova embaralhada a ordem é a da folha do aluno (number), a mesma da foto.
  const pos = (a) => (Number.isInteger(a.number) && a.number > 0 ? a.number : a.item_index + 1)
  return [...(answers ?? [])].sort((a, b) => (a.resolved === b.resolved ? pos(a) - pos(b) : a.resolved ? 1 : -1))
}

export const ACCEPT = 'image/jpeg,image/png,application/pdf,.jpg,.jpeg,.png,.pdf'

/**
 * Número da questão na revisão de uma página lida: o que o aluno viu na folha
 * (`number`, prova embaralhada) e, quando difere, o número na avaliação. A
 * foto ao lado mostra o número do aluno; sem isso o professor conferia a
 * linha errada.
 */
export function sheetQuestionLabel(answer) {
  const original = Number(answer?.item_index) + 1
  const shown = Number.isInteger(answer?.number) && answer.number > 0 ? answer.number : original
  return shown === original ? `Questão ${shown}` : `Questão ${shown} (nº ${original} na avaliação)`
}
