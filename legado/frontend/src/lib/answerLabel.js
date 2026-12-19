/**
 * Rótulo de resposta de verdadeiro ou falso para a tela: a API guarda "true"
 * e "false" (a IA e o gabarito também usam V, F, verdadeiro, falso), e a
 * correção mostrava "true" ao professor (QA IA-PROFESSOR A-28). Qualquer outro
 * valor volta como veio.
 */
export function trueFalseLabel(value) {
  const v = String(value ?? '').trim().toLowerCase()
  if (['true', 'verdadeiro', 'v'].includes(v)) return 'Verdadeiro'
  if (['false', 'falso', 'f'].includes(v)) return 'Falso'
  return value
}

/** Resposta para exibir: traduz V/F quando a questão é de verdadeiro ou falso. */
export function answerLabel(value, type) {
  return type === 'true_false' ? trueFalseLabel(value) : value
}
