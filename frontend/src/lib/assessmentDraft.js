// Salvamento automático do editor de avaliação: o corpo enviado ao servidor e
// o que impede de salvar agora (o servidor recusa a avaliação inteira se uma
// questão estiver incompleta, então o rascunho espera em vez de dar erro).

/** Estado do formulário → corpo do PUT da avaliação. */
export function draftPayload(form) {
  return {
    title: form.title, subject: form.subject, grade: form.grade,
    class_ids: form.class_ids, student_ids: form.student_ids ?? [], rubric: form.rubric,
    kind: form.kind, counts_for_grade: form.counts_override,
    shuffle_items: Boolean(form.shuffle_items),
    // Vazio na criação: o servidor usa o período de hoje.
    ...(form.period_id ? { period_id: form.period_id } : {}),
    items: form.items.map((item) => ({ ...item, points: Number(item.points) })),
  }
}

/** Chave para comparar o que está na tela com o que foi salvo. */
export function draftKey(form) {
  return form ? JSON.stringify(draftPayload(form)) : ''
}

const clean = (values) => (values ?? []).map((v) => String(v).trim()).filter(Boolean)

/**
 * Por que o rascunho ainda não pode ser salvo, ou '' se pode. Espelha a
 * validação do servidor (domain/assessment validate).
 */
export function draftBlocker(form) {
  if (!form) return ''
  if (!String(form.title ?? '').trim()) return 'Dê um título para salvar.'
  if ((form.student_ids ?? []).length > 0 && (form.class_ids ?? []).length === 0) {
    return 'Escolha a turma dos alunos selecionados para salvar.'
  }
  for (const [i, item] of (form.items ?? []).entries()) {
    const n = i + 1
    if (!String(item.prompt ?? '').trim()) return `Escreva o enunciado da questão ${n} para salvar.`
    if (!(Number(item.points) > 0)) return `Dê um peso maior que zero à questão ${n} para salvar.`
    if (item.type === 'mcq') {
      const choices = clean(item.choices)
      if (choices.length < 2 || !choices.includes(String(item.answer ?? '').trim())) {
        return `Complete as alternativas e o gabarito da questão ${n} para salvar.`
      }
    }
  }
  return ''
}
