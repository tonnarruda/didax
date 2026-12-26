import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'

import * as api from '../api/literacy.js'
import '../components/literacy/Literacy.css'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useRole } from '../hooks/useRole.jsx'
import { PROSODY_LABEL, percent } from '../lib/literacy.js'
import { average, groupChange, prosodyCounts, studentChange } from '../lib/readingReport.js'
import './ModulePages.css'

/** Endereço da mesma página com outra turma, mantendo o período. */
function withClass(params, id) {
  const next = new URLSearchParams(params)
  if (id) next.set('turma', id)
  else next.delete('turma')
  return `?${next}`
}

/**
 * Relatório da Fluência Leitora (PRD FL-001 FL-013 a FL-015): por série e por
 * turma e, com uma turma aberta, por aluno. Período e turma ficam no endereço.
 */
export default function ReadingReportPage() {
  const { href } = useRole()
  const [params, setParams] = useSearchParams()
  const [busy, setBusy] = useState('')
  const [failed, setFailed] = useState('')
  const filter = { class_id: params.get('turma') ?? '', from: params.get('de') ?? '', to: params.get('ate') ?? '' }
  const { data: loaded, error, loading, reload } = useAsync((signal) => api.readingReport(filter, signal), { deps: [filter.class_id, filter.from, filter.to] })
  useDocumentTitle('Relatório da Fluência Leitora')
  const set = (key, value) => {
    const next = new URLSearchParams(params)
    if (value) next.set(key, value)
    else next.delete(key)
    setParams(next, { replace: true })
  }
  const download = async (format) => {
    setBusy(format)
    setFailed('')
    try {
      await api.downloadReadingReport(filter, format)
    } catch (err) {
      setFailed(err.userMessage || err.message)
    } finally {
      setBusy('')
    }
  }
  // Ao trocar de turma, a resposta anterior ainda está aqui por um instante.
  const data = loaded?.class_id === filter.class_id ? loaded : null
  const one = filter.class_id ? data?.classes[0] : null
  const read = data?.classes.some((c) => c.summary.readings > 0) ?? false
  return (
    <div className="module-page">
      <p className="lit-back">
        {filter.class_id ? (
          <Link to={withClass(params, '')}>← Todas as turmas</Link>
        ) : (
          <Link to={href('/letramento/leitura')}>← Fluência Leitora</Link>
        )}
      </p>
      <header className="page-head">
        <div>
          <h2 className="lit-section-title">{one ? `Fluência Leitora · ${one.name}` : 'Relatório da Fluência Leitora'}</h2>
          <p className="page-head__subtitle">Só entram leituras aprovadas. As médias usam a última leitura de cada aluno no período.</p>
        </div>
      </header>
      <div className="lit-toolbar">
        <label className="field">
          <span className="field__label">De</span>
          <input className="input" type="date" value={filter.from || data?.from || ''} onChange={(e) => set('de', e.target.value)} />
        </label>
        <label className="field">
          <span className="field__label">Até</span>
          <input className="input" type="date" value={filter.to || data?.to || ''} onChange={(e) => set('ate', e.target.value)} />
        </label>
        <div className="lit-toolbar__actions">
          <button type="button" className="btn btn--ghost" disabled={!!busy || !read} onClick={() => download('csv')}>
            {busy === 'csv' ? 'Baixando…' : 'Baixar CSV'}
          </button>
          <button type="button" className="btn btn--ghost" disabled={!!busy || !read} onClick={() => download('xlsx')}>
            {busy === 'xlsx' ? 'Baixando…' : 'Baixar Excel'}
          </button>
        </div>
      </div>
      {failed && <Banner tone="error">{failed}</Banner>}
      {error ? (
        <PanelError error={error} onRetry={reload} />
      ) : !data || loading ? (
        <PanelLoading rows={4} label="Montando o relatório…" />
      ) : !read ? (
        <PanelEmpty message="Nenhuma leitura aprovada neste período." />
      ) : one ? (
        <Students group={one} />
      ) : (
        <Groups data={data} params={params} />
      )}
    </div>
  )
}

function Groups({ data, params }) {
  return (
    <>
      {data.grades.length > 1 && (
        <section aria-label="Por série">
          <h3 className="lit-h3">Por série</h3>
          <SummaryTable first="Série" rows={data.grades.map((g) => ({ key: g.label, name: g.label, note: `${g.classes} ${g.classes === 1 ? 'turma' : 'turmas'}`, summary: g.summary }))} />
        </section>
      )}
      <section aria-label="Por turma">
        <h3 className="lit-h3">Por turma</h3>
        <SummaryTable
          first="Turma"
          rows={data.classes.map((c) => ({
            key: c.id,
            name: c.summary.readings ? (
              <Link to={withClass(params, c.id)}>{c.name}</Link>
            ) : (
              c.name
            ),
            note: c.missing ? `${c.missing} sem leitura` : '',
            summary: c.summary,
          }))}
        />
      </section>
      <p className="lit-muted">
        A evolução compara a primeira e a última leitura do aluno só quando os textos são da mesma série e da mesma dificuldade. As médias não servem para comparar turmas que leram textos diferentes.
      </p>
    </>
  )
}

function SummaryTable({ first, rows }) {
  return (
    <div className="lit-table-wrap">
      <table className="lit-table lit-table--list">
        <thead>
          <tr>
            <th scope="col">{first}</th>
            <th scope="col">Alunos com leitura</th>
            <th scope="col">Palavras/min</th>
            <th scope="col">Precisão</th>
            <th scope="col">Expressividade</th>
            <th scope="col">Evolução</th>
          </tr>
        </thead>
        <tbody>
          {rows.map(({ key, name, note, summary }) => (
            <tr key={key}>
              <th scope="row">
                {name}
                {note && <span className="lit-cell-note">{note}</span>}
              </th>
              <td>{summary.students}</td>
              <td>{average(summary.words_per_minute)}</td>
              <td>{percent(summary.accuracy)}</td>
              <td>{prosodyCounts(summary.prosody)}</td>
              <Change {...groupChange(summary)} />
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

function Students({ group }) {
  return (
    <>
      {group.missing > 0 && (
        <p className="lit-muted">
          {group.missing} {group.missing === 1 ? 'aluno matriculado não tem' : 'alunos matriculados não têm'} leitura aprovada no período.
        </p>
      )}
      <div className="lit-table-wrap">
        <table className="lit-table lit-table--list">
          <thead>
            <tr>
              <th scope="col">Aluno</th>
              <th scope="col">Leituras</th>
              <th scope="col">Última leitura</th>
              <th scope="col">Palavras/min</th>
              <th scope="col">Precisão</th>
              <th scope="col">Expressividade</th>
              <th scope="col">Do início ao fim</th>
            </tr>
          </thead>
          <tbody>
            {group.students.map((st) => (
              <tr key={st.student_id}>
                <th scope="row">{st.name || 'Aluno'}</th>
                <td>{st.readings}</td>
                <td>
                  {new Date(st.last.read_at).toLocaleDateString('pt-BR')}
                  <span className="lit-cell-note">{st.last.text}</span>
                </td>
                <td>{average(st.last.words_per_minute)}</td>
                <td>{percent(st.last.accuracy)}</td>
                <td>{PROSODY_LABEL[st.last.prosody_label] ?? '—'}</td>
                <Change {...studentChange(st)} />
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </>
  )
}

const Change = ({ main, note }) => (
  <td>
    {main}
    {note && <span className="lit-cell-note">{note}</span>}
  </td>
)
