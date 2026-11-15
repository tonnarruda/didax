/**
 * Envia scans em lotes e junta os resultados (BUG-01 do review E2E).
 *
 * Se um lote falha depois de outro ter importado algo, o progresso não pode
 * sumir: o servidor já gravou (e debitou a cota de) cada prova aceita. Os
 * arquivos do lote que falhou e dos seguintes viram erros por arquivo, e o
 * envio para — repetir o lote contra um 429 de cota só pioraria.
 *
 * Sem nada importado ainda, a falha sobe inteira para a UI mostrar o erro real
 * (sessão expirada, cota, rede). Cancelamento (AbortError) sempre sobe.
 *
 * @template T
 * @param {T[]} files
 * @param {(batch: T[]) => Promise<{ items?: unknown[], errors?: { index?: number }[] }>} sendBatch
 * @param {number} size
 * @param {(file: T) => string} filenameOf
 */
export async function importInBatches(files, sendBatch, size, filenameOf) {
  const items = []
  const errors = []
  for (let start = 0; start < files.length; start += size) {
    const batch = files.slice(start, start + size)
    let result
    try {
      result = await sendBatch(batch)
    } catch (err) {
      if (err?.name === 'AbortError' || items.length === 0) throw err
      const message = err?.userMessage || err?.message || 'falha ao importar'
      files.slice(start).forEach((file, i) => {
        errors.push({ index: start + i, filename: filenameOf(file), message })
      })
      break
    }
    items.push(...(result.items ?? []))
    errors.push(...(result.errors ?? []).map((e) => ({ ...e, index: (e.index ?? 0) + start })))
  }
  return { items, errors }
}

/** Mensagens de erro sem repetição, para o aviso não listar "Sem conexão" 15 vezes. */
export function distinctMessages(errors) {
  return [...new Set((errors ?? []).map((e) => e.message).filter(Boolean))]
}
