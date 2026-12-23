import { useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'

import { createClass, deleteClass, listClasses, listSchoolTeachers } from '../api/classes.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { CLASS_STATUS_LABEL } from '../lib/classSubjects.js'
import CoordinatorAssignments from '../components/CoordinatorAssignments.jsx'
import LetramentoTeachers from '../components/LetramentoTeachers.jsx'
import { getLetramentoTeachers, setLetramentoTeachers } from '../api/letramento.js'
import { hasModule, LETRAMENTO } from '../lib/modules.js'
import { useAsync } from '../hooks/useAsync.js'
import { usePagination } from '../hooks/usePagination.js'
import { useRole } from '../hooks/useRole.jsx'
import GradeSelect from '../components/GradeSelect.jsx'
import Pagination from '../components/Pagination.jsx'
import { Banner, FilterSelect, Menu, Modal, ModalFeedback, Spinner } from '../components/ui.jsx'
import { Field, Tag } from '../components/planEditor/PlanEditorParts.jsx'
import { SUBJECTS } from '../components/GenerateExamForm.jsx'
import { IconChevronDown, IconClasses, IconPlus, IconSearch } from '../components/icons/Icons.jsx'
import './ModulePages.css'
import './ClassesPages.css'
import './PlanEditorPage.css'
import './PlansListPage.css'
import { useConfirm } from '../components/Confirm.jsx'

export default function ClassesListPage() {
  const confirm = useConfirm()
  const navigate = useNavigate()
  const { readOnly, href, isStudent, scoped } = useRole()
  // Arquivadas ficam fora até pedir (F1-03).
  const [showArchived, setShowArchived] = useState(false)
  // Ano letivo (F1-18): vazio é o atual, que o servidor escolhe.
  const [params, setParams] = useSearchParams()
  const year = params.get('ano') ?? ''
  const setYear = (v) => {
    const next = new URLSearchParams(params)
    if (v) next.set('ano', v)
    else next.delete('ano')
    setParams(next, { replace: true })
  }
  const { data, error, loading, reload } = useAsync((signal) => listClasses(signal, { archived: showArchived, year }), { deps: [showArchived, year] })
  const currentYear = data?.current_year
  const years = data?.years ?? []
  const [feedback, setFeedback] = useState(null)
  // Erro de ação feita num modal: aparece no próprio modal, porque o banner
  // da página fica atrás do overlay.
  const [modalFeedback, setModalFeedback] = useState(null)
  const [creating, setCreating] = useState(false)
  const [busy, setBusy] = useState(false)
  const [form, setForm] = useState({ name: '', grade: '', subject: '', teacherId: '', year: '' })
  // A turma é da escola (SPEC-025 TU-03): administração e coordenação criam e
  // indicam o professor; o professor não cria. A regra vem do servidor.
  const { user } = useAuth()
  const isAdmin = user?.role === 'administrador'
  const canCreate = Boolean(data?.can_create)
  // Turmas de cada coordenador (F1-01b): a administração e a direção. A
  // direção só atribui; criar turma e virar o ano continuam da administração.
  const canAssign = isAdmin || user?.role === 'diretor'
  // Letramento por professor: direção, coordenação e administração escolhem
  // quem tem o módulo, quando o contrato cobre só parte dos professores.
  const canPickLetramento = ['administrador', 'diretor', 'coordenador'].includes(user?.role) && hasModule(user, LETRAMENTO)
  const [pickingLetramento, setPickingLetramento] = useState(false)
  const [assigning, setAssigning] = useState(false)
  const teachers = useAsync((signal) => (canCreate ? listSchoolTeachers(signal) : Promise.resolve({ items: [] })), { deps: [canCreate] })

  const items = data?.items ?? []

  const submitCreate = async (e) => {
    e.preventDefault()
    setBusy(true)
    setModalFeedback(null)
    try {
      const created = await createClass(form)
      setCreating(false)
      setForm({ name: '', grade: '', subject: '', teacherId: '', year: '' })
      navigate(href(`/turmas/${created.id}`))
    } catch (err) {
      setModalFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const remove = async (id, name) => {
    const ok = await confirm({
      title: 'Excluir turma?',
      message: <>A turma <strong>“{name}”</strong> será excluída. Não dá para desfazer.</>,
      confirmLabel: 'Excluir turma',
      tone: 'danger',
    })
    if (!ok) return
    try {
      await deleteClass(id)
      setFeedback({ tone: 'success', text: 'Turma excluída.' })
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    }
  }

  const [q, setQ] = useState('')
  const needle = q.trim().toLocaleLowerCase('pt-BR')
  const shown = needle
    ? items.filter((c) => [c.name, c.subject, c.grade].some((v) => (v ?? '').toLocaleLowerCase('pt-BR').includes(needle)))
    : items
  const shownPager = usePagination(shown, needle)
  const openCreate = () => {
    setModalFeedback(null)
    setCreating(true)
  }
  const pastYear = year && Number(year) !== currentYear

  return (
    <div className="pe pl ct">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">{isStudent ? (items.length > 1 ? 'Minhas turmas' : 'Minha turma') : 'Turmas'}</h1>
          <p className="pl-head__sub">
            {isStudent
              ? 'Sua turma e as disciplinas que você cursa.'
              : canCreate ? (scoped ? 'Monte as suas turmas: professores por disciplina e alunos.' : 'Monte as turmas da escola: professores por disciplina e alunos.')
                : readOnly ? (scoped ? 'Consulte as suas turmas.' : 'Consulte as turmas da escola.') : 'As turmas em que você dá aula.'}
          </p>
        </div>
        {(canAssign || canPickLetramento || canCreate) && (
          <div className="pe-head__actions">
            {/* Visível, não no menu: era onde ninguém achava (F1-01b). */}
            {canAssign && (
              <button type="button" className="pe-btn pe-btn--secondary" onClick={() => setAssigning(true)}>
                Coordenação
              </button>
            )}
            {canCreate && (
              <button type="button" className="pe-btn pe-btn--primary" onClick={openCreate}>
                <IconPlus /> Nova turma
              </button>
            )}
            {(canPickLetramento || isAdmin) && (
              <Menu
                label="Mais ações das turmas"
                items={[
                  ...(canPickLetramento ? [{ label: 'Professores com Letramento', onSelect: () => setPickingLetramento(true) }] : []),
                  ...(isAdmin ? [{ label: 'Virada do ano', onSelect: () => navigate(href('/turmas/virada')) }] : []),
                ]}
              />
            )}
          </div>
        )}
      </div>

      {!isStudent && (
        <div className="pl-tools">
          <div className="pl-search">
            <IconSearch className="pl-search__icon" />
            <input className="pe-input pl-search__input" type="search" placeholder="Buscar por turma, disciplina ou série" aria-label="Buscar turmas" value={q} onChange={(e) => setQ(e.target.value)} />
          </div>
          <div className="pl-filters">
            {years.length > 1 && (
              <FilterSelect
                label="Ano letivo"
                value={year || String(currentYear ?? '')}
                options={years.map((y) => ({ value: String(y), label: `${y}${y === currentYear ? ' (atual)' : ''}` }))}
                onChange={(v) => setYear(!v || v === String(currentYear) ? '' : v)}
              />
            )}
            <button type="button" className="filter__trigger pl-fav" aria-pressed={showArchived} onClick={() => setShowArchived((v) => !v)}>
              Arquivadas
            </button>
          </div>
        </div>
      )}

      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}

      {loading && (
        <p role="status" className="pe-loading pl-loading">
          <Spinner /> Carregando turmas…
        </p>
      )}

      {!loading && error && (
        <Banner tone="error">
          {error.userMessage || 'Não foi possível carregar as turmas.'}{' '}
          <button type="button" className="banner__inline" onClick={reload}>Tentar de novo</button>
        </Banner>
      )}

      {!loading && !error && shown.length === 0 && (
        <div className="pl-empty">
          <IconClasses className="pl-empty__icon" />
          <div className="pl-empty__text">
            <h2 className="pl-empty__title">
              {needle ? 'Nenhuma turma com essa busca'
                : isStudent ? 'Você ainda não está em nenhuma turma'
                  : pastYear ? `Nenhuma turma em ${year}`
                    : canCreate || readOnly ? 'Nenhuma turma na escola ainda' : 'Você ainda não está em nenhuma turma'}
            </h2>
            <p className="pl-empty__desc">
              {needle ? 'Tente outro termo.'
                : isStudent ? 'Quando a escola colocar você numa turma, ela aparece aqui.'
                  : pastYear ? 'As turmas aparecem aqui quando forem cadastradas.'
                    : canCreate ? 'Crie a primeira turma, vincule os professores de cada disciplina e matricule os alunos.'
                      : readOnly ? 'As turmas aparecem aqui quando forem cadastradas.'
                        : 'A escola ainda não colocou você em nenhuma turma. Fale com a coordenação.'}
            </p>
          </div>
          {!needle && canCreate && !pastYear && (
            <button type="button" className="pe-btn pe-btn--primary" onClick={openCreate}>
              <IconPlus /> Criar a primeira turma
            </button>
          )}
        </div>
      )}

      {/* O aluno vê a turma da matrícula com todas as disciplinas dela (UI-08). */}
      {!loading && !error && items.length > 0 && isStudent && (
        <ul className="pl-grid">
          {items.map((c) => {
            const subjects = (c.subjects?.length ? c.subjects : [c.subject]).filter(Boolean)
            return (
              <li key={c.id} className="plan-card ct-student">
                <div className="plan-card__top">
                  <h2 className="plan-card__h">
                    <Link className="plan-card__link" to={href(`/turmas/${c.id}`)}>
                      <span className="plan-card__title">{c.name}</span>
                    </Link>
                  </h2>
                  {c.status && c.status !== 'active' && <Tag tone="neutral">{CLASS_STATUS_LABEL[c.status]}</Tag>}
                </div>
                <p className="plan-card__meta">
                  {[c.grade, c.school_year, subjects.length ? `${subjects.length} ${subjects.length === 1 ? 'disciplina' : 'disciplinas'}` : ''].filter(Boolean).join(' · ')}
                </p>
                {subjects.length > 0 && <p className="plan-card__date">{subjects.join(', ')}</p>}
              </li>
            )
          })}
        </ul>
      )}

      {!loading && !error && shown.length > 0 && !isStudent && (
        <>
          <ul className="pl-grid">
            {shownPager.items.map((c) => {
              const n = c.students?.length ?? 0
              const canRemove = Boolean(c.permissions?.archive)
              return (
                <li key={c.id} className="plan-card">
                  <div className="plan-card__top">
                    <h2 className="plan-card__h">
                      {/* O link cobre o cartão inteiro (::after), mas o leitor de tela lê só o nome. */}
                      <Link className="plan-card__link" to={href(`/turmas/${c.id}`)}>
                        <span className="plan-card__title">{c.name}</span>
                      </Link>
                    </h2>
                    {c.status && c.status !== 'active' && <Tag tone="neutral">{CLASS_STATUS_LABEL[c.status]}</Tag>}
                  </div>
                  <p className="plan-card__meta">{[c.subject, c.grade].filter(Boolean).join(' · ') || 'Sem disciplina e série'}</p>
                  <div className="plan-card__foot">
                    <p className="plan-card__date">{n} {n === 1 ? 'aluno' : 'alunos'}</p>
                    {canRemove && (
                      <div className="plan-card__tools">
                        <Menu label={`Ações de ${c.name}`} items={[{ label: 'Excluir turma', danger: true, onSelect: () => remove(c.id, c.name) }]} />
                      </div>
                    )}
                  </div>
                </li>
              )
            })}
          </ul>
          <Pagination pager={shownPager} noun={['turma', 'turmas']} label="Paginação das turmas" />
        </>
      )}

      {canAssign && assigning && <CoordinatorAssignments onClose={() => setAssigning(false)} />}
      {canPickLetramento && pickingLetramento && (
        <LetramentoTeachers load={getLetramentoTeachers} save={setLetramentoTeachers} onClose={() => setPickingLetramento(false)} />
      )}

      {canCreate && creating && (
        <Modal
          title="Nova turma"
          onClose={() => !busy && setCreating(false)}
          footer={
            <>
              <button type="button" className="btn btn--ghost" disabled={busy} onClick={() => setCreating(false)}>Cancelar</button>
              <button type="submit" form="create-class-form" className="btn btn--primary" disabled={busy || !form.name.trim()}>
                {busy ? <Spinner /> : null}
                Criar turma
              </button>
            </>
          }
        >
          <ModalFeedback feedback={modalFeedback} onDismiss={() => setModalFeedback(null)} />
          <form id="create-class-form" className="ct-form" onSubmit={submitCreate}>
            <div className="ct-form__wide">
              <Field label="Nome da turma" htmlFor="class-name" required>
                <input id="class-name" className="pe-input" value={form.name} onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))} placeholder="Ex.: 9º A" required autoFocus />
              </Field>
            </div>
            <Field label="Disciplina" htmlFor="class-subject" optional>
              <input id="class-subject" className="pe-input" list="class-subjects" value={form.subject} onChange={(e) => setForm((f) => ({ ...f, subject: e.target.value }))} placeholder="Ex.: Matemática" />
              <datalist id="class-subjects">{SUBJECTS.map((v) => <option key={v} value={v} />)}</datalist>
            </Field>
            <Field label="Série" htmlFor="class-grade" optional>
              <div className="pe-select-wrap">
                <GradeSelect id="class-grade" value={form.grade} onChange={(grade) => setForm((f) => ({ ...f, grade }))} />
                <IconChevronDown className="pe-select-wrap__icon" aria-hidden="true" />
              </div>
            </Field>
            {currentYear && (
              <Field label="Ano letivo" htmlFor="class-year" hint="Em dezembro já dá para montar as turmas do ano seguinte.">
                <div className="pe-select-wrap">
                  <select id="class-year" className="pe-select" value={form.year || String(currentYear)} onChange={(e) => setForm((f) => ({ ...f, year: e.target.value }))}>
                    <option value={currentYear}>{currentYear}</option>
                    <option value={currentYear + 1}>{currentYear + 1}</option>
                  </select>
                  <IconChevronDown className="pe-select-wrap__icon" aria-hidden="true" />
                </div>
              </Field>
            )}
            {canCreate && (
              <Field label="Professor da disciplina" htmlFor="class-teacher" optional hint="Dá para vincular depois, na turma.">
                <div className="pe-select-wrap">
                  <select id="class-teacher" className="pe-select" value={form.teacherId} onChange={(e) => setForm((f) => ({ ...f, teacherId: e.target.value }))}>
                    <option value="">Sem professor por enquanto</option>
                    {(teachers.data?.items ?? []).filter((t) => t.status !== 'disabled').map((t) => (
                      <option key={t.id} value={t.id}>{t.status === 'pending' ? `${t.name} (convite pendente)` : t.name}</option>
                    ))}
                  </select>
                  <IconChevronDown className="pe-select-wrap__icon" aria-hidden="true" />
                </div>
              </Field>
            )}
          </form>
        </Modal>
      )}
    </div>
  )
}
