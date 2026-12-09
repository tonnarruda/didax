/**
 * Opções de um filtro de valor exato (Disciplina, Série): a lista padrão mais
 * os valores que já existem nos dados do professor. O servidor compara o valor
 * inteiro (sem diferenciar maiúsculas); com só a lista padrão, uma questão
 * gravada como "Matematica" ou "5o ano" não teria filtro que a encontrasse.
 *
 * Valores iguais sem diferenciar maiúsculas aparecem uma vez, na grafia da
 * lista padrão. Os extras vêm depois, em ordem alfabética.
 */
export function filterOptions(base, values) {
  const seen = new Set(base.map((v) => v.toLocaleLowerCase('pt-BR')))
  const extra = []
  for (const raw of values ?? []) {
    const v = String(raw ?? '').trim()
    const key = v.toLocaleLowerCase('pt-BR')
    if (!v || seen.has(key)) continue
    seen.add(key)
    extra.push(v)
  }
  extra.sort((a, b) => a.localeCompare(b, 'pt-BR'))
  return [...base, ...extra].map((v) => ({ value: v, label: v }))
}
