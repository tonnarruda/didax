import { useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { request } from '../api/client.js'
import { ListEmpty } from '../components/ListPage.jsx'
import { IconCorrections } from '../components/icons/Icons.jsx'
import { Banner, Loading } from '../components/ui.jsx'
import { canSeeCorrectionQueue, canSeeOwnGrades } from '../lib/corrections.js'

function groupQueue(items) {
  const byExam = new Map()
  for (const item of items) {
    const current = byExam.get(item.assessment_id) ?? {
      id: item.assessment_id,
      title: item.title,
      subject: item.subject,
      grade: item.grade,
      turmas: [],
    }
    current.turmas.push(item)
    byExam.set(item.assessment_id, current)
  }
  return [...byExam.values()]
}

export default function CorrectionsPage({ role, support }) {
  const queue = canSeeCorrectionQueue(role, support)
  const grades = canSeeOwnGrades(role)
  const [items, setItems] = useState([])
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    if (!queue && !grades) {
      setLoading(false)
      return undefined
    }
    let cancelled = false
    async function boot() {
      setLoading(true)
      try {
        if (grades) {
          const data = await request('/v1/grades')
          if (!cancelled) {
            setItems((data.grades ?? []).map((item) => ({ ...item, id: item.assessment_id })))
            setError('')
          }
        } else {
          const data = await request('/v1/corrections/queue')
          if (!cancelled) {
            setItems(data.items ?? [])
            setError('')
          }
        }
      } catch (err) {
        if (!cancelled) setError(err.message)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    boot()
    return () => { cancelled = true }
  }, [grades, queue])

  const rows = useMemo(() => (grades ? [] : groupQueue(items)), [grades, items])

  if (!queue && !grades) {
    return <ListEmpty icon={IconCorrections} title="Sem permissão" text="A fila de correção fica com professor e coordenação. O aluno vê as próprias notas." />
  }
  if (loading) return <Loading text={grades ? 'Carregando notas…' : 'Carregando correções…'} />

  if (grades) {
    return (
      <div className="pe pl">
        <div className="pl-head">
          <div className="pl-head__text">
            <h1 className="pl-head__title">Minhas notas</h1>
            <p className="pl-head__sub">Aqui aparecem as notas depois que o professor conclui a correção.</p>
          </div>
        </div>
        {error ? <Banner tone="error">{error}</Banner> : null}
        {items.length === 0 ? (
          <ListEmpty icon={IconCorrections} title="Nenhuma nota liberada" text="Quando o professor concluir a correção, a nota aparece aqui." />
        ) : (
          <ul className="pl-grid">
            {items.map((item) => (
              <li key={item.id} className="plan-card">
                <div className="plan-card__top">
                  <h2 className="plan-card__h"><span className="plan-card__title">{item.title}</span></h2>
                </div>
                <p className="plan-card__meta">Nota {item.score}{item.feedback ? ` · ${item.feedback}` : ''}</p>
              </li>
            ))}
          </ul>
        )}
      </div>
    )
  }

  return (
    <div className="pe pl co">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Correções</h1>
          <p className="pl-head__sub">Escolha a avaliação e a turma. Prova impressa e prova pelo app são corrigidas no mesmo lugar.</p>
        </div>
      </div>
      {error ? <Banner tone="error">{error}</Banner> : null}
      {rows.length === 0 ? (
        <div className="pl-empty">
          <IconCorrections className="pl-empty__icon" />
          <div className="pl-empty__text">
            <h2 className="pl-empty__title">Nenhuma avaliação para corrigir</h2>
            <p className="pl-empty__desc">Publique uma avaliação para uma turma. Ela aparece aqui para você corrigir as provas impressas e as respondidas pelo app.</p>
          </div>
          <Link className="pe-btn pe-btn--secondary" to="/avaliacoes">Ir para Avaliações</Link>
        </div>
      ) : (
        <ul className="ch-list" aria-label="Avaliações">
          {rows.map((row) => (
            <li key={row.id} className="ch-card">
              <div className="ch-card__head">
                <h2 className="ch-card__title">{row.title}</h2>
                <p className="ch-card__meta">{[row.subject, row.grade].filter(Boolean).join(' · ')}</p>
              </div>
              <ul className="ch-turmas">
                {row.turmas.map((turma) => (
                  <li key={`${row.id}-${turma.class_id}`} className="ch-turma">
                    <div className="ch-turma__text">
                      <strong>{turma.class_name || 'Turma'}</strong>
                      <span>{turma.pending} pendente{turma.pending === 1 ? '' : 's'}</span>
                    </div>
                    {turma.pending > 0 ? <span className="ch-badge">{turma.pending} a corrigir</span> : null}
                    <Link className={`pe-btn ${turma.pending > 0 ? 'pe-btn--primary' : 'pe-btn--secondary'}`} to={`/correcoes/${row.id}?turma=${encodeURIComponent(turma.class_id)}`}>
                      Corrigir
                    </Link>
                  </li>
                ))}
              </ul>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
