import { useEffect, useMemo, useRef, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import * as fluency from '../api/fluency.js'
import { classRoster } from '../api/students.js'
import { IconAssessment, IconBookText, IconEye, IconHome, IconLibrary, IconPencil, IconReports, IconSearch, IconSparkles, IconStudents, IconViewList } from '../components/icons/Icons.jsx'
import Pagination from '../components/Pagination.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import Sparkline from '../components/Sparkline.jsx'
import { TabPanel, Tabs } from '../components/Tabs.jsx'
import { Banner, Chip, Field, FilterSelect } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { usePagination } from '../hooks/usePagination.js'
import { useRole } from '../hooks/useRole.jsx'
import { defaultReadingSchedule, filterPublishedMaterials, fluencyGradeNumber, localInputToISO, materialExcerpt, materialMeta, METRIC_HINT, parseWordList, progressChart, progressChartAxisLabel, progressChartTickIndexes, prosodyLabel, publishedMaterials, scheduleProblem, selectedStudents, teacherActivities, teacherDashboard, teacherReadingRows, teacherReports, teacherStudentBoard, teacherStudentDiagnosis, teacherWaitingRows, tierLabel, TIER_LABEL, TOKEN_LEGEND, tokenChipText, typedReadingText } from '../lib/fluency.js'
import { toggleTarget } from '../lib/targeting.js'
import './FluencyPages.css'
import './ModulePages.css'
import './PlanEditorPage.css'

const TABS = [
  { id: 'dashboard', label: 'Dashboard', Icon: IconHome },
  { id: 'atividades', label: 'Atividades', Icon: IconAssessment },
  { id: 'alunos', label: 'Alunos', Icon: IconStudents },
  { id: 'biblioteca', label: 'Biblioteca de Textos', Icon: IconLibrary },
  { id: 'relatorios', label: 'Relatórios', Icon: IconReports },
]

const EXTRA_VIEWS = ['pedir', 'revisar', 'aguardando']

const ACTIVITY_FILTERS = [
  { id: 'andamento', label: 'Em andamento' },
  { id: 'revisar', label: 'Para revisar' },
  { id: 'concluida', label: 'Concluídas' },
  { id: 'aguardando', label: 'Aguardando' },
]

function formatPct(value) {
  return `${Number(value || 0).toFixed(1).replace('.', ',')}%`
}

function formatShare(value) {
  return `${Math.round(Number(value || 0))}%`
}

function formatNumber(value) {
  return Number(value || 0).toFixed(1).replace('.', ',')
}

function formatClock(seconds) {
  const total = Math.max(0, Math.round(Number(seconds) || 0))
  const min = Math.floor(total / 60)
  const sec = String(total % 60).padStart(2, '0')
  return `${min}:${sec}`
}

function formatDate(value) {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  return date.toLocaleDateString('pt-BR')
}

function activityResultHref(href, row, classId, listen = false) {
  const params = new URLSearchParams()
  params.set('chave', row.key)
  const turma = classId || String(row.key || '').split('|')[0]
  if (turma) params.set('turma', turma)
  if (listen) params.set('ouvir', '1')
  return href(`/fluencia/atividades?${params.toString()}`)
}

function FluencyAudioPlay({ sessionId, durationS }) {
  const audioRef = useRef(null)
  const urlRef = useRef('')
  const [playing, setPlaying] = useState(false)
  const [busy, setBusy] = useState(false)

  useEffect(() => () => {
    if (urlRef.current) URL.revokeObjectURL(urlRef.current)
  }, [])

  async function toggle() {
    const el = audioRef.current
    if (!el || !sessionId) return
    if (playing) {
      el.pause()
      setPlaying(false)
      return
    }
    if (!el.src) {
      setBusy(true)
      try {
        const blob = await fluency.audioBlob(sessionId)
        urlRef.current = URL.createObjectURL(blob)
        el.src = urlRef.current
      } catch {
        setBusy(false)
        return
      }
      setBusy(false)
    }
    try {
      await el.play()
      setPlaying(true)
    } catch {
      setPlaying(false)
    }
  }

  return (
    <div className="flu-audio">
      <button
        className="flu-audio__play"
        type="button"
        onClick={toggle}
        disabled={busy || !sessionId}
        aria-label={playing ? 'Pausar áudio' : 'Ouvir áudio'}
      >
        {playing ? '❚❚' : '▶'}
      </button>
      <span className="flu-audio__wave" aria-hidden="true">
        <span /><span /><span /><span /><span /><span /><span /><span /><span /><span />
      </span>
      {durationS ? <span className="flu-audio__time">{formatClock(durationS)}</span> : null}
      <audio ref={audioRef} onEnded={() => setPlaying(false)} />
    </div>
  )
}

function StatusChip({ status, label }) {
  return <span className={`flu-status flu-status--${status || 'neutro'}`}>{label}</span>
}

function TeacherActivities({ list, query, kind, status, onQuery, onKind, onStatus, href, pager, dash, onOpenTab, onCreate, classId }) {
  return (
    <div className="flu-ativ">
      <div className="flu-ativ__head">
        <div>
          <h2 className="flu-ativ__title">Atividades de Fluência Leitora</h2>
          <p className="flu-ativ__subtitle">Crie, acompanhe e gerencie as atividades de leitura da turma.</p>
        </div>
        <div className="flu-ativ__tools">
          <input
            className="flu-ativ__search"
            type="search"
            value={query}
            onChange={(e) => onQuery(e.target.value)}
            placeholder="Buscar atividade..."
            aria-label="Buscar atividade"
          />
          <FilterSelect
            label="Status: Todos"
            value={status}
            onChange={onStatus}
            options={ACTIVITY_FILTERS.map((filter) => ({ value: filter.id, label: filter.label }))}
          />
          <FilterSelect
            label="Tipo: Todos"
            value={kind}
            onChange={onKind}
            options={[
              { value: 'text', label: 'Leitura de texto' },
              { value: 'words', label: 'Lista de palavras' },
            ]}
          />
          <button className="pe-btn pe-btn--primary" type="button" onClick={onCreate}>+ Criar Atividade</button>
        </div>
      </div>
      <div className="flu-ativ__chips" role="group" aria-label="Situação da atividade">
        {ACTIVITY_FILTERS.map((filter) => (
          <button
            key={filter.id}
            className={`flu-ativ__chip${status === filter.id ? ' is-on' : ''}`}
            type="button"
            onClick={() => onStatus(status === filter.id ? '' : filter.id)}
          >
            {filter.label} ({list.counts[filter.id] || 0})
          </button>
        ))}
      </div>
      {dash.preLeitorCount > 0 && (
        <p className="flu-dash__alert">
          {dash.preLeitorCount === 1 ? '1 aluno está em Pré-leitor.' : `${dash.preLeitorCount} alunos estão em Pré-leitor.`}
          {' '}
          <button className="flu-dash__link" type="button" onClick={() => onOpenTab('alunos')}>Ver alunos</button>
        </p>
      )}
      {list.items.length === 0 && (
        <p className="flu-teach__empty">
          {query || kind || status ? 'Nenhuma atividade com esses filtros.' : 'Ainda não há leitura pedida.'}
        </p>
      )}
      {list.items.length > 0 && (
        <>
          <div className="flu-table-wrap">
            <table className="flu-table">
              <thead>
                <tr>
                  <th>Atividade</th>
                  <th>Tipo</th>
                  <th>Status</th>
                  <th>Data</th>
                  <th>Participação</th>
                  <th>PCPM Médio</th>
                  <th>Resultado</th>
                  <th>Ações</th>
                </tr>
              </thead>
              <tbody>
                {pager.items.map((row) => {
                  return (
                    <tr key={row.key}>
                      <td>
                        <strong className="flu-teach__name">{row.title}</strong>
                        <span className="flu-teach__meta">{[row.className, `${row.asked} ${row.asked === 1 ? 'aluno' : 'alunos'}`].filter(Boolean).join(' · ')}</span>
                      </td>
                      <td><span className={`flu-kind flu-kind--${row.kind}`}>{row.kindLabel}</span></td>
                      <td><StatusChip status={row.status} label={row.statusLabel} /></td>
                      <td>{formatDate(row.createdAt)}</td>
                      <td>
                        <div className="flu-ativ__progress">
                          <span>{row.submitted}/{row.asked} alunos ({formatShare(row.participationPct)})</span>
                          <span className="flu-ativ__bar" aria-hidden="true">
                            <span className="flu-ativ__bar-fill" style={{ '--share': row.asked ? row.submitted / row.asked : 0 }} />
                          </span>
                        </div>
                      </td>
                      <td>
                        {row.kind === 'text' && row.avgPcpm ? `${formatNumber(row.avgPcpm)} PCPM` : '—'}
                      </td>
                      <td>{row.resultLabel}</td>
                      <td>
                        <div className="flu-ativ__actions">
                          {row.status === 'concluida' && (
                            <>
                              <Link className="pe-btn pe-btn--secondary" to={activityResultHref(href, row, classId)}>Relatório Completo</Link>
                              <Link className="pe-btn pe-btn--secondary" to={activityResultHref(href, row, classId)}>Ver Notas</Link>
                            </>
                          )}
                          {row.status !== 'concluida' && row.status !== 'aguardando' && (
                            <>
                              <Link className="pe-btn pe-btn--secondary" to={activityResultHref(href, row, classId)}>Ver Resultado</Link>
                              {row.audioId && (
                                <Link className="pe-btn pe-btn--secondary" to={activityResultHref(href, row, classId, true)}>Ouvir Áudios</Link>
                              )}
                            </>
                          )}
                          {row.status === 'aguardando' && (
                            <Link className="pe-btn pe-btn--secondary" to={activityResultHref(href, row, classId)}>Ver leitura</Link>
                          )}
                        </div>
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
          <ul className="flu-ativ__list">
            {pager.items.map((row) => {
              return (
                <li key={row.key} className="flu-ativ__row">
                  <div className="flu-ativ__main">
                    <strong className="flu-teach__name">{row.title}</strong>
                    <span className="flu-teach__meta">{[row.kindLabel, row.className, formatDate(row.createdAt)].filter(Boolean).join(' · ')}</span>
                  </div>
                  <StatusChip status={row.status} label={row.statusLabel} />
                  <div className="flu-ativ__progress">
                    <span>{row.submitted}/{row.asked} alunos ({formatShare(row.participationPct)})</span>
                    <span className="flu-ativ__bar" aria-hidden="true">
                      <span className="flu-ativ__bar-fill" style={{ '--share': row.asked ? row.submitted / row.asked : 0 }} />
                    </span>
                  </div>
                  <span className="flu-teach__meta">
                    {row.kind === 'text' && row.avgPcpm ? `${formatNumber(row.avgPcpm)} PCPM · ${row.resultLabel}` : row.resultLabel}
                  </span>
                  <div className="flu-teach__actions">
                    <Link className="pe-btn pe-btn--secondary" to={activityResultHref(href, row, classId)}>
                      {row.status === 'concluida' ? 'Relatório Completo' : row.status === 'aguardando' ? 'Ver leitura' : 'Ver Resultado'}
                    </Link>
                    {row.audioId && row.status !== 'aguardando' && (
                      <Link className="pe-btn pe-btn--secondary" to={activityResultHref(href, row, classId, true)}>Ouvir Áudios</Link>
                    )}
                  </div>
                </li>
              )
            })}
          </ul>
          <Pagination pager={pager} noun={['atividade', 'atividades']} label="Paginação das atividades" />
        </>
      )}
    </div>
  )
}

function TeacherDashboard({ dash, href, onOpenTab, classId }) {
  const classified = dash.classified || 0
  const lead = dash.leading
  return (
    <div className="flu-dash">
      <div className="flu-dash__intro">
        <div>
          <h2 className="flu-ativ__title">Dashboard de Fluência Leitora</h2>
          <p className="flu-ativ__subtitle">Acompanhamento em tempo real da decodificação e fluência leitora da turma</p>
        </div>
        <button className="pe-btn pe-btn--primary" type="button" onClick={() => onOpenTab('pedir')}>+ Criar Atividade de Fluência</button>
      </div>
      <div className="flu-dash__kpis">
        <article className="card flu-dash__kpi">
          <p className="flu-dash__kpi-label">Taxa de Participação</p>
          <div className="flu-dash__kpi-main">
            <p className="flu-dash__kpi-value">{formatShare(dash.participation.pct)}</p>
            {dash.participationSeries?.length > 1 && <Sparkline serie={dash.participationSeries} />}
          </div>
          <p className="flu-teach__hint">{dash.participation.submitted} de {dash.participation.total} {dash.participation.total === 1 ? 'aluno' : 'alunos'}</p>
          {dash.waiting > 0 && <p className="flu-dash__kpi-note">{dash.waiting} {dash.waiting === 1 ? 'leitura pendente' : 'leituras pendentes'}</p>}
        </article>
        <article className="card flu-dash__kpi">
          <p className="flu-dash__kpi-label">Média de Fluência (PCPM)</p>
          <div className="flu-dash__kpi-main">
            <p className="flu-dash__kpi-value">{formatNumber(dash.avgPcpm)} PCPM</p>
            {dash.pcpmSeries?.length > 1 && <Sparkline serie={dash.pcpmSeries} />}
          </div>
          <p className="flu-teach__hint">{METRIC_HINT.pcpm}</p>
        </article>
        <article className="card flu-dash__kpi">
          <p className="flu-dash__kpi-label">Nível de Leitura</p>
          <p className="flu-dash__kpi-value">{lead ? formatShare(lead.pct) : 'Sem faixa'}</p>
          {lead && <p className="flu-teach__hint">{lead.label}</p>}
          {classified > 0 && (
            <div className="flu-dash__stack flu-dash__stack--kpi" role="img" aria-label="Distribuição das faixas">
              {dash.tierShares.filter((row) => row.count > 0).map((row) => (
                <span key={row.tier} className={`flu-dash__stack-part flu-dash__stack-part--${row.tier}`} style={{ '--share': row.count / classified }} />
              ))}
            </div>
          )}
          <p className="flu-teach__hint">{classified ? `${classified} ${classified === 1 ? 'aluno com faixa' : 'alunos com faixa'}` : 'Última leitura revisada de cada aluno'}</p>
        </article>
        <article className="card flu-dash__kpi">
          <p className="flu-dash__kpi-label">Áudios Avaliados</p>
          <div className="flu-dash__kpi-main">
            <p className="flu-dash__kpi-value">{dash.evaluated} {dash.evaluated === 1 ? 'áudio' : 'áudios'}</p>
            {dash.evaluatedSeries?.length > 1 && <Sparkline serie={dash.evaluatedSeries} />}
          </div>
          <p className="flu-teach__hint">{dash.pendingReview} aguardando revisão</p>
        </article>
      </div>

      <div className="flu-dash__grid">
        <section className="card flu-teach__card">
          <h2 className="flu-teach__heading">Visão Geral por Nível de Fluência</h2>
          {classified === 0 && <p className="flu-teach__empty">A distribuição aparece depois da primeira leitura revisada.</p>}
          {classified > 0 && (
            <>
              <div className="flu-dash__stack" role="img" aria-label="Distribuição das faixas">
                {dash.tierShares.filter((row) => row.count > 0).map((row) => (
                  <span
                    key={row.tier}
                    className={`flu-dash__stack-part flu-dash__stack-part--${row.tier}`}
                    style={{ '--share': row.count / classified }}
                  />
                ))}
              </div>
              <ul className="flu-dash__shares">
                {dash.tierShares.map((row) => (
                  <li key={row.tier}>
                    <strong>{formatShare(row.pct)} {row.label}</strong>
                    <span>{row.count} {row.count === 1 ? 'aluno' : 'alunos'}</span>
                  </li>
                ))}
              </ul>
              <ul className="flu-dash__legend">
                {dash.tierShares.map((row) => (
                  <li key={row.tier}>
                    <span className={`flu-dash__swatch flu-dash__swatch--${row.tier}`} aria-hidden="true" />
                    {row.label}
                  </li>
                ))}
              </ul>
            </>
          )}
          {dash.preLeitorCount > 0 && (
            <p className="flu-dash__alert">
              {dash.preLeitorCount === 1 ? '1 aluno está em Pré-leitor.' : `${dash.preLeitorCount} alunos estão em Pré-leitor.`}
              {' '}
              <button className="flu-dash__link" type="button" onClick={() => onOpenTab('alunos')}>Ver alunos</button>
            </p>
          )}
        </section>

        <section className="card flu-teach__card">
          <h2 className="flu-teach__heading">Últimos Áudios Gravados (Aguardando Escuta)</h2>
          {dash.pending.length === 0 && <p className="flu-teach__empty">Nenhum áudio aguardando revisão.</p>}
          {dash.pending.length > 0 && (
            <ul className="flu-audio-list">
              {dash.pending.slice(0, 4).map((row) => (
                <li key={row.id} className="flu-audio-list__row">
                  <div className="flu-teach__main">
                    <strong className="flu-teach__name">{row.studentName}{row.className ? ` · ${row.className}` : ''}</strong>
                    <span className="flu-teach__meta">{row.title}</span>
                    <span className="flu-teach__meta">
                      {[row.pcpm ? `${formatNumber(row.pcpm)} PCPM` : '', row.tier ? tierLabel(row.tier) : ''].filter(Boolean).join(' · ')}
                    </span>
                  </div>
                  <FluencyAudioPlay sessionId={row.id} durationS={row.durationS} />
                  <Link className="pe-btn pe-btn--secondary" to={href(`/fluencia/sessoes/${row.id}`)}>Avaliar</Link>
                </li>
              ))}
            </ul>
          )}
          {dash.pending.length > 0 && (
            <button className="flu-dash__link" type="button" onClick={() => onOpenTab('revisar')}>
              Ver todos os {dash.pending.length} {dash.pending.length === 1 ? 'áudio pendente' : 'áudios pendentes'}
            </button>
          )}
        </section>
      </div>

      <div className="flu-dash__grid flu-dash__grid--recent">
        <section className="card flu-teach__card">
          <h2 className="flu-teach__heading">Atividades Recentes de Fluência</h2>
          {dash.recent.length === 0 && <p className="flu-teach__empty">Ainda não há leitura pedida.</p>}
          {dash.recent.length > 0 && (
            <div className="flu-table-wrap">
              <table className="flu-table">
                <thead>
                  <tr>
                    <th>Atividade</th>
                    <th>Status</th>
                    <th>Participação</th>
                    <th>Média</th>
                    <th>Ações</th>
                  </tr>
                </thead>
                <tbody>
                  {dash.recent.map((row) => (
                    <tr key={row.key}>
                      <td>
                        <strong className="flu-teach__name">{row.title}</strong>
                        <span className="flu-teach__meta">{row.kindLabel}</span>
                      </td>
                      <td><StatusChip status={row.status} label={row.statusLabel} /></td>
                      <td>{row.submitted}/{row.asked} ({formatShare(row.participationPct)})</td>
                      <td>{row.kind === 'text' && row.avgPcpm ? `${formatNumber(row.avgPcpm)} PCPM` : '—'}</td>
                      <td>
                        <div className="flu-ativ__actions">
                          <Link className="pe-btn pe-btn--secondary" to={activityResultHref(href, row, classId)}>
                            {row.status === 'concluida' ? 'Ver Resultados' : 'Ver Detalhes'}
                          </Link>
                          {row.openId && row.status !== 'aguardando' && (
                            <Link className="pe-btn pe-btn--secondary" to={activityResultHref(href, row, classId, true)}>Ouvir Áudios</Link>
                          )}
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>

        <section className="card flu-teach__card">
          <h2 className="flu-teach__heading">Distribuição de Precisão e Ritmo</h2>
          {dash.evaluated === 0 && <p className="flu-teach__empty">Os indicadores aparecem com as leituras enviadas.</p>}
          {dash.evaluated > 0 && (
            <div className="flu-dash__split">
              <div
                className="flu-dash__donut"
                style={{ '--share': Math.max(0, Math.min(100, Number(dash.avgAccuracy) || 0)) }}
                role="img"
                aria-label={`Precisão média ${formatPct(dash.avgAccuracy)}`}
              />
              <dl className="flu-dash__rates">
                <div>
                  <dt>Precisão da Leitura</dt>
                  <dd>{formatPct(dash.avgAccuracy)}</dd>
                  <p>{METRIC_HINT.accuracy}</p>
                </div>
                <div>
                  <dt>Velocidade Média</dt>
                  <dd>{formatNumber(dash.avgPcpm)} PCPM</dd>
                  <p>{METRIC_HINT.pcpm}</p>
                </div>
                <div>
                  <dt>Expressividade / Entonação</dt>
                  <dd>{dash.avgProsody ? formatNumber(dash.avgProsody) : '—'}</dd>
                  <p>Nível médio de 1 a 4</p>
                </div>
              </dl>
            </div>
          )}
        </section>
      </div>
    </div>
  )
}

function studentInitials(name) {
  return String(name || '')
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0])
    .join('')
    .toUpperCase()
}

function TeacherStudents({ board, query, tier, status, onQuery, onTier, onStatus, href, filterClass, pager, loading }) {
  return (
    <div className="flu-alunos">
      <div className="flu-ativ__head">
        <div>
          <h2 className="flu-ativ__title">Alunos — Fluência Leitora</h2>
          <p className="flu-ativ__subtitle">Acompanhe a evolução individual, participação e níveis de leitura da turma.</p>
        </div>
        <div className="flu-ativ__tools">
          <input
            className="flu-ativ__search"
            type="search"
            value={query}
            onChange={(e) => onQuery(e.target.value)}
            placeholder="Buscar aluno..."
            aria-label="Buscar aluno"
          />
          <FilterSelect
            label="Nível: Todos"
            value={tier}
            onChange={onTier}
            options={Object.entries(TIER_LABEL).map(([value, label]) => ({ value, label }))}
          />
          <FilterSelect
            label="Status: Todos"
            value={status}
            onChange={onStatus}
            options={[
              { value: 'revisar', label: 'Para revisar' },
              { value: 'aguardando', label: 'Aguardando leitura' },
              { value: 'faixa', label: 'Com faixa' },
              { value: 'sem_faixa', label: 'Ainda sem faixa' },
            ]}
          />
        </div>
      </div>
      {!filterClass && <p className="flu-teach__empty">Escolha a turma para ver os alunos.</p>}
      {filterClass && loading && <p className="flu-teach__hint">Carregando os alunos…</p>}
      {filterClass && !loading && (
        <>
          <div className="flu-dash__kpis">
            <article className="card flu-dash__kpi">
              <p className="flu-dash__kpi-label">Total de Alunos</p>
              <p className="flu-dash__kpi-value">{board.total}</p>
              <p className="flu-teach__hint">{board.className || 'Turma escolhida'}</p>
            </article>
            <article className="card flu-dash__kpi">
              <p className="flu-dash__kpi-label">Participação Média</p>
              <p className="flu-dash__kpi-value">{formatShare(board.participationPct)}</p>
              <p className="flu-teach__hint">Alunos que já enviaram leitura</p>
            </article>
            <article className="card flu-dash__kpi">
              <p className="flu-dash__kpi-label">PCPM Médio da Turma</p>
              <p className="flu-dash__kpi-value">{formatNumber(board.avgPcpm)} PCPM</p>
              <p className="flu-teach__hint">{METRIC_HINT.pcpm}</p>
            </article>
            <article className="card flu-dash__kpi">
              <p className="flu-dash__kpi-label">Atenção Prioritária</p>
              <p className="flu-dash__kpi-value">{board.priorityCount} {board.priorityCount === 1 ? 'aluno' : 'alunos'}</p>
              <p className="flu-teach__hint">Em Pré-leitor</p>
            </article>
          </div>
          {board.items.length === 0 && (
            <p className="flu-teach__empty">
              {query || tier || status ? 'Nenhum aluno com esses filtros.' : 'Esta turma ainda não tem aluno.'}
            </p>
          )}
          {board.items.length > 0 && (
            <>
              <div className="flu-table-wrap flu-alunos__table">
                <table className="flu-table">
                  <thead>
                    <tr>
                      <th>Aluno</th>
                      <th>Nível</th>
                      <th>PCPM Médio</th>
                      <th>Precisão</th>
                      <th>Atividades Enviadas</th>
                      <th>Último Áudio</th>
                      <th>Ações</th>
                    </tr>
                  </thead>
                  <tbody>
                    {pager.items.map((row) => (
                      <tr key={row.id}>
                        <td>
                          <div className="flu-alunos__who">
                            <span className="flu-alunos__avatar" aria-hidden="true">{studentInitials(row.name)}</span>
                            <span>
                              <strong className="flu-teach__name">{row.name}</strong>
                              {row.registrationCode ? <span className="flu-teach__meta">Código {row.registrationCode}</span> : null}
                            </span>
                          </div>
                        </td>
                        <td>
                          <span className={`flu-status ${row.tier === 'pre_leitor' ? 'flu-status--revisar' : row.tier ? 'flu-status--concluida' : 'flu-status--neutro'}`}>
                            {row.tierLabel}
                          </span>
                        </td>
                        <td>{row.avgPcpm ? `${formatNumber(row.avgPcpm)} PCPM` : '—'}</td>
                        <td>{row.avgAccuracy ? formatPct(row.avgAccuracy) : '—'}</td>
                        <td>
                          <div className="flu-ativ__progress">
                            <span>{row.submitted}/{row.asked} ({formatShare(row.participationPct)})</span>
                            <span className="flu-ativ__bar" aria-hidden="true">
                              <span className="flu-ativ__bar-fill" style={{ '--share': row.asked ? row.submitted / row.asked : 0 }} />
                            </span>
                          </div>
                        </td>
                        <td>
                          {row.lastAudio ? (
                            <>
                              <strong className="flu-teach__name">{row.lastAudio.title}</strong>
                              <span className="flu-teach__meta">{formatDate(row.lastAudio.createdAt)}</span>
                            </>
                          ) : '—'}
                        </td>
                        <td>
                          <div className="flu-ativ__actions">
                            <Link className="pe-btn pe-btn--secondary" to={href(`/fluencia/alunos/${row.id}?turma=${encodeURIComponent(filterClass)}`)}>Ver ficha</Link>
                            {row.lastAudio && (
                              <Link className="pe-btn pe-btn--secondary" to={href(`/fluencia/sessoes/${row.lastAudio.id}`)}>Ouvir Áudio</Link>
                            )}
                          </div>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              <ul className="flu-alunos__list">
                {pager.items.map((row) => (
                  <li key={row.id} className="flu-ativ__row">
                    <div className="flu-alunos__who">
                      <span className="flu-alunos__avatar" aria-hidden="true">{studentInitials(row.name)}</span>
                      <div className="flu-ativ__main">
                        <strong className="flu-teach__name">{row.name}</strong>
                        <span className="flu-teach__meta">
                          {[row.registrationCode ? `Código ${row.registrationCode}` : '', row.tierLabel].filter(Boolean).join(' · ')}
                        </span>
                      </div>
                    </div>
                    <span className="flu-teach__meta">
                      {[row.avgPcpm ? `${formatNumber(row.avgPcpm)} PCPM` : '', row.avgAccuracy ? formatPct(row.avgAccuracy) : '', `${row.submitted}/${row.asked}`].filter(Boolean).join(' · ')}
                    </span>
                    {row.lastAudio && <span className="flu-teach__meta">{row.lastAudio.title}</span>}
                    <div className="flu-teach__actions">
                      <Link className="pe-btn pe-btn--secondary" to={href(`/fluencia/alunos/${row.id}?turma=${encodeURIComponent(filterClass)}`)}>Ver ficha</Link>
                      {row.lastAudio && (
                        <Link className="pe-btn pe-btn--secondary" to={href(`/fluencia/sessoes/${row.lastAudio.id}`)}>Ouvir Áudio</Link>
                      )}
                    </div>
                  </li>
                ))}
              </ul>
              <Pagination pager={pager} noun={['aluno', 'alunos']} label="Paginação dos alunos" />
            </>
          )}
        </>
      )}
    </div>
  )
}

function TeacherLibrary({ texts, loading, canCurate, href }) {
  const publishedTexts = publishedMaterials(texts, 'text')
  const publishedLists = publishedMaterials(texts, 'words')
  return (
    <section className="card flu-teach__card">
      <div className="flu-ativ__head">
        <div>
          <h2 className="flu-ativ__title">Biblioteca de Textos</h2>
          <p className="flu-ativ__subtitle">Textos e listas de palavras publicados para pedir a leitura.</p>
        </div>
        {canCurate && <Link className="pe-btn pe-btn--secondary" to={href('/fluencia/textos')}>Curadoria de textos</Link>}
      </div>
      {loading && <p className="flu-teach__hint">Carregando os textos…</p>}
      {!loading && publishedTexts.length === 0 && publishedLists.length === 0 && (
        <p className="flu-teach__empty">Ainda não há texto publicado.</p>
      )}
      {publishedTexts.length > 0 && (
        <>
          <h3 className="flu-teach__subhead">Leitura de texto</h3>
          <ul className="flu-teach__list">
            {publishedTexts.map((item) => (
              <li key={item.id} className="flu-teach__row">
                <div className="flu-teach__main">
                  <strong className="flu-teach__name">{item.title}</strong>
                  <span className="flu-teach__meta">{item.grade ? `${item.grade}º ano` : ''}</span>
                </div>
              </li>
            ))}
          </ul>
        </>
      )}
      {publishedLists.length > 0 && (
        <>
          <h3 className="flu-teach__subhead">Lista de palavras</h3>
          <ul className="flu-teach__list">
            {publishedLists.map((item) => (
              <li key={item.id} className="flu-teach__row">
                <div className="flu-teach__main">
                  <strong className="flu-teach__name">{item.title}</strong>
                  <span className="flu-teach__meta">{item.grade ? `${item.grade}º ano` : ''}</span>
                </div>
              </li>
            ))}
          </ul>
        </>
      )}
    </section>
  )
}

const REPORT_VIEWS = [
  { id: 'visao', label: 'Visão Geral da Turma' },
  { id: 'alunos', label: 'Diagnóstico por Aluno' },
  { id: 'evolucao', label: 'Evolução de PCPM' },
  { id: 'erros', label: 'Erros Frequentes / Fonologia' },
]

const REPORT_PERIODS = [
  { value: '30d', label: 'Últimos 30 dias' },
  { value: '90d', label: 'Últimos 90 dias' },
  { value: 'ano', label: 'Ano letivo' },
  { value: 'tudo', label: 'Todas as leituras' },
]

const TIER_ORDER = Object.keys(TIER_LABEL)

function ReportChart({ series, label = 'PCPM médio da turma', detailed = false }) {
  const chart = progressChart(series, 'pcpm')
  const ticks = new Set(progressChartTickIndexes(chart.points.length))
  const summary = chart.points
    .map((point) => `${progressChartAxisLabel(point.created_at, chart.points)} ${formatNumber(point.value)} PCPM`)
    .join('; ')
  const line = chart.points.map((point) => `${point.x * 100},${(1 - point.y) * 100}`).join(' ')
  const firstX = (chart.points[0]?.x || 0) * 100
  const lastX = (chart.points[chart.points.length - 1]?.x || 0) * 100
  const yTicks = [1, 0.75, 0.5, 0.25, 0]
  const showAllValues = chart.points.length > 0 && chart.points.length <= 12
  if (chart.points.length === 0) {
    return <p className="flu-teach__empty">O gráfico aparece depois da primeira leitura de texto revisada.</p>
  }
  return (
    <figure className={`flu-ficha__chart flu-rel__chart${detailed ? ' flu-evo__chart' : ''}`}>
      <div className="flu-ficha__plot" role="img" aria-label={`${label}: ${summary}`}>
        <div className="flu-ficha__y" aria-hidden="true">
          {yTicks.map((tick) => (
            <span key={tick}>{tick === 0 ? '0' : formatNumber(chart.ceiling * tick)}</span>
          ))}
        </div>
        <div className="flu-ficha__frame">
          <div className="flu-ficha__canvas">
            <svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
              <line className="flu-ficha__axis" x1="0" y1="0" x2="0" y2="100" />
              <line className="flu-ficha__axis" x1="0" y1="100" x2="100" y2="100" />
              {yTicks.filter((tick) => tick > 0 && tick < 1).map((tick) => (
                <line key={tick} className="flu-evo__grid" x1="0" y1={(1 - tick) * 100} x2="100" y2={(1 - tick) * 100} />
              ))}
              {detailed && chart.points.length > 1 && (
                <polygon className="flu-evo__area" points={`${firstX},100 ${line} ${lastX},100`} />
              )}
              {chart.points.length > 1 && (
                <polyline className="flu-ficha__line" points={line} vectorEffect="non-scaling-stroke" />
              )}
            </svg>
            {chart.points.map((point, index) => {
              const labeled = ticks.has(index) || showAllValues
              if (!labeled) {
                return (
                  <span
                    key={point.id}
                    className="flu-ficha__mark"
                    style={{ '--x': point.x, '--y': point.y }}
                  />
                )
              }
              return (
                <span
                  key={point.id}
                  className="flu-ficha__mark"
                  style={{ '--x': point.x, '--y': point.y }}
                >
                  <span className={`flu-evo__point${index === 0 ? ' flu-evo__point--start' : ''}${index === chart.points.length - 1 ? ' flu-evo__point--end' : ''}${point.y > 0.82 ? ' flu-evo__point--below' : ''}${showAllValues && !ticks.has(index) ? ' flu-rel__point--more' : ''}`}>
                    {formatNumber(point.value)}
                  </span>
                </span>
              )
            })}
          </div>
          <div className="flu-ficha__x" aria-hidden="true">
            {chart.points.map((point, index) => (
              ticks.has(index) ? (
                <span
                  key={point.id}
                  className={index === 0 ? 'flu-ficha__x-start' : index === chart.points.length - 1 ? 'flu-ficha__x-end' : ''}
                  style={{ '--x': point.x }}
                >
                  {progressChartAxisLabel(point.created_at, chart.points)}
                </span>
              ) : null
            ))}
          </div>
        </div>
      </div>
      <figcaption className="flu-ficha__caption">{METRIC_HINT.pcpm}</figcaption>
    </figure>
  )
}

function ReportGroupChart({ series }) {
  const points = series || []
  const peak = points.reduce((max, point) => {
    const counts = Object.values(point.counts || {})
    return Math.max(max, ...counts, 0)
  }, 0)
  const ceiling = Math.max(peak, 1)
  const ticks = new Set(progressChartTickIndexes(points.length))
  if (points.length === 0) {
    return <p className="flu-teach__empty">O gráfico aparece depois da primeira leitura revisada.</p>
  }
  const xOf = (index) => (points.length <= 1 ? 0.5 : index / (points.length - 1))
  const yOf = (count) => (ceiling <= 0 ? 0 : Number(count || 0) / ceiling)
  return (
    <figure className="flu-ficha__chart">
      <div className="flu-ficha__plot" role="img" aria-label="Alunos em cada faixa ao longo do período">
        <div className="flu-ficha__y" aria-hidden="true">
          <span>{ceiling}</span>
          <span>0</span>
        </div>
        <div className="flu-ficha__frame">
          <div className="flu-ficha__canvas">
            <svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
              <line className="flu-ficha__axis" x1="0" y1="0" x2="0" y2="100" />
              <line className="flu-ficha__axis" x1="0" y1="100" x2="100" y2="100" />
              {TIER_ORDER.map((tier) => {
                const line = points.map((point, index) => `${xOf(index) * 100},${(1 - yOf(point.counts?.[tier])) * 100}`).join(' ')
                return points.length > 1 ? (
                  <polyline key={tier} className={`flu-evo__line flu-evo__line--${tier}`} points={line} vectorEffect="non-scaling-stroke" />
                ) : null
              })}
            </svg>
            {points.map((point, index) => (
              TIER_ORDER.map((tier) => (
                <span
                  key={`${point.id}-${tier}`}
                  className={`flu-ficha__mark flu-evo__mark flu-evo__mark--${tier}`}
                  style={{ '--x': xOf(index), '--y': yOf(point.counts?.[tier]) }}
                />
              ))
            ))}
          </div>
          <div className="flu-ficha__x" aria-hidden="true">
            {points.map((point, index) => (
              ticks.has(index) ? (
                <span
                  key={point.id}
                  className={index === 0 ? 'flu-ficha__x-start' : index === points.length - 1 ? 'flu-ficha__x-end' : ''}
                  style={{ '--x': xOf(index) }}
                >
                  {progressChartAxisLabel(point.created_at, points)}
                </span>
              ) : null
            ))}
          </div>
        </div>
      </div>
      <ul className="flu-dash__legend">
        {TIER_ORDER.map((tier) => (
          <li key={tier}>
            <span className={`flu-dash__swatch flu-dash__swatch--${tier}`} aria-hidden="true" />
            {tierLabel(tier)}
          </li>
        ))}
      </ul>
    </figure>
  )
}

function signedNumber(value) {
  const n = Number(value || 0)
  return `${n > 0 ? '+' : ''}${formatNumber(n)}`
}

function ReportShares({ title, shares, classified }) {
  return (
    <div className="flu-rel__diag">
      <p className="flu-teach__meta">{title}</p>
      {classified === 0 ? (
        <p className="flu-teach__empty">Ainda não há faixa consolidada.</p>
      ) : (
        <>
          <div className="flu-dash__stack" aria-hidden="true">
            {shares.filter((row) => row.count > 0).map((row) => (
              <span
                key={row.tier}
                className={`flu-dash__stack-part flu-dash__stack-part--${row.tier}`}
                style={{ '--share': row.count / classified }}
              />
            ))}
          </div>
          <ul className="flu-dash__legend">
            {shares.map((row) => (
              <li key={row.tier}>
                <span className={`flu-dash__swatch flu-dash__swatch--${row.tier}`} aria-hidden="true" />
                {formatShare(row.pct)} {row.label}
              </li>
            ))}
          </ul>
        </>
      )}
    </div>
  )
}

function DiagnosisRing({ label, value, hint, share }) {
  return (
    <div className="flu-diag__metric">
      <div className="flu-diag__ring" aria-hidden="true">
        <span
          className="flu-diag__ring-fill"
          style={share == null ? undefined : { '--share': Math.max(0, Math.min(100, share)) }}
        />
        <strong>{value}</strong>
      </div>
      <p className="flu-diag__metric-label">{label}</p>
      <p className="flu-teach__hint">{hint}</p>
    </div>
  )
}

function TeacherReports({ report, view, period, onView, onPeriod, href, filterClass, className, loading, sessions, students, studentId, onStudent, onOpenTab }) {
  const initialCount = Object.values(report.initial || {}).reduce((sum, count) => sum + count, 0)
  const currentCount = report.classified || 0
  const delta = report.pcpmDelta
  const selected = (students || []).find((student) => (student.id || student.student_id) === studentId) || (students || [])[0]
  const diagnosis = teacherStudentDiagnosis(sessions, selected, { classId: filterClass, period })
  return (
    <div className="flu-rel">
      <div className="flu-ativ__head">
        <div>
          <h2 className="flu-ativ__title">Relatórios de Fluência Leitora</h2>
          <p className="flu-ativ__subtitle">
            {view === 'alunos'
              ? 'Diagnóstico individual por aluno · leitura, velocidade, precisão e prosódia'
              : view === 'evolucao'
                ? 'Evolução de PCPM (Palavras corretas por minuto) · Acompanhamento longitudinal da velocidade e precisão leitora da turma'
                : view === 'erros'
                  ? 'Erros Frequentes e Análise Fonológica · Diagnóstico de dificuldades recorrentes na decodificação e leitura da turma'
                  : 'Análise de evolução, diagnóstico de leitura e desempenho pedagógico da turma e alunos'}
          </p>
        </div>
        <div className="flu-ativ__tools flu-rel__tools">
          <FilterSelect
            label="Período"
            value={period}
            onChange={(next) => onPeriod(next || 'tudo')}
            options={REPORT_PERIODS}
          />
          <button className="pe-btn pe-btn--secondary" type="button" onClick={() => window.print()}>Imprimir / PDF</button>
        </div>
      </div>
      <Tabs tabs={REPORT_VIEWS} active={view} onChange={onView} idPrefix="flu-rel" label="Recortes do relatório" panels={false} />
      {!filterClass && <p className="flu-teach__empty">Escolha a turma para ver o relatório.</p>}
      {filterClass && loading && <p className="flu-teach__hint">Carregando o relatório…</p>}
      {filterClass && !loading && view === 'visao' && (
        <div className="flu-rel__grid">
          <section className="card flu-teach__card">
            <h3 className="flu-teach__heading">Evolução do PCPM médio da turma</h3>
            <p className="flu-teach__hint">
              Média atual: {formatNumber(report.avgPcpm)} PCPM
              {delta == null ? '' : ` · ${delta > 0 ? '+' : ''}${formatNumber(delta)} PCPM desde o início do período`}
            </p>
            <ReportChart series={report.series} />
          </section>
          <section className="card flu-teach__card">
            <h3 className="flu-teach__heading">Habilidades medidas na leitura</h3>
            <ul className="flu-rel__skills">
              {report.skills.map((row) => (
                <li key={row.key} className="flu-rel__skill">
                  <span>{row.label}</span>
                  {row.share == null ? <span /> : (
                    <span className="flu-ativ__bar" aria-hidden="true">
                      <span className="flu-ativ__bar-fill" style={{ '--share': Math.max(0, Math.min(1, row.share)) }} />
                    </span>
                  )}
                  <strong>
                    {row.key === 'accuracy' ? formatPct(row.value) : row.key === 'prosody' ? (row.value ? formatNumber(row.value) : '—') : `${formatNumber(row.value)} PCPM`}
                  </strong>
                </li>
              ))}
            </ul>
            <p className="flu-teach__hint">{METRIC_HINT.accuracy}. Prosódia de 1 a 4. {METRIC_HINT.pcpm}.</p>
          </section>
          <section className="card flu-teach__card">
            <h3 className="flu-teach__heading">Diagnóstico comparativo de fluência</h3>
            <ReportShares title="Diagnóstico inicial" shares={report.initialShares} classified={initialCount} />
            <ReportShares title="Avaliação atual" shares={report.currentShares} classified={currentCount} />
            {initialCount > 0 && currentCount > 0 && (
              <p className="flu-teach__hint">
                {report.preLeitorDelta === 0
                  ? `O número de alunos em Pré-leitor ficou em ${report.current.pre_leitor}.`
                  : `O número de alunos em Pré-leitor passou de ${report.initial.pre_leitor} para ${report.current.pre_leitor}.`}
              </p>
            )}
          </section>
          <section className="card flu-teach__card">
            <h3 className="flu-teach__heading">Atenção prioritária</h3>
            <p className="flu-teach__hint">
              {report.priority.length} {report.priority.length === 1 ? 'aluno' : 'alunos'} em Pré-leitor
            </p>
            {report.priority.length === 0 && <p className="flu-teach__empty">Nenhum aluno está em Pré-leitor neste período.</p>}
            {report.priority.length > 0 && (
              <ul className="flu-teach__list">
                {report.priority.map((row) => (
                  <li key={row.id} className="flu-teach__row">
                    <div className="flu-teach__main">
                      <strong className="flu-teach__name">{row.name}</strong>
                      <span className="flu-teach__meta">{formatNumber(row.pcpm)} PCPM · {row.tierLabel}</span>
                    </div>
                    <Link className="pe-btn pe-btn--secondary" to={href(`/fluencia/alunos/${row.id}?turma=${encodeURIComponent(filterClass)}`)}>Ver ficha</Link>
                  </li>
                ))}
              </ul>
            )}
            {report.pendingReview > 0 && (
              <p className="flu-dash__alert">
                {report.pendingReview} {report.pendingReview === 1 ? 'leitura espera' : 'leituras esperam'} a sua revisão.
              </p>
            )}
          </section>
        </div>
      )}
      {filterClass && !loading && view === 'alunos' && (
        <div className="flu-diag">
          {(students || []).length === 0 && <p className="flu-teach__empty">Esta turma ainda não tem aluno.</p>}
          {(students || []).length > 0 && (
            <>
              <section className="card flu-teach__card flu-diag__pick">
                <div className="flu-diag__who">
                  <p className="flu-teach__meta">Selecione o aluno</p>
                  <FilterSelect
                    label="Aluno"
                    value={diagnosis.id}
                    onChange={(next) => onStudent(next || diagnosis.id)}
                    options={(students || []).map((student) => ({
                      value: student.id || student.student_id,
                      label: `${student.name || 'Aluno'}${report.className ? ` · ${report.className}` : ''}`,
                    }))}
                  />
                </div>
                {diagnosis.last ? (
                  <p className={`flu-status ${diagnosis.last.tier === 'pre_leitor' ? 'flu-status--revisar' : diagnosis.last.tier ? 'flu-status--concluida' : 'flu-status--neutro'}`}>
                    {diagnosis.last.tierLabel}{diagnosis.last.kind === 'text' && diagnosis.last.pcpm ? ` · ${formatNumber(diagnosis.last.pcpm)} PCPM` : ''}
                  </p>
                ) : (
                  <p className="flu-status flu-status--neutro">Ainda sem faixa</p>
                )}
                <p className="flu-teach__hint flu-diag__recent">
                  {diagnosis.last
                    ? `Última avaliação: ${diagnosis.last.title} · ${formatDate(diagnosis.last.createdAt)}`
                    : 'Este aluno ainda não tem leitura revisada neste período.'}
                </p>
              </section>
              {diagnosis.last && (
                <>
                  <div className="flu-rel__grid">
                    <section className="card flu-teach__card">
                      <h3 className="flu-teach__heading">Desempenho na última avaliação</h3>
                      <div className="flu-diag__metrics">
                        <DiagnosisRing
                          label="Velocidade (PCPM)"
                          value={diagnosis.last.kind === 'text' ? formatNumber(diagnosis.last.pcpm) : '—'}
                          hint={METRIC_HINT.pcpm}
                          share={null}
                        />
                        <DiagnosisRing
                          label="Precisão de leitura"
                          value={formatPct(diagnosis.last.accuracy)}
                          hint={METRIC_HINT.accuracy}
                          share={diagnosis.last.accuracy}
                        />
                        <DiagnosisRing
                          label="Prosódia"
                          value={diagnosis.last.prosody ? String(diagnosis.last.prosody) : '—'}
                          hint={diagnosis.last.prosody ? prosodyLabel(diagnosis.last.prosody) : 'Sem nível'}
                          share={diagnosis.last.prosody ? (diagnosis.last.prosody / 4) * 100 : 0}
                        />
                      </div>
                    </section>
                    <section className="card flu-teach__card">
                      <h3 className="flu-teach__heading">Tipos de erro na última leitura</h3>
                      {diagnosis.last.tokens.length === 0 ? (
                        <p className="flu-teach__empty">Os trechos desta leitura não estão disponíveis.</p>
                      ) : (
                        <ul className="flu-diag__errors">
                          {diagnosis.errors.map((row) => (
                            <li key={row.key}>
                              <span>{row.label}</span>
                              <strong>{row.count} {row.count === 1 ? 'ocorrência' : 'ocorrências'}</strong>
                            </li>
                          ))}
                        </ul>
                      )}
                    </section>
                  </div>
                  <div className="flu-rel__grid">
                    <section className="card flu-teach__card">
                      <h3 className="flu-teach__heading">Análise da leitura do aluno</h3>
                      {diagnosis.last.hasAudio && <FluencyAudioPlay sessionId={diagnosis.last.id} durationS={diagnosis.last.durationS} />}
                      {diagnosis.last.tokens.length === 0 ? (
                        <p className="flu-teach__empty">A leitura marcada aparece depois da revisão.</p>
                      ) : (
                        <>
                          <p className="flu-diag__words">
                            {diagnosis.last.tokens.map((token, index) => (
                              <span key={`${token.index ?? index}-${token.expected || ''}`} className={`flu-token flu-token--${token.status || 'correct'}`}>
                                {tokenChipText(token)}
                              </span>
                            ))}
                          </p>
                          <ul className="flu-legend" aria-label="Legenda dos trechos">
                            {TOKEN_LEGEND.map((item) => (
                              <li key={item.status} className="flu-legend__item">
                                <span className={`flu-legend__swatch flu-token--${item.status}`} aria-hidden="true" />
                                {item.label}
                              </li>
                            ))}
                          </ul>
                        </>
                      )}
                      <div className="flu-teach__actions">
                        <Link className="pe-btn pe-btn--secondary" to={href(`/fluencia/sessoes/${diagnosis.last.id}`)}>Ver leitura</Link>
                        <Link className="pe-btn pe-btn--secondary" to={href(`/fluencia/alunos/${diagnosis.id}?turma=${encodeURIComponent(filterClass)}`)}>Ver ficha</Link>
                      </div>
                    </section>
                    <section className="card flu-teach__card">
                      <h3 className="flu-teach__heading">Histórico de evolução</h3>
                      <ReportChart series={diagnosis.series} label={`PCPM de ${diagnosis.name}`} />
                    </section>
                  </div>
                </>
              )}
            </>
          )}
        </div>
      )}
      {filterClass && !loading && view === 'evolucao' && (
        <div className="flu-evo">
          {report.consolidated === 0 ? (
            <p className="flu-teach__empty">Ainda não há leitura revisada neste período.</p>
          ) : (
            <>
              <div className="flu-dash__kpis">
                <article className="card flu-dash__kpi">
                  <p className="flu-dash__kpi-label">PCPM médio atual (turma)</p>
                  <p className="flu-dash__kpi-value">{formatNumber(report.avgPcpm)} PCPM</p>
                  <p className="flu-dash__kpi-note">
                    {report.pcpmDelta == null
                      ? METRIC_HINT.pcpm
                      : `${signedNumber(report.pcpmDelta)} PCPM desde o início do período`}
                  </p>
                </article>
                <article className="card flu-dash__kpi">
                  <p className="flu-dash__kpi-label">Maior evolução individual</p>
                  {report.bestGain ? (
                    <>
                      <p className="flu-dash__kpi-value">{report.bestGain.name} ({signedNumber(report.bestGain.delta)} PCPM)</p>
                      <p className="flu-dash__kpi-note">De {formatNumber(report.bestGain.from)} PCPM para {formatNumber(report.bestGain.to)} PCPM</p>
                    </>
                  ) : (
                    <>
                      <p className="flu-dash__kpi-value">Sem comparação</p>
                      <p className="flu-dash__kpi-note">Ainda não há aluno com duas leituras de texto neste período.</p>
                    </>
                  )}
                </article>
                <article className="card flu-dash__kpi">
                  <p className="flu-dash__kpi-label">Alunos que avançaram</p>
                  <p className="flu-dash__kpi-value">
                    {report.compared === 0 ? '—' : `${report.improved} de ${report.compared} ${report.compared === 1 ? 'aluno' : 'alunos'} (${formatShare((report.improved / report.compared) * 100)})`}
                  </p>
                  <p className="flu-dash__kpi-note">
                    {report.compared === 0
                      ? 'A comparação pede duas leituras de texto revisadas.'
                      : 'Subiram o PCPM no período'}
                  </p>
                </article>
                <article className="card flu-dash__kpi">
                  <p className="flu-dash__kpi-label">Leituras revisadas</p>
                  <p className="flu-dash__kpi-value">{report.consolidated} {report.consolidated === 1 ? 'leitura' : 'leituras'}</p>
                  <p className="flu-dash__kpi-note">No período escolhido</p>
                </article>
              </div>
              <div className="flu-rel__grid flu-evo__main">
                <section className="card flu-teach__card">
                  <h3 className="flu-teach__heading">Curva de evolução do PCPM médio</h3>
                  <ReportChart series={report.series} detailed />
                </section>
                <section className="card flu-teach__card">
                  <h3 className="flu-teach__heading">Destaques de evolução (Maiores avanços)</h3>
                  {report.advances.filter((row) => row.delta != null).length === 0 ? (
                    <p className="flu-teach__empty">Os avanços aparecem quando o aluno tem duas leituras de texto revisadas.</p>
                  ) : (
                    <ul className="flu-evo__list">
                      {report.advances.filter((row) => row.delta != null).slice(0, 4).map((row) => (
                        <li key={row.id} className="flu-evo__advance">
                          <strong className="flu-teach__name">{row.name}{className ? ` · ${className}` : ''}</strong>
                          <span className="flu-teach__meta">{formatNumber(row.from)} → {formatNumber(row.to)}</span>
                          <span className={`flu-evo__delta ${row.delta > 0 ? 'flu-evo__delta--up' : ''}`}>{signedNumber(row.delta)} PCPM</span>
                          <span className={`flu-status ${row.tier === 'pre_leitor' ? 'flu-status--revisar' : row.tier ? 'flu-status--concluida' : 'flu-status--neutro'}`}>{row.tierLabel}</span>
                        </li>
                      ))}
                    </ul>
                  )}
                  <button className="flu-evo__more" type="button" onClick={() => onOpenTab('alunos')}>Ver histórico de todos os alunos</button>
                </section>
              </div>
              <div className="flu-rel__grid flu-evo__bottom">
                <section className="card flu-teach__card">
                  <h3 className="flu-teach__heading">Evolução por faixa de leitura</h3>
                  <div className="flu-evo__group">
                    <ReportGroupChart series={report.tierSeries} />
                    {report.tierSeries.length > 0 && (
                      <div className="flu-evo__snaps">
                        {(report.tierSeries.length === 1 ? [report.tierSeries[0]] : [report.tierSeries[0], report.tierSeries[report.tierSeries.length - 1]]).map((point, index) => (
                          <div key={`${point.id}-${index}`} className="flu-evo__snap">
                            <p className="flu-evo__snap-label">{index === 0 ? 'Primeira leitura' : 'Última leitura'}</p>
                            {TIER_ORDER.map((tier) => (
                              <p key={tier}>
                                <span>{tierLabel(tier)}</span>
                                <strong>{point.counts[tier] || 0}</strong>
                              </p>
                            ))}
                          </div>
                        ))}
                      </div>
                    )}
                  </div>
                </section>
                <section className="card flu-teach__card">
                  <h3 className="flu-teach__heading">Velocidade e precisão de leitura</h3>
                  <p className="flu-teach__hint">Precisão média atual: {formatPct(report.avgAccuracy)}</p>
                  <p className="flu-teach__hint">Velocidade média: {formatNumber(report.avgPcpm)} PCPM</p>
                  <p className="flu-teach__hint">
                    {report.pcpmDelta == null || report.accuracyDelta == null
                      ? 'A comparação aparece depois de duas leituras de texto revisadas no período.'
                      : `No período, o PCPM médio ${report.pcpmDelta >= 0 ? 'subiu' : 'caiu'} ${formatNumber(Math.abs(report.pcpmDelta))} e a precisão ${report.accuracyDelta >= 0 ? 'subiu' : 'caiu'} ${formatNumber(Math.abs(report.accuracyDelta))} pontos.`}
                  </p>
                </section>
              </div>
            </>
          )}
        </div>
      )}
      {filterClass && !loading && view === 'erros' && (
        <div className="flu-err">
          {report.consolidated === 0 && <p className="flu-teach__empty">Ainda não há leitura revisada neste período.</p>}
          {report.consolidated > 0 && !report.tokensAvailable && (
            <p className="flu-teach__empty">Os trechos destas leituras não estão disponíveis.</p>
          )}
          {report.consolidated > 0 && report.tokensAvailable && (
            <>
              <div className="flu-dash__kpis">
                <article className="card flu-dash__kpi">
                  <p className="flu-dash__kpi-label">Tipo de erro dominante</p>
                  <p className="flu-dash__kpi-value">{report.dominantError ? report.dominantError.label : 'Sem erro marcado'}</p>
                  <p className="flu-dash__kpi-note">
                    {report.dominantError
                      ? `${formatShare(report.dominantError.share * 100)} das ocorrências registradas`
                      : 'As leituras revisadas não têm trecho com erro.'}
                  </p>
                </article>
                <article className="card flu-dash__kpi">
                  <p className="flu-dash__kpi-label">Taxa de precisão da turma</p>
                  <p className="flu-dash__kpi-value">{formatPct(report.avgAccuracy)} Correção</p>
                  <p className="flu-dash__kpi-note">Média de {formatPct(Math.max(0, 100 - Number(report.avgAccuracy || 0)))} de desvios</p>
                </article>
                <article className="card flu-dash__kpi">
                  <p className="flu-dash__kpi-label">Ocorrência por leitura</p>
                  <p className="flu-dash__kpi-value">Média: {formatNumber(report.avgErrors)} {report.avgErrors === 1 ? 'erro' : 'erros'}</p>
                  <p className="flu-dash__kpi-note">Por leitura neste período</p>
                </article>
                <article className="card flu-dash__kpi">
                  <p className="flu-dash__kpi-label">Palavras mais desafiadoras</p>
                  <p className="flu-dash__kpi-value">{report.criticalWords} {report.criticalWords === 1 ? 'palavra' : 'palavras'}</p>
                  <p className="flu-dash__kpi-note">Com ao menos um erro neste período</p>
                </article>
              </div>
              <div className="flu-rel__grid">
                <section className="card flu-teach__card">
                  <h3 className="flu-teach__heading">Distribuição dos principais erros de leitura (Total da Turma)</h3>
                  {report.errorOccurrences === 0 ? (
                    <p className="flu-teach__empty">Nenhum erro foi marcado nas leituras revisadas.</p>
                  ) : (
                    <ul className="flu-err__bars">
                      {report.distribution.map((row) => (
                        <li key={row.key} className="flu-err__bar">
                          <span>{row.label}</span>
                          <span className="flu-ativ__bar flu-err__track" aria-hidden="true">
                            <span className={`flu-ativ__bar-fill flu-err__fill flu-err__fill--${row.key}`} style={{ '--share': row.share }} />
                          </span>
                          <strong className="flu-err__count">({row.count} {row.count === 1 ? 'ocorrência' : 'ocorrências'})</strong>
                          <span className={`flu-err__pct flu-err__pct--${row.key}`}>{formatShare(row.share * 100)}</span>
                        </li>
                      ))}
                    </ul>
                  )}
                </section>
                <section className="card flu-teach__card">
                  <h3 className="flu-teach__heading">Trocas recorrentes</h3>
                  {report.substitutions.length === 0 ? (
                    <p className="flu-teach__empty">Nenhuma troca de palavra foi marcada neste período.</p>
                  ) : (
                    <ul className="flu-err__swaps" tabIndex={0} aria-label="Trocas recorrentes">
                      {report.substitutions.map((row) => (
                        <li key={row.label}>
                          <span>{row.label}</span>
                          <strong>{row.count} {row.count === 1 ? 'ocorrência' : 'ocorrências'}</strong>
                        </li>
                      ))}
                    </ul>
                  )}
                </section>
              </div>
              <section className="card flu-teach__card">
                <h3 className="flu-teach__heading">Palavras com maior índice de erros (Textos avaliados)</h3>
                {report.challengingWords.length === 0 ? (
                  <p className="flu-teach__empty">Nenhuma palavra teve erro nas leituras revisadas.</p>
                ) : (
                  <>
                    <div className="flu-table-wrap flu-alunos__table flu-err__words" tabIndex={0} aria-label="Palavras com maior índice de erros">
                      <table className="flu-table">
                        <thead>
                          <tr>
                            <th>Palavra</th>
                            <th>Erro comum</th>
                            <th>Alunos afetados</th>
                            <th>Ocorrências</th>
                          </tr>
                        </thead>
                        <tbody>
                          {report.challengingWords.map((row) => (
                            <tr key={row.word}>
                              <td><strong className="flu-teach__name flu-err__word">{row.word}</strong></td>
                              <td>{row.common}</td>
                              <td>{row.students} {row.students === 1 ? 'aluno' : 'alunos'}</td>
                              <td>{row.errors}</td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                    <ul className="flu-alunos__list flu-err__word-list" tabIndex={0} aria-label="Palavras com maior índice de erros">
                      {report.challengingWords.map((row) => (
                        <li key={row.word} className="flu-ativ__row">
                          <div className="flu-ativ__main">
                            <strong className="flu-teach__name flu-err__word">{row.word}</strong>
                            <span className="flu-teach__meta">{row.common}</span>
                          </div>
                          <span className="flu-teach__meta">{row.students} {row.students === 1 ? 'aluno' : 'alunos'} · {row.errors} {row.errors === 1 ? 'ocorrência' : 'ocorrências'}</span>
                        </li>
                      ))}
                    </ul>
                  </>
                )}
              </section>
            </>
          )}
        </div>
      )}
    </div>
  )
}

function rosterItems(data) {
  return data?.items || data || []
}

function TeacherCreate({
  material, onMaterial, textSource, onTextSource, wordSource, onWordSource,
  query, onQuery, gradeFilter, onGradeFilter, items, visible, selected, onSelect,
  typedText, onTypedText, typedWords, onTypedWords, generatedTitle, showFull, onShowFull,
  classId, onClass, classItems, rosterLoading, rosterStudents, studentIds, onToggleStudent,
  extendedTime, onExtendedTime, showTimer, onShowTimer, startsAt, onStartsAt, dueAt, onDueAt,
  generating, busy, textsLoading, onGenerate, onCancel, onSubmit,
  classGrade,
}) {
  const [editingDraft, setEditingDraft] = useState(false)
  const publishedMode = material === 'words' ? wordSource === 'published' : textSource === 'published'
  const typedValue = material === 'words' ? typedWords : typedText
  const grades = [...new Set(items.map((item) => item.grade).filter(Boolean))].sort((a, b) => a - b)
  const draftWords = material === 'words' ? parseWordList(typedValue).length : typedValue.trim().split(/\s+/).filter(Boolean).length
  const showDraftCard = !publishedMode && typedValue.trim() && !editingDraft

  function choosePublished() {
    setEditingDraft(false)
    if (material === 'words') onWordSource('published')
    else onTextSource('published')
  }

  function chooseTyped() {
    if (material === 'words') onWordSource('typed')
    else onTextSource('typed')
    setEditingDraft(true)
  }

  return (
    <form className="flu-create" onSubmit={onSubmit}>
      <div className="flu-create__head">
        <div>
          <h1 className="flu-create__title">Criar Atividade de Fluência Leitora</h1>
          <p className="flu-create__crumb">Atividades › Criar Nova Atividade</p>
        </div>
        <button className="pe-btn pe-btn--secondary flu-create__back" type="button" onClick={onCancel}>← Voltar para Atividades</button>
      </div>

      <div className="flu-create__layout">
        <div className="flu-create__main">
          <section className="card flu-create__card">
            <h2 className="flu-create__heading">Tipo de Atividade</h2>
            <div className="flu-create__types" role="group" aria-label="Tipo de atividade">
              <button
                className={`flu-create__type${material === 'text' ? ' is-on' : ''}`}
                type="button"
                onClick={() => onMaterial('text')}
              >
                <span className="flu-create__type-icon"><IconBookText /></span>
                <span className="flu-create__type-copy">
                  <strong>Leitura de Texto</strong>
                  <span>Avaliação de fluência em prosa, com cronômetro de 60s.</span>
                </span>
                <span className="flu-create__type-check" aria-hidden="true" />
              </button>
              <button
                className={`flu-create__type${material === 'words' ? ' is-on' : ''}`}
                type="button"
                onClick={() => onMaterial('words')}
              >
                <span className="flu-create__type-icon"><IconViewList /></span>
                <span className="flu-create__type-copy">
                  <strong>Leitura de Palavras</strong>
                  <span>Lista de vocábulos isolados para teste de decodificação.</span>
                </span>
                <span className="flu-create__type-check" aria-hidden="true" />
              </button>
            </div>
          </section>

          <section className="card flu-create__card">
            <div className="flu-create__section-head">
              <h2 className="flu-create__heading">{material === 'words' ? 'Seleção da Lista para Leitura' : 'Seleção do Texto para Leitura'}</h2>
              <button className="pe-btn pe-btn--secondary" type="button" onClick={() => { setEditingDraft(false); onGenerate() }} disabled={generating || busy}>
                <IconSparkles />
                {generating ? 'Gerando…' : 'Gerar com IA'}
              </button>
            </div>

            <div className="flu-create__filters">
              <label className="flu-create__search">
                <IconSearch />
                <input
                  className="module-input"
                  value={query}
                  onChange={(e) => {
                    onQuery(e.target.value)
                    if (!publishedMode) choosePublished()
                  }}
                  placeholder={material === 'words' ? 'Buscar lista no banco didax…' : 'Buscar texto no banco didax…'}
                  aria-label={material === 'words' ? 'Buscar lista no banco' : 'Buscar texto no banco'}
                />
              </label>
              <select
                className="module-select"
                value={gradeFilter}
                onChange={(e) => {
                  onGradeFilter(e.target.value)
                  if (!publishedMode) choosePublished()
                }}
                aria-label="Ano"
              >
                <option value="">Ano: todos</option>
                {grades.map((grade) => (
                  <option key={grade} value={grade}>{grade}º ano</option>
                ))}
              </select>
            </div>

            {publishedMode && (
              <>
                {textsLoading && <p className="flu-teach__hint">Carregando o banco…</p>}
                {!textsLoading && items.length === 0 && (
                  <p className="flu-teach__empty">{material === 'words' ? 'Ainda não há lista publicada. Gere com IA ou digite a lista.' : 'Ainda não há texto publicado. Gere com IA ou digite o texto.'}</p>
                )}
                {!textsLoading && items.length > 0 && visible.length === 0 && (
                  <p className="flu-teach__empty">Nenhum material encontrado com essa busca.</p>
                )}
                {!selected && visible.length > 0 && (
                  <ul className="flu-create__bank">
                    {visible.map((item) => (
                      <li key={item.id}>
                        <button className="flu-create__choice" type="button" onClick={() => onSelect(item.id)}>
                          <strong>{item.title || (material === 'words' ? 'Lista de palavras' : 'Texto')}</strong>
                          <span>{[materialMeta(item), 'Tempo estimado: 60s'].filter(Boolean).join(' · ')}</span>
                        </button>
                      </li>
                    ))}
                  </ul>
                )}
                {selected && (
                  <article className="flu-create__picked">
                    <h3>{selected.title || (material === 'words' ? 'Lista de palavras' : 'Texto')}</h3>
                    <p className="flu-create__meta">{[materialMeta(selected), 'Tempo estimado: 60s'].filter(Boolean).join(' · ')}</p>
                    <p className="flu-create__excerpt">{showFull ? selected.body : materialExcerpt(selected.body)}</p>
                    <div className="flu-create__picked-actions">
                      <button className="pe-btn pe-btn--secondary" type="button" onClick={() => onShowFull(!showFull)}>
                        <IconEye />
                        {showFull ? 'Ocultar texto' : 'Ver Texto Completo'}
                      </button>
                      <button className="pe-btn pe-btn--secondary" type="button" onClick={() => onSelect('')}>
                        <IconPencil />
                        Alterar Texto
                      </button>
                    </div>
                  </article>
                )}
              </>
            )}

            {showDraftCard && (
              <article className="flu-create__picked">
                <h3>{generatedTitle || (material === 'words' ? 'Lista de palavras' : 'Texto')}</h3>
                <p className="flu-create__meta">
                  {[classGrade ? `${classGrade}º ano` : '', draftWords ? `${draftWords} palavras` : '', 'Tempo estimado: 60s'].filter(Boolean).join(' · ')}
                </p>
                <p className="flu-create__excerpt">{showFull ? typedValue : materialExcerpt(typedValue)}</p>
                <div className="flu-create__picked-actions">
                  <button className="pe-btn pe-btn--secondary" type="button" onClick={() => onShowFull(!showFull)}>
                    <IconEye />
                    {showFull ? 'Ocultar texto' : 'Ver Texto Completo'}
                  </button>
                  <button className="pe-btn pe-btn--secondary" type="button" onClick={() => setEditingDraft(true)}>
                    <IconPencil />
                    Alterar Texto
                  </button>
                </div>
              </article>
            )}

            {!publishedMode && !showDraftCard && (
              <Field label={generatedTitle || (material === 'words' ? 'Palavras para ler' : 'Texto')}>
                <textarea
                  className="module-textarea"
                  value={typedValue}
                  onChange={(e) => (material === 'words' ? onTypedWords(e.target.value) : onTypedText(e.target.value))}
                  placeholder={material === 'words' ? 'Uma palavra por linha, ou separadas por vírgula' : 'Digite o texto que o aluno vai ler'}
                  required
                />
              </Field>
            )}

            <div className="flu-create__sources">
              <button className="flu-create__link" type="button" onClick={publishedMode ? chooseTyped : choosePublished}>
                {publishedMode ? (material === 'words' ? 'Digitar lista' : 'Digitar texto') : 'Usar banco publicado'}
              </button>
            </div>
          </section>
        </div>

        <aside className="flu-create__side">
          <section className="card flu-create__card">
            <h2 className="flu-create__heading">Configurações de Leitura</h2>
            <div className="flu-create__setting">
              <div>
                <strong>Limitar tempo de gravação (60 segundos)</strong>
                <span>Padrão da leitura para calcular o PCPM.</span>
              </div>
              <span className="flu-create__switch is-on is-locked" aria-hidden="true" />
            </div>
            <label className="flu-create__setting">
              <div>
                <strong>Tempo estendido</strong>
                <span>O aluno tem mais tempo para concluir a leitura.</span>
              </div>
              <input type="checkbox" checked={extendedTime} onChange={(e) => onExtendedTime(e.target.checked)} />
              <span className={`flu-create__switch${extendedTime ? ' is-on' : ''}`} aria-hidden="true" />
            </label>
            <label className="flu-create__setting">
              <div>
                <strong>Mostrar cronômetro para o aluno</strong>
                <span>O aluno vê o tempo da leitura enquanto grava.</span>
              </div>
              <input type="checkbox" checked={showTimer} onChange={(e) => onShowTimer(e.target.checked)} />
              <span className={`flu-create__switch${showTimer ? ' is-on' : ''}`} aria-hidden="true" />
            </label>
          </section>

          <section className="card flu-create__card">
            <h2 className="flu-create__heading">Destinatários</h2>
            <Field label="Turma">
              <select className="module-select" value={classId} onChange={(e) => onClass(e.target.value)} required>
                <option value="">Escolha a turma</option>
                {classItems.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.id === classId && rosterStudents.length > 0 ? `${c.name} (${rosterStudents.length} ${rosterStudents.length === 1 ? 'aluno' : 'alunos'})` : c.name}
                  </option>
                ))}
              </select>
            </Field>
            <Field label="Alunos">
              {!classId && <p className="flu-teach__hint">Escolha a turma para ver os alunos.</p>}
              {rosterLoading && <p className="flu-teach__hint">Carregando os alunos…</p>}
              {classId && !rosterLoading && rosterStudents.length === 0 && (
                <p className="flu-teach__hint">Esta turma ainda não tem aluno.</p>
              )}
              {classId && !rosterLoading && rosterStudents.length > 0 && (
                <ul className="flu-teach__pick">
                  {rosterStudents.map((s) => {
                    const id = s.id || s.student_id
                    return (
                      <li key={id}>
                        <label className="flu-teach__check">
                          <input
                            type="checkbox"
                            checked={studentIds.includes(id)}
                            onChange={() => onToggleStudent(id)}
                          />
                          {s.name}
                        </label>
                      </li>
                    )
                  })}
                </ul>
              )}
            </Field>
            {classItems.length === 0 && <p className="flu-teach__hint">Você ainda não tem turma para pedir a leitura.</p>}
            <div className="flu-create__dates">
              <Field label="Data de início">
                <input className="module-input" type="datetime-local" value={startsAt} onChange={(e) => onStartsAt(e.target.value)} />
              </Field>
              <Field label="Prazo de entrega">
                <input className="module-input" type="datetime-local" value={dueAt} onChange={(e) => onDueAt(e.target.value)} />
              </Field>
            </div>
          </section>
        </aside>
      </div>

      <div className="flu-create__foot">
        <button className="pe-btn flu-create__cancel" type="button" onClick={onCancel}>Cancelar</button>
        <button className="pe-btn pe-btn--primary" type="submit" disabled={busy || generating}>Pedir leitura →</button>
      </div>
    </form>
  )
}

export default function FluencyTeacherPage() {
  const { href } = useRole()
  const { user } = useAuth()
  const [params, setParams] = useSearchParams()
  const texts = useAsync((signal) => fluency.listTexts(undefined, signal))
  const sessions = useAsync((signal) => fluency.listSessions(undefined, signal))
  const classes = useAsync((signal) => listClasses(signal))
  const [classId, setClassId] = useState('')
  const [studentIds, setStudentIds] = useState([])
  const [textId, setTextId] = useState('')
  const [material, setMaterial] = useState('text')
  const [wordSource, setWordSource] = useState('typed')
  const [textSource, setTextSource] = useState('published')
  const [typedText, setTypedText] = useState('')
  const [typedWords, setTypedWords] = useState('')
  const [materialQuery, setMaterialQuery] = useState('')
  const [materialGrade, setMaterialGrade] = useState('')
  const [showFullMaterial, setShowFullMaterial] = useState(false)
  const [generatedTitle, setGeneratedTitle] = useState('')
  const [generating, setGenerating] = useState(false)
  const [filterClass, setFilterClass] = useState(params.get('turma') || '')
  const [activityQuery, setActivityQuery] = useState('')
  const [activityKind, setActivityKind] = useState('')
  const [activityStatus, setActivityStatus] = useState('')
  const [studentQuery, setStudentQuery] = useState('')
  const [studentTier, setStudentTier] = useState('')
  const [studentStatus, setStudentStatus] = useState('')
  const [reportPeriod, setReportPeriod] = useState('ano')
  const [reportView, setReportView] = useState('visao')
  const [reportStudent, setReportStudent] = useState('')
  const [extendedTime, setExtendedTime] = useState(false)
  const [showTimer, setShowTimer] = useState(true)
  const [startsAt, setStartsAt] = useState(() => defaultReadingSchedule().startsAt)
  const [dueAt, setDueAt] = useState(() => defaultReadingSchedule().dueAt)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)
  const [names, setNames] = useState({})
  const [rosterStudentsAll, setRosterStudentsAll] = useState([])
  const rosterClassId = classId || ((params.get('aba') === 'alunos' || params.get('aba') === 'dashboard' || !params.get('aba')) ? filterClass : '')
  const roster = useAsync(async (signal) => {
    if (!rosterClassId) return { classId: '', items: [] }
    const data = await classRoster(rosterClassId, signal)
    return { classId: rosterClassId, items: rosterItems(data) }
  }, { deps: [rosterClassId] })

  const reloadSessions = sessions.reload
  useEffect(() => {
    const timer = setInterval(() => reloadSessions(), 3000)
    return () => clearInterval(timer)
  }, [reloadSessions])

  const classItems = useMemo(() => classes.data?.items || classes.data || [], [classes.data])
  const classMap = useMemo(
    () => Object.fromEntries(classItems.map((c) => [c.id, c.name])),
    [classItems],
  )

  useEffect(() => {
    const ids = [...new Set([
      ...classItems.map((c) => c.id),
      ...(sessions.data?.items || []).map((s) => s.class_id),
    ].filter(Boolean))]
    if (ids.length === 0) return undefined
    const controller = new AbortController()
    Promise.all(ids.map((id) => classRoster(id, controller.signal).catch(() => ({ items: [] }))))
      .then((rosters) => {
        const next = {}
        const students = []
        rosters.forEach((data, index) => {
          rosterItems(data).forEach((student) => {
            const id = student.id || student.student_id
            if (id && student.name) next[id] = student.name
            if (id) students.push({ ...student, class_id: ids[index] })
          })
        })
        setNames(next)
        setRosterStudentsAll(students)
      })
      .catch(() => {})
    return () => controller.abort()
  }, [classItems, sessions.data])

  const publishedLists = useMemo(
    () => publishedMaterials(texts.data?.items || [], 'words'),
    [texts.data],
  )
  const publishedTexts = useMemo(
    () => publishedMaterials(texts.data?.items || [], 'text'),
    [texts.data],
  )
  const publishedChoices = material === 'words' ? publishedLists : publishedTexts
  const visibleMaterials = useMemo(
    () => filterPublishedMaterials(publishedChoices, { query: materialQuery, grade: materialGrade }),
    [publishedChoices, materialQuery, materialGrade],
  )
  const selectedPublished = publishedChoices.find((item) => item.id === textId)
  const selectedClass = classItems.find((c) => c.id === classId)
  const rosterReady = Boolean(rosterClassId) && roster.data?.classId === rosterClassId
  const rosterLoading = Boolean(rosterClassId) && !rosterReady
  const rosterStudents = rosterReady ? rosterItems(roster.data) : []
  const chosenStudents = selectedStudents(studentIds)
  const typedList = parseWordList(typedWords)
  const readingText = typedReadingText(typedText)
  const canCurate = user?.role === 'administrador' || user?.role === 'diretor'
  const lookup = { names, classes: classMap, classId: filterClass }
  const sent = teacherReadingRows(sessions.data?.items || [], lookup)
  const doneRows = sent.filter((row) => row.state === 'consolidated' || row.state === 'audio_purged')
  const reviewRows = sent.filter((row) => row.state !== 'consolidated' && row.state !== 'audio_purged')
  const waiting = teacherWaitingRows(sessions.data?.items || [], lookup)
  const studentBoard = teacherStudentBoard(rosterStudents, sessions.data?.items || [], {
    classId: filterClass,
    className: classMap[filterClass] || '',
    query: studentQuery,
    tier: studentTier,
    status: studentStatus,
  })
  const studentPager = usePagination(studentBoard.items, [filterClass, studentQuery, studentTier, studentStatus].join('|'))
  const loading = (sessions.loading && !sessions.data) || (classes.loading && !classes.data)
  const loadError = sessions.error || classes.error
  const aba = params.get('aba')
  const current = EXTRA_VIEWS.includes(aba) || TABS.some((tab) => tab.id === aba) ? aba : 'dashboard'
  useEffect(() => {
    if (current === 'pedir' && !classId && filterClass) setClassId(filterClass)
  }, [current, classId, filterClass])
  const dashStudents = filterClass
    ? rosterStudentsAll.filter((student) => student.class_id === filterClass)
    : rosterStudentsAll
  const dash = teacherDashboard(sessions.data?.items || [], {
    students: dashStudents,
    names,
    classes: classMap,
    classId: filterClass,
  })
  const activities = teacherActivities(sessions.data?.items || [], {
    classes: classMap,
    classId: filterClass,
    query: activityQuery,
    status: activityStatus,
    kind: activityKind,
  })
  const activityPager = usePagination(activities.items, [filterClass, activityQuery, activityKind, activityStatus].join('|'))
  const report = teacherReports(sessions.data?.items || [], dashStudents, {
    classId: filterClass,
    className: classMap[filterClass] || '',
    names,
    period: reportPeriod,
  })
  const tabs = TABS

  function setTab(id) {
    const next = {}
    if (id !== 'dashboard') next.aba = id
    if (filterClass) next.turma = filterClass
    setParams(next, { replace: true })
  }

  function openCreate() {
    if (!classId && filterClass) setClassId(filterClass)
    const schedule = defaultReadingSchedule()
    setStartsAt(schedule.startsAt)
    setDueAt(schedule.dueAt)
    setTab('pedir')
  }

  async function generateMaterial() {
    const grade = fluencyGradeNumber(selectedClass?.grade)
    if (!grade) {
      setError('Escolha a turma do 1º ao 5º ano para gerar o material.')
      return
    }
    setGenerating(true)
    setError(null)
    try {
      const draft = await fluency.generateMaterial({ grade, kind: material })
      setGeneratedTitle(draft.title || '')
      setShowFullMaterial(false)
      if (material === 'words') {
        setWordSource('typed')
        setTypedWords((draft.words || []).join('\n') || draft.body || '')
      } else {
        setTextSource('typed')
        setTypedText(draft.body || '')
      }
      setTextId('')
    } catch (err) {
      setError(err.userMessage || err.message)
    } finally {
      setGenerating(false)
    }
  }

  function changeFilter(nextClass) {
    setFilterClass(nextClass)
    const next = {}
    if (current !== 'dashboard') next.aba = current
    if (nextClass) next.turma = nextClass
    setParams(next, { replace: true })
  }

  async function start(e) {
    e.preventDefault()
    if (chosenStudents.length === 0) {
      setError('Escolha ao menos um aluno.')
      return
    }
    const prazo = scheduleProblem(startsAt, dueAt)
    if (prazo) {
      setError(prazo)
      return
    }
    const payload = {
      class_id: classId,
      window_id: `janela_${new Date().getFullYear()}`,
      accessibility_flags: extendedTime ? ['extended_time'] : [],
      show_timer: showTimer,
    }
    const startsISO = localInputToISO(startsAt)
    const dueISO = localInputToISO(dueAt)
    if (startsISO) payload.starts_at = startsISO
    if (dueISO) payload.due_at = dueISO
    if (material === 'text' && textSource === 'published') {
      if (!selectedPublished) {
        setError('Escolha o texto que o aluno vai ler.')
        return
      }
      payload.assessment_type = 'text'
      payload.text_version_id = selectedPublished.current_version_id
      payload.grade = selectedPublished.grade
    } else if (material === 'text') {
      if (!readingText) {
        setError('Digite o texto que o aluno vai ler.')
        return
      }
      const grade = fluencyGradeNumber(selectedClass?.grade)
      if (!grade) {
        setError('A turma precisa ser do 1º ao 5º ano para a leitura.')
        return
      }
      payload.assessment_type = 'text'
      payload.text = readingText
      payload.grade = grade
    } else if (wordSource === 'published') {
      const list = publishedLists.find((t) => t.id === textId)
      if (!list) {
        setError('Escolha a lista que o aluno vai ler.')
        return
      }
      payload.text_version_id = list.current_version_id
      payload.grade = list.grade
      payload.assessment_type = 'words'
    } else {
      if (typedList.length === 0) {
        setError('Digite ao menos uma palavra para o aluno ler.')
        return
      }
      const grade = fluencyGradeNumber(selectedClass?.grade)
      if (!grade) {
        setError('A turma precisa ser do 1º ao 5º ano para a lista de palavras.')
        return
      }
      payload.assessment_type = 'words'
      payload.words = typedList
      payload.grade = grade
    }
    setBusy(true)
    setError(null)
    try {
      for (const studentRef of chosenStudents) {
        await fluency.createSession({ ...payload, student_ref: studentRef })
      }
      setStudentIds([])
      setTextId('')
      setTypedText('')
      setTypedWords('')
      setGeneratedTitle('')
      setShowTimer(true)
      const schedule = defaultReadingSchedule()
      setStartsAt(schedule.startsAt)
      setDueAt(schedule.dueAt)
      sessions.reload()
      setTab('atividades')
    } catch (err) {
      setError(err.userMessage || err.message)
      sessions.reload()
    } finally {
      setBusy(false)
    }
  }

  async function cancel(id) {
    setError(null)
    try {
      await fluency.cancelSession(id)
      sessions.reload()
    } catch (err) {
      setError(err.userMessage || err.message)
    }
  }

  async function reprocess(id) {
    setError(null)
    try {
      await fluency.reprocessSession(id)
      sessions.reload()
    } catch (err) {
      setError(err.userMessage || err.message)
    }
  }

  return (
    <div className="flu-teach">
      <header className="flu-mod">
        <Tabs
          tabs={tabs}
          active={TABS.some((tab) => tab.id === current) ? current : (current === 'pedir' ? 'atividades' : '')}
          onChange={setTab}
          idPrefix="flu"
          label="Fluência Leitora"
        />
        <div className="flu-mod__who">
          <FilterSelect
            label="Turma"
            value={filterClass}
            onChange={changeFilter}
            options={classItems.map((c) => ({ value: c.id, label: c.name }))}
          />
        </div>
      </header>

      {error && <Banner tone="error">{error}</Banner>}

      {(current === 'revisar' || current === 'aguardando') && (
        <p className="flu-teach__back">
          <button className="pe-btn pe-btn--secondary" type="button" onClick={() => setTab('atividades')}>← Voltar</button>
        </p>
      )}
      {current === 'revisar' && (
        <p className="page-head__subtitle">Revise a faixa que a IA sugeriu. A classificação final sai depois da sua revisão.</p>
      )}
      {current === 'aguardando' && (
        <p className="page-head__subtitle">Leituras pedidas que o aluno ainda não enviou.</p>
      )}

      {loading && <PanelLoading rows={4} label="Carregando as leituras" />}
      {!loading && loadError && (
        <PanelError error={loadError} onRetry={() => { sessions.reload(); classes.reload() }} />
      )}

      {!loading && !loadError && (
        current === 'pedir' ? (
          <TeacherCreate
            material={material}
            onMaterial={(next) => { setMaterial(next); setTextId(''); setMaterialQuery(''); setShowFullMaterial(false); setGeneratedTitle('') }}
            textSource={textSource}
            onTextSource={(next) => { setTextSource(next); setTextId(''); setShowFullMaterial(false) }}
            wordSource={wordSource}
            onWordSource={(next) => { setWordSource(next); setTextId(''); setShowFullMaterial(false) }}
            query={materialQuery}
            onQuery={setMaterialQuery}
            gradeFilter={materialGrade}
            onGradeFilter={setMaterialGrade}
            items={publishedChoices}
            visible={visibleMaterials}
            selected={selectedPublished}
            onSelect={(id) => { setTextId(id); setShowFullMaterial(false) }}
            typedText={typedText}
            onTypedText={setTypedText}
            typedWords={typedWords}
            onTypedWords={setTypedWords}
            generatedTitle={generatedTitle}
            showFull={showFullMaterial}
            onShowFull={setShowFullMaterial}
            classId={classId}
            onClass={(id) => { setClassId(id); setStudentIds([]) }}
            classItems={classItems}
            rosterLoading={rosterLoading}
            rosterStudents={rosterStudents}
            studentIds={studentIds}
            onToggleStudent={(id) => setStudentIds((currentIds) => toggleTarget(currentIds, id))}
            extendedTime={extendedTime}
            onExtendedTime={setExtendedTime}
            showTimer={showTimer}
            onShowTimer={setShowTimer}
            startsAt={startsAt}
            onStartsAt={setStartsAt}
            dueAt={dueAt}
            onDueAt={setDueAt}
            generating={generating}
            busy={busy}
            textsLoading={texts.loading}
            onGenerate={generateMaterial}
            onCancel={() => setTab('atividades')}
            onSubmit={start}
            classGrade={fluencyGradeNumber(selectedClass?.grade)}
          />
        ) : (
        <TabPanel idPrefix="flu" id={current}>
          {current === 'dashboard' && (
            <TeacherDashboard dash={dash} href={href} classId={filterClass} onOpenTab={(id) => (id === 'pedir' ? openCreate() : setTab(id))} />
          )}

          {current === 'atividades' && (
            <TeacherActivities
              list={activities}
              query={activityQuery}
              kind={activityKind}
              status={activityStatus}
              onQuery={setActivityQuery}
              onKind={setActivityKind}
              onStatus={setActivityStatus}
              href={href}
              pager={activityPager}
              dash={dash}
              onOpenTab={(id) => (id === 'pedir' ? openCreate() : setTab(id))}
              onCreate={openCreate}
              classId={filterClass}
            />
          )}

          {current === 'biblioteca' && (
            <TeacherLibrary texts={texts.data?.items || []} loading={texts.loading} canCurate={canCurate} href={href} />
          )}

          {current === 'relatorios' && (
            <TeacherReports
              report={report}
              view={reportView}
              period={reportPeriod}
              onView={setReportView}
              onPeriod={setReportPeriod}
              href={href}
              filterClass={filterClass}
              className={classMap[filterClass] || ''}
              loading={sessions.loading && !sessions.data}
              sessions={sessions.data?.items || []}
              students={dashStudents}
              studentId={reportStudent}
              onStudent={setReportStudent}
              onOpenTab={setTab}
            />
          )}

          {current === 'revisar' && (
            <section className="card flu-teach__card">
              <h2 className="flu-teach__heading">Para revisar</h2>
              {reviewRows.length === 0 && doneRows.length === 0 && (
                <p className="flu-teach__empty">Nenhum aluno enviou a leitura ainda.</p>
              )}
              {reviewRows.length === 0 && doneRows.length > 0 && (
                <p className="flu-teach__empty">Nada pendente de revisão agora.</p>
              )}
              {reviewRows.length > 0 && (
                <ul className="flu-teach__list">
                  {reviewRows.map((row) => (
                    <li key={row.id} className="flu-teach__row">
                      <div className="flu-teach__main">
                        <strong className="flu-teach__name">{row.studentName}</strong>
                        <span className="flu-teach__meta">
                          {[row.className, row.stateLabel].filter(Boolean).join(' · ')}
                        </span>
                      </div>
                      <Chip tone={row.classification === 'IA analisando' ? 'teal' : 'neutral'}>{row.classification}</Chip>
                      <div className="flu-teach__actions">
                        {row.action && (
                          <Link className="pe-btn pe-btn--primary" to={href(`/fluencia/sessoes/${row.id}`)}>{row.action}</Link>
                        )}
                        {row.canReprocess && (
                          <button className="pe-btn pe-btn--secondary" type="button" onClick={() => reprocess(row.id)}>Reprocessar</button>
                        )}
                        {row.canCancel && (
                          <button className="pe-btn pe-btn--secondary" type="button" onClick={() => cancel(row.id)}>Cancelar</button>
                        )}
                      </div>
                    </li>
                  ))}
                </ul>
              )}
              {doneRows.length > 0 && (
                <>
                  <h3 className="flu-teach__subhead">Já revisadas</h3>
                  <ul className="flu-teach__list">
                    {doneRows.map((row) => (
                      <li key={row.id} className="flu-teach__row">
                        <div className="flu-teach__main">
                          <strong className="flu-teach__name">{row.studentName}</strong>
                          <span className="flu-teach__meta">
                            {[row.className, row.stateLabel].filter(Boolean).join(' · ')}
                          </span>
                        </div>
                        <Chip tone="neutral">{row.classification}</Chip>
                        <div className="flu-teach__actions">
                          <Link className="pe-btn pe-btn--secondary" to={href(`/fluencia/sessoes/${row.id}`)}>Ver leitura</Link>
                        </div>
                      </li>
                    ))}
                  </ul>
                </>
              )}
            </section>
          )}

          {current === 'aguardando' && (
            <section className="card flu-teach__card">
              <h2 className="flu-teach__heading">Aguardando leitura</h2>
              {waiting.length === 0 && (
                <p className="flu-teach__empty">Nenhum aluno está com leitura pendente.</p>
              )}
              {waiting.length > 0 && (
                <ul className="flu-teach__list">
                  {waiting.map((row) => (
                    <li key={row.id} className="flu-teach__row">
                      <div className="flu-teach__main">
                        <strong className="flu-teach__name">{row.studentName}</strong>
                        <span className="flu-teach__meta">
                          {[row.className, row.stateLabel].filter(Boolean).join(' · ')}
                        </span>
                      </div>
                      <div className="flu-teach__actions">
                        <button className="pe-btn pe-btn--secondary" type="button" onClick={() => cancel(row.id)}>Cancelar</button>
                      </div>
                    </li>
                  ))}
                </ul>
              )}
            </section>
          )}

          {current === 'alunos' && (
            <TeacherStudents
              board={studentBoard}
              query={studentQuery}
              tier={studentTier}
              status={studentStatus}
              onQuery={setStudentQuery}
              onTier={setStudentTier}
              onStatus={setStudentStatus}
              href={href}
              filterClass={filterClass}
              pager={studentPager}
              loading={rosterLoading}
            />
          )}
        </TabPanel>
        )
      )}
    </div>
  )
}
