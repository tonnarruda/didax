import { ENEM_DISCLAIMER } from '../../lib/literacy.js'

/**
 * Competências ENEM de uma correção (SPEC-023 Fase 2). Com pontos quando o
 * servidor os manda (não manda ao aluno do 9º ano); sempre com o aviso de
 * estimativa quando há pontuação.
 */
export default function EnemScores({ result }) {
  const hasPoints = result.final.criteria.some((c) => c.points != null)
  return (
    <section className="lit-enem" aria-label="Competências ENEM">
      <div className="lit-table-wrap">
        <table className="lit-table">
          <thead>
            <tr>
              <th scope="col">Competência</th>
              <th scope="col">Nível</th>
              {hasPoints && <th scope="col">Pontos</th>}
            </tr>
          </thead>
          <tbody>
            {result.final.criteria.map((c) => (
              <tr key={c.key}>
                <th scope="row">{c.name}</th>
                <td>{c.level_label}</td>
                {hasPoints && <td>{c.points}</td>}
              </tr>
            ))}
          </tbody>
          {result.enem_total != null && (
            <tfoot>
              <tr>
                <th scope="row">Total estimado</th>
                <td />
                <td>
                  <strong>{result.enem_total}</strong> / 1000
                </td>
              </tr>
            </tfoot>
          )}
        </table>
      </div>
      {(hasPoints || result.enem_total != null) && <p className="lit-ai-note">{ENEM_DISCLAIMER}</p>}
    </section>
  )
}
