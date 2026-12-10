import { useEffect, useId, useState } from 'react'
import { Link, useParams, useSearchParams } from 'react-router-dom'

import Logo from '../components/Logo.jsx'
import { IconChevronLeft, IconDownload } from '../components/icons/Icons.jsx'
import { downloadSchoolStatementPDF, getSchoolStatement } from './api.js'
import { ROLE_LABEL, aiFeatureLabel, formatCount, formatCredits, formatDateTime, maskCNPJ } from './format.js'
import { dayLabel, monthLong, shareOf, statementLines, statementTitle } from './statement.js'
import './statement.css'

/**
 * Extrato de créditos de IA de uma escola num mês (SPEC-018 CR-13): o
 * documento que o Didax envia à escola. A tela é a prévia; "Baixar PDF" baixa
 * o arquivo gerado no servidor, com o mesmo conteúdo.
 */
export default function StatementPage() {
  const { id } = useParams()
  const uid = useId()
  const [search, setSearch] = useSearchParams()
  const period = search.get('mes') ?? ''
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  const [downloading, setDownloading] = useState(false)
  const [downloadError, setDownloadError] = useState('')

  const download = async () => {
    setDownloading(true)
    setDownloadError('')
    try {
      await downloadSchoolStatementPDF(id, data.period)
    } catch (err) {
      setDownloadError(err.message)
    } finally {
      setDownloading(false)
    }
  }

  useEffect(() => {
    let alive = true
    setError('')
    getSchoolStatement(id, period)
      .then((d) => alive && setData(d))
      .catch((err) => alive && setError(err.message))
    return () => {
      alive = false
    }
  }, [id, period])

  // O título vira o nome sugerido do PDF.
  useEffect(() => {
    if (!data) return undefined
    const before = document.title
    document.title = statementTitle(data.school.name, data.period)
    return () => {
      document.title = before
    }
  }, [data])

  const back = `/backoffice/escolas/${encodeURIComponent(id)}/creditos`

  return (
    <div className="stmt-page">
      <div className="stmt-toolbar">
        <Link className="btn btn--ghost" to={back}>
          <IconChevronLeft aria-hidden="true" /> Créditos da escola
        </Link>
        {data && (
          <div className="stmt-toolbar__actions">
            <label className="sr-only" htmlFor={`${uid}-mes`}>
              Mês do extrato
            </label>
            <select id={`${uid}-mes`} className="select" value={data.period} onChange={(e) => setSearch({ mes: e.target.value }, { replace: true })}>
              {data.periods.map((p, i) => (
                <option key={p} value={p}>
                  {monthLong(p)}
                  {i === 0 ? ' (atual)' : ''}
                </option>
              ))}
            </select>
            <button type="button" className="btn btn--primary" onClick={download} disabled={downloading} aria-busy={downloading}>
              <IconDownload aria-hidden="true" /> {downloading ? 'Gerando PDF…' : 'Baixar PDF'}
            </button>
          </div>
        )}
      </div>
      {(error || downloadError) && (
        <p className="bo__alert" role="alert">
          {error || `Não foi possível baixar o PDF: ${downloadError}`}
        </p>
      )}
      {!data && !error && <p className="bo__muted">Carregando…</p>}
      {data && (
        <>
          <p className="stmt-hint">Esta é a prévia do documento. “Baixar PDF” baixa o arquivo para enviar à escola.</p>
          <Statement data={data} />
        </>
      )}
    </div>
  )
}

