import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { request } from '../api/client.js'
import { IconDownload } from '../components/icons/Icons.jsx'
import { Banner, Spinner } from '../components/ui.jsx'
import { formatScore } from '../lib/reports.js'

export default function ManagementPage({ role }) {
  const scope = role === 'coordenador' ? 'nas suas turmas' : 'na escola'
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    request('/v1/analytics/management')
      .then((body) => { setData(body); setError('') })
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false))
  }, [])

  const classes = data?.classes ?? []

  return (
    <div className="pe pl mgmt-page mg">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Gestão</h1>
          <p className="pl-head__sub">O que pede atenção {scope} neste período, turma por turma, e por onde começar.</p>
        </div>
        <button type="button" className="pe-btn pe-btn--secondary" disabled>
          <IconDownload /> Relatório executivo (PDF)
        </button>
      </div>
      {loading ? <p role="status" className="pe-loading pl-loading"><Spinner /> Calculando o que pede atenção…</p> : null}
      {error ? <Banner tone="error">{error}</Banner> : null}
      {data && !error ? (
        <div className="mg-body">
          <dl className="rp-kpis mg-kpis" aria-label="Resumo">
            <div className={`rp-kpi${classes.length > 0 ? ' rp-kpi--alert' : ''}`}>
              <dt>Turmas que pedem atenção</dt>
              <dd>{classes.length}</dd>
            </div>
          </dl>
          <section className="mg-priorities" aria-label="O que pede atenção">
            <h2 className="mg-h2">O que pede atenção</h2>
            {classes.length === 0 ? (
              <div className="pe-card mg-calm">
                <p className="rp-empty__title">Nenhuma turma pede atenção agora</p>
                <p className="rp-empty__desc">Os alertas aparecem quando as avaliações forem corrigidas.</p>
              </div>
            ) : (
              <ul className="mg-cards">
                {classes.map((item) => (
                  <li className="pe-card mg-card" key={item.class_id}>
                    <div className="mg-card__head">
                      <h3 className="mg-card__title">{item.name}</h3>
                      <span className="pe-tag pe-tag--warning">Atenção</span>
                    </div>
                    <ul className="mg-facts">
                      <li>{item.reason} Média {formatScore(item.average)}.</li>
                    </ul>
                    <div className="mg-card__actions">
                      <Link className="pe-btn pe-btn--primary" to={`/diagnostico?visao=turma&turma=${encodeURIComponent(item.class_id)}`}>
                        Ver os alunos e agir
                      </Link>
                      <Link className="pe-btn pe-btn--ghost" to={`/relatorios?turma=${encodeURIComponent(item.class_id)}`}>
                        Notas da turma
                      </Link>
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </section>
        </div>
      ) : null}
    </div>
  )
}
