// Remover com desfazer: a lista guarda o que saiu e de onde, numa pilha.
// Desfazer devolve o último removido à posição original; desfazer de novo, o
// anterior. Como a pilha desfaz na ordem inversa, cada posição volta a valer.

/** Tira o item `index`; devolve a lista nova e a entrada da pilha. */
export function removeAt(items, index) {
  if (index < 0 || index >= items.length) return { items, removed: null }
  return {
    items: items.filter((_, i) => i !== index),
    removed: { item: items[index], index },
  }
}

/** Devolve o último removido; a pilha perde o topo. */
export function undoLast(items, stack) {
  if (!stack.length) return { items, stack, restored: null }
  const restored = stack[stack.length - 1]
  const at = Math.min(Math.max(restored.index, 0), items.length)
  return {
    items: [...items.slice(0, at), restored.item, ...items.slice(at)],
    stack: stack.slice(0, -1),
    restored: { ...restored, index: at },
  }
}

/** Índice em edição depois de remover `removed` (null se era ele). */
export function editingAfterRemove(editing, removed) {
  if (editing === null || editing === undefined) return null
  if (editing === removed) return null
  return editing > removed ? editing - 1 : editing
}

/** Índice em edição depois de devolver um item em `restored`. */
export function editingAfterRestore(editing, restored) {
  if (editing === null || editing === undefined) return null
  return editing >= restored ? editing + 1 : editing
}
