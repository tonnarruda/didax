/** Regras da lista e da partida do quiz ao vivo. */

export function quizReady(item) {
  const questions = item?.questions ?? []
  if (questions.length === 0) return false
  return questions.every((question) => (question.prompt ?? '').trim() && (question.choices ?? []).length >= 2)
}

export function quizStatusLabel(item) {
  if (item?.deleted_at) return 'Na lixeira'
  return quizReady(item) ? 'Pronto' : 'Rascunho'
}

export function liveCodeLabel(code) {
  return String(code ?? '').toUpperCase()
}

export function scoreRows(report) {
  return (report?.scores ?? []).map((player) => ({
    name: player.name,
    score: player.score ?? 0,
  }))
}
