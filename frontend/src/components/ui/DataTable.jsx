import { cx } from '../../lib/cx.js'
import './DataTable.css'

/**
 * Tabela que vira lista de cartões abaixo de 640 px (padrão único do app,
 * SPEC-005 NF-14): cada célula mostra o rótulo da coluna no celular.
 * columns: [{ key, label, render(row), align?, primary? }]; a coluna primary é
 * o título do cartão. rowKey(row) dá a chave.
 */
export function DataTable({ columns, rows, rowKey, caption }) {
  return (
    <table className="dtable">
      {caption && <caption className="sr-only">{caption}</caption>}
      <thead>
        <tr>
          {columns.map((c) => (
            <th key={c.key} scope="col" className={cx(c.align === 'end' && 'dtable--end')}>
              {c.label}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {rows.map((row) => (
          <tr key={rowKey(row)}>
            {columns.map((c) => (
              <td key={c.key} data-label={c.label} className={cx(c.primary && 'dtable__primary', c.align === 'end' && 'dtable--end')}>
                {c.render(row)}
              </td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  )
}
