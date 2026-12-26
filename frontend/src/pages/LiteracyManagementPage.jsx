import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'

import * as api from '../api/literacy.js'
import '../components/literacy/Literacy.css'
import { ModuleHead } from '../components/literacy/LetramentoLayout.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { TabPanel, Tabs } from '../components/Tabs.jsx'
import { Chip, FilterSelect } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useModules } from '../hooks/useModules.js'
import { useRole } from '../hooks/useRole.jsx'
import { Module } from '../lib/modules.js'
import { competencyLabel } from '../lib/enem.js'
import { MASTERY_LABELS, gradeLabel } from '../lib/literacy.js'
import { LEVEL_ORDER, MIN_STUDENTS, daysAgo, enemChart, filterByGrade, fluencyChart, gradeOptions, monthLabel, overviewSummary, writingChart } from '../lib/literacyManagement.js'
import './ModulePages.css'
import './PlansListPage.css'
import './ReportsPage.css'

const LEVEL_TONE = { inicial: 'pink', em_desenvolvimento: 'amber', adequado: 'violet', avancado: 'teal' }
const PREVIEW = 4
const day = (iso) => (iso ? new Date(iso).toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' }) : '')

/**
 * Visão geral do Letramento para a coordenação e a direção (PRD §3.3, §12.3):
 * primeiro o quadro da escola em gráficos (nível de escrita por turma e
 * competências ENEM por série), depois o que precisa de atenção agora, as
 * dificuldades que se repetem e, recolhidos, os números de cada turma. Sem ranking (PRD §22): as turmas vão por série e nome, e as
 * redações paradas por atividade, nunca por professor. Sem avaliação não conta
 * como desempenho baixo (RN-014): aparece como "sem avaliação".
 */
export default function LiteracyManagementPage() {
  const { href, scopeLabel } = useRole()
  const { hasModule } = useModules()
  useDocumentTitle('Visão geral do Letramento')
  const { data, error, loading, reload } = useAsync((signal) => api.literacyManagement(signal))
  const [grade, setGrade] = useState('')
  const [params, setParams] = useSearchParams()
  if (loading && !data) return <PanelLoading rows={6} label="Montando a visão geral…" />
  if (error) return <PanelError error={error} onRetry={reload} />
  const d = filterByGrade(data, grade)
  const th = data.thresholds
  const enem = enemChart(d.difficulties)
  const attention = [
    {
      key: 'flagged',
      count: d.flagged.length,
      title: 'Alunos sinalizados sem intervenção',
      ok: 'todo aluno sinalizado tem intervenção',
      items: d.flagged.map((f) => ({
        key: `${f.class_id}-${f.student_id}`,
        to: href(`/letramento/evolucao/alunos/${f.student_id}`),
        main: f.name,
        meta: `${f.class_name} · ${f.reasons[0] ?? ''}`,
      })),
    },
    {
      key: 'stalled',
      count: d.stalled.reduce((n, x) => n + x.count, 0),
      title: `Redações sem correção há ${th.stalled_days}+ dias`,
      ok: `redações corrigidas em até ${th.stalled_days} dias`,
      items: d.stalled.map((x) => ({
        key: x.activity_id,
        to: href(`/letramento/${x.enem ? 'redacao-enem' : 'producao-textual'}/atividades/${x.activity_id}`),
        main: x.title,
        meta: `${x.class_names.join(', ')} · ${x.count} ${x.count === 1 ? 'redação' : 'redações'} · a mais antiga ${daysAgo(x.oldest_days)}`,
      })),
    },
    {
      key: 'interventions',
      count: d.interventions.length,
      title: `Intervenções paradas há ${th.intervention_days}+ dias`,
      ok: 'intervenções andando',
      items: d.interventions.map((i) => ({ key: i.id, main: i.student_name || 'Aluno', meta: `${i.class_name} · ${i.skill} · sem atualização ${daysAgo(i.days)}` })),
    },
    {
      key: 'idle',
      count: d.idle_classes.length,
      title: `Turmas sem atividade aplicada há ${th.idle_days}+ dias`,
      ok: 'todas as turmas com atividade no mês',
      inline: true,
      items: d.idle_classes.map((c) => ({ key: c.class_id, main: c.name, meta: c.last_activity_at ? `última em ${day(c.last_activity_at)}` : '' })),
    },
  ]
  const open = attention.filter((c) => c.count > 0)
  // Cada aba de parte só com a parte contratada (DIDAX-COM-004).
  const tabs = [
    { id: 'atencao', label: 'Precisa de atenção', count: open.reduce((n, c) => n + c.count, 0) },
    { id: 'fluencia', label: 'Fluência leitora', module: Module.fluenciaLeitora },
    { id: 'escrita', label: 'Produção textual', module: Module.producaoTextual },
    { id: 'enem', label: 'Redação ENEM', module: Module.redacaoEnem },
    { id: 'turmas', label: 'Por turma' },
  ].filter((t) => !t.module || hasModule(t.module))
  const tab = tabs.some((t) => t.id === params.get('aba')) ? params.get('aba') : 'atencao'
  const setTab = (id) => setParams(id === 'atencao' ? {} : { aba: id }, { replace: true })
  const calm = attention.filter((c) => c.count === 0)

  return (
    <div className="module-page">
      <ModuleHead manager scope={scopeLabel} />

      <div className="pl-tools">
        <div className="pl-filters">
          <FilterSelect label="Série" value={grade} options={gradeOptions(data.classes).map((g) => ({ value: g, label: g }))} onChange={setGrade} />
        </div>
      </div>

      <Summary classes={d.classes} />

      <Tabs tabs={tabs} active={tab} onChange={setTab} idPrefix="vg" label="Visão geral do Letramento" />

      {tab === 'atencao' && (
        <TabPanel idPrefix="vg" id="atencao" className="lm-section">
        {open.length > 0 && (
          <div className="lm-cards">
            {open.map(({ key, ...c }) => (
              <AttentionCard key={key} {...c} />
            ))}
          </div>
        )}
        {calm.length > 0 && (
          <p className="lm-calm">
            <span className="lm-calm__label">{open.length ? 'Em dia' : 'Tudo em dia'}</span> {calm.map((c) => c.ok).join(' · ')}
          </p>
        )}
        </TabPanel>
      )}

      {tab === 'fluencia' && (
        <TabPanel idPrefix="vg" id="fluencia" className="lm-section">
          <p className="lit-toolbar">
            <Link className="btn btn--ghost" to={href('/letramento/leitura')}>
              Revisão e conferência
            </Link>
            <Link className="btn btn--ghost" to={href('/letramento/leitura/relatorio')}>
              Relatório e planilhas
            </Link>
          </p>
          <FluencyChart classes={d.classes} href={href} />
        </TabPanel>
      )}

      {tab === 'escrita' && (
        <TabPanel idPrefix="vg" id="escrita" className="lm-section">
          <WritingLevelsChart classes={d.classes} href={href} />
          {d.difficulties.some((x) => x.writing.length > 0) && (
            <>
              <h2 className="lm-title">Dificuldades na escrita por série</h2>
          <ul className="lm-diffs">
            {d.difficulties.filter((x) => x.writing.length > 0).map((x) => (
              <li key={x.grade} className="lm-diff">
                <span className="lm-diff__grade">
                  {gradeLabel(x.grade)} <span className="lit-muted">· {x.classes} {x.classes === 1 ? 'turma' : 'turmas'}</span>
                </span>
                <span className="lm-diff__row">
                  <span className="lm-diff__label">Mais difíceis</span> {x.writing.join(', ')}
                </span>
              </li>
            ))}
          </ul>
            </>
          )}
        </TabPanel>
      )}

      {tab === 'enem' && (
        <TabPanel idPrefix="vg" id="enem" className="lm-section">
          {enem.length ? <EnemChart grades={enem} /> : <p className="lit-muted">Nenhuma redação ENEM corrigida nesta série.</p>}
        </TabPanel>
      )}

      {tab === 'turmas' && (
        <TabPanel idPrefix="vg" id="turmas" className="lm-section">
        {!d.classes.length ? (
          <p className="lit-muted">Nenhuma turma ativa nesta série.</p>
        ) : (
          <div className="lit-table-wrap">
            <table className="lit-table lm-table">
              <thead>
                <tr>
                  <th scope="col">Turma</th>
                  <th scope="col">Com avaliação</th>
                  <th scope="col">Escrita (nível mais comum)</th>
                  <th scope="col">Palavras/min</th>
                  <th scope="col">ENEM (média)</th>
                  <th scope="col">Mais difícil na escrita</th>
                  <th scope="col">Sinalizados</th>
                </tr>
              </thead>
              <tbody>
                {d.classes.map((c) => (
                  <tr key={c.class_id}>
                    <th scope="row">
                      <Link className="lit-card__link" to={href(`/letramento/evolucao?turma=${encodeURIComponent(c.class_id)}`)}>
                        {c.name}
                      </Link>
                    </th>
                    <td>{c.participating ? `${c.participating} de ${c.students}` : <span className="lit-muted">sem avaliação</span>}</td>
                    <td>{c.writing_level ? <Chip tone={LEVEL_TONE[c.writing_level]}>{MASTERY_LABELS[c.writing_level]}</Chip> : '—'}</td>
                    <td>{c.avg_wcpm ? Math.round(c.avg_wcpm) : '—'}</td>
                    <td>{c.enem_avg != null ? `${Math.round(c.enem_avg)} / 1000` : '—'}</td>
                    <td>{c.weakest || '—'}</td>
                    <td>{c.needs_attention || '—'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        <p className="lit-ai-note">Médias da última avaliação publicada de cada aluno. Aluno sem avaliação não entra na média. Notas ENEM são estimativa DIDAX.</p>
        </TabPanel>
      )}
    </div>
  )
}

/**
 * Um cartão de "precisa de atenção": contagem, título e os primeiros itens.
 * Turmas paradas vão em linha (só o nome), sem repetir o motivo em cada uma.
 */
function AttentionCard({ count, title, items, inline }) {
  const [all, setAll] = useState(false)
  const preview = inline ? PREVIEW * 3 : PREVIEW
  const shown = all ? items : items.slice(0, preview)
  return (
    <article className="lm-card lm-card--on">
      <p className="lm-card__head">
        <span className="lm-card__count">{count}</span>
        <span className="lm-card__title">{title}</span>
      </p>
      {inline ? (
        <ul className="lm-card__inline">
          {shown.map((it) => (
            <li key={it.key}>
              {it.main}
              {it.meta && <span className="lm-card__meta"> · {it.meta}</span>}
            </li>
          ))}
        </ul>
      ) : (
        <ul className="lm-card__list">
          {shown.map((it) => (
            <li key={it.key}>
              {it.to ? (
                <Link className="lm-card__item" to={it.to}>
                  <span className="lm-card__main">{it.main}</span>
                  <span className="lm-card__meta">{it.meta}</span>
                </Link>
              ) : (
                <span className="lm-card__item">
                  <span className="lm-card__main">{it.main}</span>
                  <span className="lm-card__meta">{it.meta}</span>
                </span>
              )}
            </li>
          ))}
        </ul>
      )}
      {items.length > preview && (
        <button type="button" className="btn btn--subtle lm-card__more" onClick={() => setAll(!all)}>
          {all ? 'Mostrar menos' : `Ver todos (${items.length})`}
        </button>
      )}
    </article>
  )
}

/** Os três números do topo, no padrão da Gestão (rp-kpi). */
function Summary({ classes }) {
  const s = overviewSummary(classes)
  const low = s.students > 0 && s.coverage < 50
  const items = [
    {
      label: 'Alunos com avaliação',
      value: `${s.evaluated} de ${s.students}`,
      sub: !s.students ? 'nenhum aluno nas turmas' : low ? `${s.coverage}% · os números abaixo falam de poucos alunos` : `${s.coverage}% dos alunos das turmas`,
      alert: low,
    },
    {
      label: 'Escrita adequada ou acima',
      value: s.onTrack == null || s.writing < MIN_STUDENTS ? '—' : `${s.onTrack}%`,
      sub: !s.writing
        ? 'nenhuma redação corrigida ainda'
        : s.writing < MIN_STUDENTS
          ? `só ${s.writing} ${s.writing === 1 ? 'aluno' : 'alunos'} com redação corrigida: poucos dados`
          : `de ${s.writing} alunos com redação corrigida`,
    },
    {
      label: 'Média ENEM (estimativa)',
      value: s.enemAvg == null || s.enemStudents < MIN_STUDENTS ? '—' : `${s.enemAvg} / 1000`,
      sub: !s.enemStudents
        ? 'nenhuma redação ENEM corrigida'
        : s.enemStudents < MIN_STUDENTS
          ? `só ${s.enemStudents} ${s.enemStudents === 1 ? 'aluno' : 'alunos'} com redação ENEM: poucos dados`
          : `de ${s.enemStudents} alunos · não é a nota do Inep`,
    },
  ]
  return (
    <dl className="rp-kpis lm-kpis" aria-label="Resumo">
      {items.map((it) => (
        <div key={it.label} className={`rp-kpi${it.alert ? ' lm-kpi--alert' : ''}`}>
          <dt>{it.label}</dt>
          <dd>{it.value}</dd>
          <span className="lm-kpi__sub">{it.sub}</span>
        </div>
      ))}
    </dl>
  )
}

/**
 * Barras 100% empilhadas: quantos alunos de cada turma estão em cada nível de
 * escrita (última produção corrigida). Turma com menos de MIN_STUDENTS alunos
 * avaliados não vira barra: aparece embaixo como "poucos dados".
 */
function WritingLevelsChart({ classes, href }) {
  const { rows, few, none } = writingChart(classes)
  return (
    <figure className="lm-chart">
      <figcaption className="lm-chart__head">
        <span className="lm-chart__title">Nível de escrita por turma</span>
        <span className="lm-chart__sub">Alunos por nível na última produção corrigida</span>
      </figcaption>
      {rows.length > 0 && (
        <ul className="lm-legend" aria-label="Níveis">
          {LEVEL_ORDER.map((k, i) => (
            <li key={k}>
              <span className={`lm-swatch lm-level-${i + 1}`} aria-hidden="true" />
              {MASTERY_LABELS[k]}
            </li>
          ))}
        </ul>
      )}
      {rows.length === 0 ? (
        <p className="lm-chart__empty">Nenhuma turma com {MIN_STUDENTS} ou mais alunos com redação corrigida ainda.</p>
      ) : (
        <ul className="lm-rows">
          {rows.map((r) => (
            <li key={r.class_id} className="lm-row">
              <Link className="lm-row__name" to={href(`/letramento/evolucao?turma=${encodeURIComponent(r.class_id)}`)}>
                {r.name}
              </Link>
              <span
                className="lm-stack"
                role="img"
                aria-label={`${r.name}: ${r.segments
                  .filter((sg) => sg.count)
                  .map((sg) => `${MASTERY_LABELS[sg.key]} ${sg.count}`)
                  .join(', ')}`}
              >
                {r.segments.map((sg, i) =>
                  sg.count ? (
                    <span
                      key={sg.key}
                      className={`lm-stack__seg lm-level-${i + 1}`}
                      style={{ flexGrow: sg.count }}
                      data-tip={`${MASTERY_LABELS[sg.key]} · ${sg.count} ${sg.count === 1 ? 'aluno' : 'alunos'} (${Math.round(sg.pct)}%)`}
                    />
                  ) : null,
                )}
              </span>
              <span className="lm-row__value">
                <strong>{r.onTrack}%</strong> adequado ou acima
                <span className="lm-row__n">
                  {r.total} de {r.students} {r.students === 1 ? 'aluno' : 'alunos'}
                </span>
              </span>
            </li>
          ))}
        </ul>
      )}
      {(few.length > 0 || none.length > 0) && (
        <div className="lm-chart__foot">
          {few.length > 0 && (
            <p>
              <span className="lm-chart__foot-label">Poucos dados</span> (menos de {MIN_STUDENTS} alunos avaliados):{' '}
              {few.map((c) => `${c.name} (${c.total})`).join(', ')}
            </p>
          )}
          {none.length > 0 && (
            <p>
              <span className="lm-chart__foot-label">Sem redação corrigida</span>: {none.map((c) => c.name).join(', ')}
            </p>
          )}
        </div>
      )}
    </figure>
  )
}

/**
 * Média de cada competência ENEM (0 a 200) por série, uma série por aba (abre
 * na que tem mais alunos corrigidos). Cor única, sem legenda; a mais fraca vai
 * escrita, não colorida.
 */
function EnemChart({ grades }) {
  const first = [...grades].sort((a, b) => b.students - a.students)[0]?.grade
  const [tab, setTab] = useState(first)
  const g = grades.find((x) => x.grade === tab) ?? grades.find((x) => x.grade === first)
  const many = grades.length > 1
  return (
    <figure className="lm-chart">
      <figcaption className="lm-chart__head">
        <span className="lm-chart__title">Competências ENEM{many ? ' por série' : ` · ${gradeLabel(g.grade)}`}</span>
        <span className="lm-chart__sub">Média da última redação ENEM corrigida de cada aluno · 0 a 200 por competência</span>
      </figcaption>
      {many && (
        <Tabs
          tabs={grades.map((x) => ({ id: x.grade, label: gradeLabel(x.grade) }))}
          active={g.grade}
          onChange={setTab}
          idPrefix="lm-enem"
          label="Série"
          className="lm-enem__tabs"
        />
      )}
      <EnemBars g={g} many={many} />
      <p className="lit-ai-note">Estimativa DIDAX, não é a nota oficial do Inep.</p>
    </figure>
  )
}

function EnemBars({ g, many }) {
  const body = (
    <div className="lm-enem">
      <p className="lm-row__n">
        {g.students} {g.students === 1 ? 'aluno corrigido' : 'alunos corrigidos'}
        {g.few && ` · poucos dados (menos de ${MIN_STUDENTS})`}
      </p>
      <ul className="lm-enem__bars">
        {g.bars.map((b) => (
          <li key={b.key} className="lm-enem__row">
            <span className="lm-enem__label">{competencyLabel(b.key)}</span>
            <span className="lm-enem__track" aria-hidden="true">
              <span className="lm-enem__fill" style={{ width: `${Math.min(100, (b.value / 200) * 100)}%` }} />
            </span>
            <span className="lm-enem__value">
              {Math.round(b.value)}
              {b.key === g.weakest && <span className="lm-enem__weak"> · mais fraca</span>}
            </span>
          </li>
        ))}
      </ul>
    </div>
  )
  return many ? (
    <TabPanel idPrefix="lm-enem" id={g.grade}>
      {body}
    </TabPanel>
  ) : (
    body
  )
}

/**
 * Fluência do 1º ao 5º ano: cada turma comparada com ela mesma, da primeira à
 * última leitura do ano (ponto claro e ponto escuro). Sem faixa de referência:
 * só o 2º ano tem corte nacional, e a velocidade sozinha não define a leitura
 * (PRD §5.5). Do 6º ano em diante a leitura é sob demanda e aparece só a
 * contagem de alunos acompanhados.
 */
function FluencyChart({ classes, href }) {
  const { rows, few, none, onDemand, scale } = fluencyChart(classes)
  if (!rows.length && !few.length && !onDemand.length) return <p className="lit-muted">Nenhuma leitura publicada nesta série.</p>
  const pos = (v) => `${Math.min(100, (v / scale) * 100)}%`
  return (
    <figure className="lm-chart">
      <figcaption className="lm-chart__head">
        <span className="lm-chart__title">Fluência leitora · 1º ao 5º ano</span>
        <span className="lm-chart__sub">Média de palavras corretas por minuto na primeira e na última leitura do ano. Cada turma é comparada com ela mesma.</span>
      </figcaption>
      {rows.length > 0 && (
        <ul className="lm-legend" aria-label="Leituras">
          <li>
            <span className="lm-dot lm-level-1" aria-hidden="true" />
            Primeira leitura
          </li>
          <li>
            <span className="lm-dot lm-level-3" aria-hidden="true" />
            Última leitura
          </li>
        </ul>
      )}
      {rows.length === 0 ? (
        <p className="lm-chart__empty">Nenhuma turma do 1º ao 5º ano com {MIN_STUDENTS} ou mais alunos com leitura publicada.</p>
      ) : (
        <ul className="lm-rows">
          {rows.map((r) => {
            const a = r.first.avg_wcpm
            const b = r.last.avg_wcpm
            const label = r.single
              ? `${r.name}: ${Math.round(b)} palavras por minuto em ${monthLabel(r.last.month)}`
              : `${r.name}: de ${Math.round(a)} em ${monthLabel(r.first.month)} para ${Math.round(b)} em ${monthLabel(r.last.month)}`
            return (
              <li key={r.class_id} className="lm-row">
                <Link className="lm-row__name" to={href(`/letramento/evolucao?turma=${encodeURIComponent(r.class_id)}`)}>
                  {r.name}
                </Link>
                <span className="lm-dumbbell" role="img" aria-label={label}>
                  <span className="lm-dumbbell__track" />
                  {!r.single && <span className="lm-dumbbell__bar" style={{ left: pos(Math.min(a, b)), width: `calc(${pos(Math.abs(b - a))})` }} />}
                  {!r.single && (
                    <span className="lm-dot lm-dot--plot lm-level-1" style={{ left: pos(a) }} data-tip={`${monthLabel(r.first.month)} · ${Math.round(a)} palavras/min`} />
                  )}
                  <span className="lm-dot lm-dot--plot lm-level-3" style={{ left: pos(b) }} data-tip={`${monthLabel(r.last.month)} · ${Math.round(b)} palavras/min`} />
                </span>
                <span className="lm-row__value">
                  <strong>
                    {r.single ? Math.round(b) : `${Math.round(a)} → ${Math.round(b)}`}
                    {!r.single && <span className="lm-delta"> ({r.delta >= 0 ? '+' : ''}{r.delta})</span>}
                  </strong>
                  <span className="lm-row__n">
                    {r.single ? monthLabel(r.last.month) : `${monthLabel(r.first.month)} a ${monthLabel(r.last.month)}`} · {r.readers} alunos
                  </span>
                </span>
              </li>
            )
          })}
        </ul>
      )}
      {(few.length > 0 || none.length > 0 || onDemand.length > 0) && (
        <div className="lm-chart__foot">
          {few.length > 0 && (
            <p>
              <span className="lm-chart__foot-label">Poucos dados</span> (menos de {MIN_STUDENTS} alunos com leitura): {few.map((c) => `${c.name} (${c.total})`).join(', ')}
            </p>
          )}
          {none.length > 0 && (
            <p>
              <span className="lm-chart__foot-label">Sem leitura publicada</span>: {none.map((c) => c.name).join(', ')}
            </p>
          )}
          {onDemand.length > 0 && (
            <p>
              <span className="lm-chart__foot-label">Do 6º ano em diante, leitura em acompanhamento</span>:{' '}
              {onDemand.map((c) => `${c.name} (${c.readers} ${c.readers === 1 ? 'aluno' : 'alunos'})`).join(', ')}
            </p>
          )}
        </div>
      )}
    </figure>
  )
}
