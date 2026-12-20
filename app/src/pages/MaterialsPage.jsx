import { useEffect, useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { request } from '../api/client.js'
import { ListEmpty, ListHead, ListSearch, StatusTag, statusTone } from '../components/ListPage.jsx'
import { IconMaterials, IconPlus, IconPresent } from '../components/icons/Icons.jsx'
import { Tabs } from '../components/Tabs.jsx'
import { Banner, FilterSelect, Loading, Menu } from '../components/ui.jsx'
import { useConfirm } from '../components/Confirm.jsx'
import { relativeDate } from '../lib/contentPath.js'
import { canManageMaterials, canOpenMaterials, filterMaterials, materialStatusLabel, materialTypeLabel } from '../lib/materials.js'
import { quizStatusLabel } from '../lib/quiz.js'

const TYPE_OPTIONS = [
  { value: 'slides', label: 'Slides' },
  { value: 'worksheet', label: 'Folha de atividades' },
  { value: 'other', label: 'Outro' },
]
const STATUS_OPTIONS = [
  { value: 'draft', label: 'Rascunho' },
  { value: 'published', label: 'Publicado' },
]

export default function MaterialsPage({ role, support }) {
  const confirm = useConfirm()
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  const tab = params.get('aba') === 'quiz' ? 'quiz' : 'materiais'
  const manage = canManageMaterials(role, support)
  const open = canOpenMaterials(role, support)
  const [quizzes, setQuizzes] = useState([])
  const [items, setItems] = useState([])
  const [classes, setClasses] = useState([])
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [q, setQ] = useState('')
  const [subject, setSubject] = useState('')
  const [grade, setGrade] = useState('')
  const [type, setType] = useState('')
  const [status, setStatus] = useState('')

  useEffect(() => {
    if (!open) {
      setLoading(false)
      return undefined
    }
    let cancelled = false
    async function boot() {
      setLoading(true)
      try {
        const data = await request('/v1/materials')
        if (!cancelled) {
          setItems(data.items ?? [])
          setError('')
        }
        if (manage) {
          const classData = await request('/v1/classes')
          if (!cancelled) setClasses(classData.items ?? [])
          const quizData = await request('/v1/quizzes').catch(() => ({ items: [] }))
          if (!cancelled) setQuizzes(quizData.items ?? [])
        }
      } catch (err) {
        if (!cancelled) setError(err.message)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    boot()
    return () => { cancelled = true }
  }, [manage, open])

  async function remove(item) {
    const ok = await confirm({
      title: 'Excluir material?',
      message: `O material “${item.title}” será excluído. Não dá para desfazer.`,
      confirmLabel: 'Excluir material',
      tone: 'danger',
    })
    if (!ok) return
    try {
      await request(`/v1/materials/${item.id}`, { method: 'DELETE', body: {} })
      setItems((current) => current.filter((row) => row.id !== item.id))
    } catch (err) {
      setError(err.message)
    }
  }

  if (!open) {
    return <ListEmpty icon={IconMaterials} title="Sem permissão" text="Os materiais ficam com professor, coordenação e aluno." />
  }
  if (loading) return <Loading text="Carregando materiais…" />

  const visible = filterMaterials(items, { q, subject, grade, type, status })
  const subjects = [...new Set(items.map((item) => item.subject).filter(Boolean))]
  const grades = [...new Set(items.map((item) => item.grade).filter(Boolean))]
  const filtered = Boolean(q || subject || grade || type || status)
  const className = (ids) => {
    const id = (ids ?? [])[0]
    return classes.find((item) => item.id === id)?.name ?? ''
  }

  return (
    <div className="pe pl">
      <ListHead
        title="Materiais"
        subtitle={manage ? 'Slides e folhas de atividades para a aula, com ou sem o Tuco.' : 'Abra o material publicado da sua turma.'}
        action={manage ? (
          tab === 'quiz' ? (
            <>
            <button type="button" className="pe-btn pe-btn--secondary" onClick={async () => {
              const created = await request('/v1/quizzes/generate', { method: 'POST', body: { theme: 'Frações', grade: '5º ano' } })
              navigate(`/quizzes/${created.id}`)
            }}>
              Gerar com IA
            </button>
            <button type="button" className="pe-btn pe-btn--primary" onClick={async () => {
              const created = await request('/v1/quizzes', { method: 'POST', body: { title: 'Meu quiz' } })
              navigate(`/quizzes/${created.id}`)
            }}>
              <IconPlus /> Novo quiz
            </button>
            </>
          ) : (
            <Link className="pe-btn pe-btn--primary" to="/materiais/novo">
              <IconPlus /> Novo material
            </Link>
          )
        ) : null}
      />
      {manage ? (
        <Tabs
          tabs={[{ id: 'materiais', label: 'Materiais' }, { id: 'quiz', label: 'Quiz' }]}
          active={tab}
          onChange={(id) => setParams(id === 'quiz' ? { aba: 'quiz' } : {}, { replace: true })}
          idPrefix="materials"
          label="Materiais e quiz"
        />
      ) : null}
      {error ? <Banner tone="error">{error}</Banner> : null}
      {tab === 'quiz' && manage ? (
        <ul className="pl-grid">
          {quizzes.map((item) => (
            <li key={item.id} className="plan-card">
              <h2 className="plan-card__h">
                <Link className="plan-card__link" to={`/quizzes/${item.id}`}>
                  <span className="plan-card__title">{item.title}</span>
                </Link>
              </h2>
              <p className="plan-card__meta">{quizStatusLabel(item)}</p>
              <div className="plan-card__tools">
                <button type="button" className="pe-btn pe-btn--ghost" onClick={async () => {
                  const copy = await request(`/v1/quizzes/${item.id}/duplicate`, { method: 'POST', body: {} })
                  navigate(`/quizzes/${copy.id}`)
                }}>Duplicar</button>
                <button type="button" className="pe-btn pe-btn--ghost" onClick={async () => {
                  await request(`/v1/quizzes/${item.id}`, { method: 'DELETE', body: {} })
                  setQuizzes((current) => current.filter((row) => row.id !== item.id))
                }}>Lixeira</button>
              </div>
            </li>
          ))}
        </ul>
      ) : null}
      {tab === 'quiz' && manage ? null : (
      <>
      <div className="pl-tools">
        <ListSearch value={q} onChange={setQ} placeholder="Buscar materiais" />
        <div className="pl-filters">
          <FilterSelect label="Disciplina" value={subject} options={subjects.map((item) => ({ value: item, label: item }))} onChange={setSubject} />
          <FilterSelect label="Série" value={grade} options={grades.map((item) => ({ value: item, label: item }))} onChange={setGrade} />
          <FilterSelect label="Tipo" value={type} options={TYPE_OPTIONS} onChange={setType} />
          {manage ? <FilterSelect label="Situação" value={status} options={STATUS_OPTIONS} onChange={setStatus} /> : null}
        </div>
      </div>

      {visible.length === 0 ? (
        <ListEmpty
          icon={IconMaterials}
          title={filtered ? 'Nenhum material com esses filtros' : 'Nenhum material ainda'}
          text={filtered ? 'Tente outro termo ou limpe os filtros.' : (manage ? 'Escreva o roteiro e o Tuco monta os slides ou a folha de atividades da aula.' : 'Quando a turma publicar um material, ele aparece aqui.')}
          action={!filtered && manage ? (
            <Link className="pe-btn pe-btn--primary" to="/materiais/novo">
              <IconPlus /> Criar o primeiro material
            </Link>
          ) : null}
        />
      ) : (
        <ul className="pl-grid">
          {visible.map((item) => {
            const canPresent = item.type === 'slides' && (item.slides ?? []).length > 0
            const meta = [materialTypeLabel(item.type), item.subject, item.grade, className(item.class_ids)].filter(Boolean).join(' · ')
            return (
              <li key={item.id} className="plan-card">
                <div className="plan-card__top">
                  <h2 className="plan-card__h">
                    <Link className="plan-card__link" to={`/materiais/${item.id}`}>
                      <span className="plan-card__title">{item.title}</span>
                    </Link>
                  </h2>
                  <StatusTag tone={statusTone(item.status)}>{materialStatusLabel(item.status)}</StatusTag>
                </div>
                <p className="plan-card__meta">{meta}</p>
                <div className="plan-card__foot">
                  <p className="plan-card__date">{item.updated_at ? `Atualizado ${relativeDate(item.updated_at)}` : ''}</p>
                  <div className="plan-card__tools">
                    {canPresent ? (
                      <Link className="pe-btn pe-btn--ghost ml-card-action" to={`/materiais/${item.id}?apresentar=1`} aria-label={`Apresentar ${item.title}`}>
                        <IconPresent /> Apresentar
                      </Link>
                    ) : null}
                    {manage ? (
                      <Menu label={`Ações de ${item.title}`} items={[{ label: 'Excluir', danger: true, onSelect: () => remove(item) }]} />
                    ) : null}
                  </div>
                </div>
              </li>
            )
          })}
        </ul>
      )}
      </>
      )}
    </div>
  )
}
