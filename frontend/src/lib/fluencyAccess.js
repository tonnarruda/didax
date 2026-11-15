/**
 * Fluência (leitura em voz alta) é atividade de Português: o menu só aparece
 * para quem tem ao menos uma turma dessa disciplina — o professor que a leciona
 * ou o aluno matriculado nela.
 *
 * Aceita variações de grafia ("Português", "portugues", "Língua Portuguesa").
 */
export function isPortugueseSubject(subject) {
  const s = String(subject ?? '')
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .toLowerCase()
  return s.includes('portugu')
}

/** @param {{ subject?: string }[] | null | undefined} classes */
export function hasPortugueseClass(classes) {
  return (classes ?? []).some((c) => isPortugueseSubject(c?.subject))
}
