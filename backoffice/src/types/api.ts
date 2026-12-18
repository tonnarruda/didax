/** Página de uma listagem paginada no servidor. */
export interface Page<T> {
  items: T[]
  total: number
  page: number
  page_size: number
}

/** Lista simples devolvida pela API ({ items }). */
export interface ItemList<T> {
  items: T[]
}

export interface FieldError {
  field: string
  reason: string
}
