import { useEffect, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { request } from '../api/client.js'
import { Tabs } from '../components/Tabs.jsx'
import { Banner, FilterSelect, Spinner } from '../components/ui.jsx'
import { diagnosisViews, formatScore } from '../lib/reports.js'

export default function DiagnosisPage({ role }) {
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  const views = diagnosisViews(role)
  const view = views.some((item) => item.id === params.get('visao')) ? params.get('visao') : 'escola'
  const classId = params.get('turma') ?? ''
  const [classes, setClasses] = useState([])
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [busy, setBusy] = useState('')
  const canAct = role === 'professor' || role === 'coordenador' || role === 'administrador'

  const set = (key, value) => {
    const next = new URLSearchParams(params)
    if (value) next.set(key, value)
    else next.delete(key)
    setParams(next, { replace: true })
  }

  useEffect(() => {
    request('/v1/classes').then((body) => setClasses(body.items ?? [])).catch(() => setClasses([]))
  }, [])

  useEffect(() => {
    let cancelled = false
    async function load() {
      setLoading(true)
      try {
        const query = new URLSearchParams()
        if (classId) query.set('class_id', classId)
        const path = view === 'atencao' ? '/v1/diagnosis/attention' : '/v1/diagnosis'
        const body = await request(`${path}?${query}`)
        if (!cancelled) {
          setData(body)
          setError('')
        }
      } catch (err) {
        if (!cancelled) setError(err.message)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    load()
    return () => { cancelled = true }
  }, [view, classId])

  async function recover(skill) {
    const klass = classes.find((item) => item.id === classId) ?? classes[0]
    if (!klass) return
    setBusy(skill.code)
    try {
      const created = await request('/v1/diagnosis/recovery', {
        method: 'POST',
        body: { class_id: klass.id, skill_code: skill.code, subject: 'Matemática', grade: klass.grade ?? '' },
      })
      navigate(`/avaliacoes/${created.id}`)
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy('')
    }
  }

  async function register(skill) {
    const klass = classes.find((item) => item.id === classId) ?? classes[0]
    if (!klass) return
    setBusy(skill.code)
    try {
      const subject = klass.teachers?.[0]?.subject || 'Matemática'
      const diary = await request(`/v1/classes/${klass.id}/gradebook?period_id=2026-1&subject=${encodeURIComponent(subject)}`).catch(() => ({ students: [] }))
      const ids = (diary.students ?? []).map((item) => item.student_id || item.id).filter(Boolean)
      if (ids.length === 0) {
        setError('Não há alunos nesta turma para registrar a intervenção.')
        return
      }
      const created = await request('/v1/interventions', {
        method: 'POST',
        body: {
          class_id: klass.id,
          subject,
          title: `Intervenção · ${skill.code}`,
          skill_codes: [skill.code],
          student_ids: ids,
        },
      })
      navigate(`/intervencoes/${created.id}`)
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy('')
    }
  }

  const skills = data?.skills ?? []
  const attention = data?.attention ?? []

  return (
    <div className="pe pl dg">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Diagnóstico por habilidade</h1>
          <p className="pl-head__sub">O que os alunos dominam e onde têm dificuldade, habilidade por habilidade da BNCC, com as questões que mostram isso.</p>
        </div>
      </div>
      <div className="pl-tabs-row">
        <Tabs
          tabs={views}
          active={view}
          idPrefix="visao"
          label="Visões do diagnóstico"
          panels={false}
          className="pe-tabs pl-tabs"
          onChange={(id) => set('visao', id === 'escola' ? '' : id)}
        />
      </div>
      <div className="pl-tools dg-filters">
        <div className="pl-filters">
          {view !== 'escola' && classes.length > 0 ? (
            <FilterSelect
              label="Turma"
              value={classId}
              options={classes.map((item) => ({ value: item.id, label: item.name }))}
              onChange={(value) => set('turma', value)}
            />
          ) : null}
        </div>
      </div>
      {loading ? <p role="status" className="pe-loading"><Spinner /> Calculando o diagnóstico…</p> : null}
      {error ? <Banner tone="error">{error}</Banner> : null}
      {!loading && !error && view === 'atencao' ? (
        attention.length === 0 ? (
          <div className="pl-empty">
            <div className="pl-empty__text">
              <h2 className="pl-empty__title">Nenhum aluno em atenção</h2>
              <p className="pl-empty__desc">A lista aparece quando houver avaliação corrigida abaixo do mínimo.</p>
            </div>
          </div>
        ) : (
          <div className="reports-table__wrap">
            <table className="reports-table diag-table">
              <thead>
                <tr>
                  <th scope="col">Aluno</th>
                  <th scope="col" className="num">Média</th>
                </tr>
              </thead>
              <tbody>
                {attention.map((row) => (
                  <tr key={row.id}>
                    <th scope="row">{row.name}</th>
                    <td className="num">{formatScore(row.average)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )
      ) : null}
      {!loading && !error && view !== 'atencao' ? (
        skills.length === 0 ? (
          <div className="pl-empty">
            <div className="pl-empty__text">
              <h2 className="pl-empty__title">Nenhum diagnóstico ainda</h2>
              <p className="pl-empty__desc">O diagnóstico aparece depois das primeiras avaliações.</p>
            </div>
          </div>
        ) : (
          <div className="reports-table__wrap">
            <table className="reports-table diag-table">
              <thead>
                <tr>
                  <th scope="col">Habilidade</th>
                  <th scope="col">Situação</th>
                  <th scope="col" className="num">Acerto</th>
                  <th scope="col">Alunos</th>
                  {canAct ? <th scope="col">O que fazer</th> : null}
                </tr>
              </thead>
              <tbody>
                {skills.map((skill) => (
                  <tr key={skill.code}>
                    <th scope="row">{skill.code}</th>
                    <td>{skill.status === 'difficulty' ? 'Dificuldade' : 'Adequado'}</td>
                    <td className="num">{formatScore(skill.average)}</td>
                    <td>{(skill.students ?? []).join(', ') || '—'}</td>
                    {canAct ? (
                      <td>
                        <div className="dg-act">
                          <button type="button" className="pe-btn pe-btn--primary dg-act__btn" disabled={busy === skill.code} onClick={() => recover(skill)}>
                            Gerar recuperação
                          </button>
                          <button type="button" className="pe-btn pe-btn--secondary dg-act__btn" disabled={busy === skill.code} onClick={() => register(skill)}>
                            Registrar intervenção
                          </button>
                        </div>
                      </td>
                    ) : null}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )
      ) : null}
    </div>
  )
}