function Statement({ data }) {
  const { school, summary: s } = data
  const lines = statementLines(data.entries)
  const franchiseLeft = Math.max(s.allowance - s.from_allowance, 0)
  const sources = [
    s.from_allowance > 0 && `${formatCredits(s.from_allowance)} da franquia`,
    s.from_packages > 0 && `${formatCredits(s.from_packages)} de pacotes`,
    s.overage > 0 && `${formatCredits(s.overage)} além do saldo`,
  ].filter(Boolean)
  const place = [school.city, school.uf].filter(Boolean).join('/')

  return (
    <article className="stmt" aria-label={`Extrato de ${school.name}, ${monthLong(data.period)}`}>
      <header className="stmt__head">
        <div className="stmt__brand">
          <Logo />
          <span className="stmt__doc">Extrato de créditos de IA</span>
        </div>
        <div className="stmt__period">
          <span className="stmt__month">{monthLong(data.period)}</span>
          <span className="stmt__muted">{data.current ? `Mês em andamento · valores até ${formatDateTime(new Date().toISOString())}` : 'Mês fechado'}</span>
        </div>
      </header>

      <section className="stmt__school" aria-label="Escola">
        <h1 className="stmt__name">{school.name}</h1>
        <p className="stmt__muted">
          {[school.legal_name, school.cnpj && `CNPJ ${maskCNPJ(school.cnpj)}`, place].filter(Boolean).join(' · ')}
        </p>
      </section>

      <section aria-label="Resumo do mês">
        <dl className="stmt__summary">
          <div>
            <dt>Franquia do mês</dt>
            <dd>{formatCredits(s.allowance)}</dd>
            <span className="stmt__muted">créditos incluídos no contrato</span>
          </div>
          <div>
            <dt>Créditos usados</dt>
            <dd>{formatCredits(s.used)}</dd>
            <span className="stmt__muted">
              {s.uses ? `${formatCount(s.uses)} ${s.uses === 1 ? 'uso' : 'usos'}` : 'nenhum uso'}
              {sources.length > 1 || s.from_packages > 0 || s.overage > 0 ? ` · ${sources.join(' · ')}` : ''}
            </span>
          </div>
          <div>
            <dt>{data.current ? 'Restam da franquia' : 'Sobraram da franquia'}</dt>
            <dd>{formatCredits(franchiseLeft)}</dd>
            <span className="stmt__muted">a franquia não acumula para o mês seguinte</span>
          </div>
          <div>
            <dt>Pacotes no mês</dt>
            <dd>{s.granted ? `+${formatCredits(s.granted)}` : '—'}</dd>
            <span className="stmt__muted">{s.adjusted ? `ajuste de −${formatCredits(s.adjusted)}` : s.granted ? 'créditos contratados à parte' : 'nenhum pacote no mês'}</span>
          </div>
        </dl>
      </section>

      {s.uses === 0 && lines.length === 0 ? (
        <p className="stmt__empty">Nenhum uso de IA e nenhuma movimentação em {monthLong(data.period)}.</p>
      ) : (
        <>
          {data.by_user.length > 0 && (
            <section className="stmt__section" aria-labelledby="stmt-people">
              <h2 id="stmt-people" className="stmt__title">
                Uso por pessoa
              </h2>
              <table className="stmt__table">
                <thead>
                  <tr>
                    <th>Pessoa</th>
                    <th className="num">Usos</th>
                    <th className="num">Créditos</th>
                    <th className="num">Do total</th>
                  </tr>
                </thead>
                <tbody>
                  {data.by_user.map((u) => (
                    <tr key={u.user_id}>
                      <td>
                        {u.name || 'Pessoa removida'}
                        {u.role && <span className="stmt__sub">{ROLE_LABEL[u.role] ?? u.role}</span>}
                      </td>
                      <td className="num">{formatCount(u.uses)}</td>
                      <td className="num">{formatCredits(u.credits)}</td>
                      <td className="num">{shareOf(u.credits, s.used)}%</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </section>
          )}

          {data.by_feature.length > 0 && (
            <section className="stmt__section" aria-labelledby="stmt-features">
              <h2 id="stmt-features" className="stmt__title">
                Uso por funcionalidade
              </h2>
              <table className="stmt__table">
                <thead>
                  <tr>
                    <th>Funcionalidade</th>
                    <th className="num">Usos</th>
                    <th className="num">Créditos</th>
                    <th className="num">Do total</th>
                  </tr>
                </thead>
                <tbody>
                  {data.by_feature.map((f) => (
                    <tr key={f.feature}>
                      <td>{aiFeatureLabel(f.feature)}</td>
                      <td className="num">{formatCount(f.uses)}</td>
                      <td className="num">{formatCredits(f.credits)}</td>
                      <td className="num">{shareOf(f.credits, s.used)}%</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </section>
          )}

          <section className="stmt__section" aria-labelledby="stmt-lines">
            <h2 id="stmt-lines" className="stmt__title">
              Movimentações
            </h2>
            <p className="stmt__muted">Usos da mesma pessoa na mesma funcionalidade e no mesmo dia aparecem juntos. Devoluções por falha da IA já estão descontadas.</p>
            <table className="stmt__table">
              <thead>
                <tr>
                  <th>Dia</th>
                  <th>Descrição</th>
                  <th className="num">Créditos</th>
                </tr>
              </thead>
              <tbody>
                {lines.map((l) => (
                  <tr key={l.key}>
                    <td className="stmt__day">{dayLabel(l.day)}</td>
                    <td>
                      {l.kind === 'uso' ? (
                        <>
                          {l.what}
                          <span className="stmt__sub">
                            {l.who}
                            {l.uses > 0 ? ` · ${l.uses} ${l.uses === 1 ? 'uso' : 'usos'}` : ' · devolução'}
                          </span>
                        </>
                      ) : (
                        l.what
                      )}
                    </td>
                    <td className={`num ${l.credits > 0 ? 'stmt__in' : ''}`}>
                      {l.credits > 0 ? '+' : '−'}
                      {formatCredits(Math.abs(l.credits))}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </section>
        </>
      )}

      <footer className="stmt__foot">
        Valores em créditos de IA do Didax. Emitido em {formatDateTime(new Date().toISOString())}.
      </footer>
    </article>
  )
}
