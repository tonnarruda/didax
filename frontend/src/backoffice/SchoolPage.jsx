import { Link, Navigate, Route, Routes, useLocation, useParams, useSearchParams } from 'react-router-dom'
import { useCallback, useEffect, useMemo, useState } from 'react'

import { getSchool, getSchoolModules, issueInvite, listClasses, listUsers, setSchoolModules, setSchoolStatus, setTeacherLimit, setUserStatus, updateSchool } from './api.js'
import { AuditTable } from './AuditPage.jsx'
import Pagination from '../components/Pagination.jsx'
import { Tabs } from '../components/Tabs.jsx'
import { usePagination } from '../hooks/usePagination.js'
import { Tip, useConfirm } from './Confirm.jsx'
import { IconChevronLeft, IconLink, IconPlus, IconPower, IconSearch } from '../components/icons/Icons.jsx'
import {
  ROLE_LABEL,
  modulesConfirm,
  planLabel,
  planModules,
  planOf,
  sortModules,
  teachersBreakdown,
  SCHOOL_STATUS_LABEL,
  USER_STATUS_LABEL,
  filterUsers,
  classesById,
  roleTabs,
  inviteConfirm,
  profileFromSchool,
  schoolStatusConfirm,
  userStatusConfirm,
} from './format.js'
import { StatusPill } from './SchoolsPage.jsx'
import InviteBox from './InviteBox.jsx'
import AddUserForm from './AddUserForm.jsx'
import SchoolForm from './SchoolForm.jsx'
import SchoolCreditsTab from './SchoolCreditsTab.jsx'
import SchoolHistoryTab from './SchoolHistoryTab.jsx'
import LetramentoCard from './LetramentoCard.jsx'
import ContractPanel, { StatePill } from './ContractPanel.jsx'
import { FINANCE, ONBOARDING } from './contracts.js'

/** Abas da escola; o histórico junta a escola e a Didax. A importação saiu (SPEC-025 BO-01). */
const SCHOOL_TABS = [
  { path: 'usuarios', label: 'Pessoas' },
  { path: 'turmas', label: 'Turmas' },
  { path: 'creditos', label: 'IA' },
  { path: 'contrato', label: 'Contrato' },
  { path: 'cadastro', label: 'Cadastro' },
  { path: 'historico', label: 'Histórico', also: ['auditoria'] },
]

/**
 * Detalhe da escola (BO-05): pessoas, turmas, IA, dados e módulos, histórico.
 * O topo diz só o essencial (situação, cidade, módulos, ativação); desativar
 * fica no fim de Dados e módulos, longe do clique por engano.
 */
export default function SchoolPage() {
  const { id } = useParams()
  const base = `/escolas/${encodeURIComponent(id)}`
  const [school, setSchool] = useState(null)
  const [error, setError] = useState('')
  const { pathname } = useLocation()
  const section = pathname.slice(base.length + 1).split('/')[0]

  // No celular as abas rolam na horizontal: a aba aberta precisa ficar à vista.
  useEffect(() => {
    document.querySelector('.bo__sectiontabs [aria-current="page"]')?.scrollIntoView?.({ block: 'nearest', inline: 'nearest' })
  }, [pathname, school])

  const load = useCallback(() => {
    getSchool(id)
      .then(setSchool)
      .catch((err) => setError(err.message))
  }, [id])
  useEffect(load, [load])

  if (error && !school)
    return (
      <p className="bo__alert" role="alert">
        {error}
      </p>
    )
  if (!school) return <p className="bo__muted">Carregando…</p>

  const people = school.active + school.pending
  const facts = [
    school.address?.city && `${school.address.city}/${school.address.uf}`,
    planLabel(school.modules ?? []),
    people > 0 ? `${school.active} de ${people} contas ativas` : 'sem pessoas cadastradas',
  ].filter(Boolean)

  return (
    <section className="bo-page">
      <div className="bo-head__text">
        <Link to="/escolas" className="bo-back">
          <IconChevronLeft aria-hidden="true" /> Escolas
        </Link>
        <h1 className="bo-head__title">{school.name}</h1>
        <p className="bo-head__sub bo-facts">
          <StatusPill status={school.status} labels={SCHOOL_STATUS_LABEL} />
          {ONBOARDING[school.onboarding] && <StatePill tone={ONBOARDING[school.onboarding].tone}>{ONBOARDING[school.onboarding].label}</StatePill>}
          {FINANCE[school.finance] && school.finance !== 'sem_contrato' && <StatePill tone={FINANCE[school.finance].tone}>{FINANCE[school.finance].label}</StatePill>}
          <span>{facts.join(' · ')}</span>
        </p>
      </div>
      {school.status !== 'active' && (
        <p className="bo__alert" role="status">
          Escola desativada: ninguém dela consegue entrar no Didax até ser reativada (em Dados e módulos).
        </p>
      )}
      <nav className="tabs bo__sectiontabs" aria-label="Seções da escola">
        {/* Caminhos absolutos: links relativos dentro de rota com * se acumulam na URL. */}
        {SCHOOL_TABS.map((t) => (
          <Link key={t.path} className="tabs__tab" to={`${base}/${t.path}`} aria-current={section === t.path || t.also?.includes(section) ? 'page' : undefined}>
            {t.label}
          </Link>
        ))}
      </nav>
      <div className="bo-tabbody">
        <Routes>
          <Route index element={<Navigate to="usuarios" replace />} />
          <Route path="usuarios" element={<UsersTab school={school} schoolId={id} onChange={load} />} />
          <Route path="turmas" element={<ClassesTab schoolId={id} />} />
          {/* A aba Módulos virou o campo Módulos contratados em Dados (SPEC-022). */}
          {/* Endereços antigos: a aba Módulos e a Dados e módulos viraram Contrato. */}
          <Route path="modulos" element={<Navigate to="../contrato" replace />} />
          <Route path="dados" element={<Navigate to="../contrato" replace />} />
          <Route path="creditos" element={<SchoolCreditsTab school={school} />} />
          <Route path="contrato" element={<ContractTab school={school} onSaved={load} />} />
          <Route path="cadastro" element={<RegistrationTab school={school} onSaved={load} />} />
          <Route path="historico" element={<HistoryTab schoolId={id} base={base} who="escola" />} />
          <Route path="auditoria" element={<HistoryTab schoolId={id} base={base} who="didax" />} />
        </Routes>
      </div>
    </section>
  )
}

/** Histórico da escola: o que a escola fez (notas, períodos) ou o que a equipe Didax fez. */
function HistoryTab({ schoolId, base, who }) {
  return (
    <>
      <div className="bo-segmented" role="group" aria-label="Quem fez">
        <Link to={`${base}/historico`} className="bo-segmented__item" aria-current={who === 'escola' ? 'page' : undefined}>
          Feito na escola
        </Link>
        <Link to={`${base}/auditoria`} className="bo-segmented__item" aria-current={who === 'didax' ? 'page' : undefined}>
          Feito pela equipe Didax
        </Link>
      </div>
      {who === 'escola' ? <SchoolHistoryTab schoolId={schoolId} /> : <AuditTable schoolId={schoolId} />}
    </>
  )
}

/**
 * Contrato (SPEC-022): módulos, limite de professores, Letramento e o acesso
 * da escola. Trocar para um plano menor pede confirmação com o que fica
 * oculto; o plano e o limite são gravados nas rotas próprias, com a versão
 * lida (409 se outra pessoa salvou antes).
 */
function ContractTab({ school, onSaved }) {
  const confirm = useConfirm()
  const [saved, setSaved] = useState(false)
  const [mods, setMods] = useState(null)
  const [modsError, setModsError] = useState('')
  // Conflito de versão: fica aqui, fora do formulário, que é recriado quando
  // os módulos recarregam.
  const [conflict, setConflict] = useState('')
  const loadMods = useCallback(() => {
    getSchoolModules(school.id)
      .then(setMods)
      .catch((err) => setModsError(err.message))
  }, [school.id])
  useEffect(loadMods, [loadMods])
  return (
    <div className="bo-ct">
      <ContractPanel
        school={school}
        teachersInUse={(school.teachers_active ?? 0) + (school.teachers_pending ?? 0)}
        onChanged={() => {
          loadMods()
          onSaved()
        }}
      />
      <details className="bo-fold">
        <summary className="bo-fold__summary">Ajustes fora do contrato</summary>
        <div className="bo-fold__body">
          <p className="bo__muted">
            Mudar módulos ou o limite de professores aqui é exceção: a escola fica diferente do contrato até a próxima versão dele, e a mudança fica no
            histórico.
          </p>
          {saved && (
            <p className="bo__ok" role="status">
              Ajuste salvo.
            </p>
          )}
          {(modsError || conflict) && (
            <p className="bo__alert" role="alert">
              {modsError || conflict}
            </p>
          )}
          {!mods && !modsError && <p className="bo__muted">Carregando…</p>}
          {mods && (
            <SchoolForm
              key={`${mods.version}-${mods.teacher_limit}`}
              mode="edit"
              only="plan"
              initial={profileFromSchool(school)}
              plan={{ package: planOf(mods.modules).level?.id ?? '', fluency: planOf(mods.modules).fluency, teacherLimit: mods.teacher_limit, teachersHint: `Hoje: ${teachersBreakdown(mods)}.` }}
              onSubmit={async (_body, plan) => {
                setSaved(false)
                setConflict('')
                // Escola fora da escada só muda quando o operador escolhe um nível.
                const target = planModules(plan.package, plan.fluency)
                const changePlan = target !== null && target.join(',') !== sortModules(mods.modules).join(',')
                if (changePlan) {
                  const ask = modulesConfirm(school.name, mods.modules, target, mods.hidden, mods.cache_seconds)
                  if (ask && !(await confirm({ ...ask, title: `Mudar os módulos para ${planLabel(target)}?`, confirmLabel: 'Mudar módulos' }))) return
                }
                try {
                  if (changePlan) await setSchoolModules(school.id, { modules: target, version: mods.version })
                  if (plan.teacherLimit !== mods.teacher_limit) await setTeacherLimit(school.id, { teacher_limit: plan.teacherLimit })
                } catch (err) {
                  if (err.status !== 409) throw err
                  setConflict('Outra pessoa mudou os módulos desta escola. A tela foi atualizada: confira e salve de novo.')
                  loadMods()
                  return
                }
                setSaved(true)
                loadMods()
                onSaved()
              }}
            />
          )}
        </div>
      </details>
      {mods?.modules?.includes('fluencia') && <LetramentoCard schoolId={school.id} />}
      <StatusZone school={school} onChanged={onSaved} />
    </div>
  )
}

/** Cadastro (BO-11): identificação, endereço e responsável na escola. */
function RegistrationTab({ school, onSaved }) {
  const [saved, setSaved] = useState(false)
  const incomplete = !school.cnpj || !school.contact?.phone
  return (
    <div>
      {incomplete && (
        <p className="bo__alert" role="status">
          Cadastro incompleto: preencha CNPJ, endereço e responsável.
        </p>
      )}
      {saved && (
        <p className="bo__ok" role="status">
          Cadastro salvo.
        </p>
      )}
      <SchoolForm
        key={school.updated_at ?? school.name}
        mode="edit"
        only="profile"
        initial={profileFromSchool(school)}
        onSubmit={async (body) => {
          setSaved(false)
          if (body) await updateSchool(school.id, body)
          setSaved(true)
          onSaved()
        }}
      />
    </div>
  )
}

/** Desativar ou reativar a escola: no fim da página, com confirmação. */
function StatusZone({ school, onChanged }) {
  const confirm = useConfirm()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const active = school.status === 'active'
  const toggle = async () => {
    if (!(await confirm(schoolStatusConfirm(school)))) return
    setBusy(true)
    setError('')
    try {
      await setSchoolStatus(school.id, active)
      onChanged()
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }
  return (
    <section className={`bo-zone${active ? ' bo-zone--danger' : ''}`} aria-labelledby="school-status-zone">
      <div className="bo-head__text">
        <h2 id="school-status-zone" className="bo-section__title">
          {active ? 'Desativar a escola' : 'Reativar a escola'}
        </h2>
        <p className="bo-section__sub">
          {active
            ? 'Ninguém da escola consegue entrar no Didax enquanto ela estiver desativada. Nada é apagado: reativar devolve tudo.'
            : 'A escola está desativada. Reativar devolve o acesso a todas as pessoas dela.'}
        </p>
        {error && (
          <p className="bo__alert" role="alert">
            {error}
          </p>
        )}
      </div>
      <button type="button" className={active ? 'btn btn--danger' : 'btn btn--primary'} onClick={toggle} disabled={busy}>
        {active ? 'Desativar escola' : 'Reativar escola'}
      </button>
    </section>
  )
}

function UsersTab({ school, schoolId, onChange }) {
  const [users, setUsers] = useState(null)
  const [error, setError] = useState('')
  const [filters, setFilters] = useState({ text: '', status: '' })
  // A aba fica na URL (?papel=alunos) para dar para compartilhar o link.
  const [params, setParams] = useSearchParams()
  const [invite, setInvite] = useState(null)
  const [busyId, setBusyId] = useState('')
  const [adding, setAdding] = useState(false)
  const confirm = useConfirm()

  const load = useCallback(() => {
    listUsers(schoolId)
      .then(setUsers)
      .catch((err) => setError(err.message))
  }, [schoolId])
  useEffect(load, [load])

  const filtered = useMemo(() => filterUsers(users ?? [], filters), [users, filters])
  const { tabs, active } = roleTabs(filtered, params.get('papel'))
  const visible = filtered.filter((u) => active.roles.includes(u.role))
  const pager = usePagination(visible, `${filters.text}|${filters.status}|${active.key}`)
  // Papel só distingue alguém na coordenação (administrador × coordenador);
  // coordenação não tem turma.
  const showRole = active.roles.length > 1
  const showClasses = active.key !== 'coordenacao'
  const selectTab = (key) => {
    const next = new URLSearchParams(params)
    next.set('papel', key)
    setParams(next, { replace: true })
  }

  const generate = async (user) => {
    if (!(await confirm(inviteConfirm(user)))) return
    setBusyId(user.id)
    setError('')
    try {
      setInvite(await issueInvite(user.id))
    } catch (err) {
      setError(err.message)
    } finally {
      setBusyId('')
    }
  }

  const toggle = async (user) => {
    const disable = user.status !== 'disabled'
    if (!(await confirm(userStatusConfirm(user)))) return
    setBusyId(user.id)
    setError('')
    try {
      await setUserStatus(user.id, disable)
      load()
      onChange()
    } catch (err) {
      setError(err.message)
    } finally {
      setBusyId('')
    }
  }

  return (
    <div>
      <div className="bo__tabbar">
        {users?.length > 0 && (
          <Tabs tabs={tabs.map((t) => ({ id: t.key, label: t.label, count: t.count }))} active={active.key} onChange={selectTab}
            idPrefix="papel" label="Papel" panels={false} className="bo__roletabs" />
        )}
        {!adding && (
          <div className="bo-head__actions">
            <button type="button" className="btn btn--primary" onClick={() => setAdding(true)}>
              <IconPlus aria-hidden="true" /> Adicionar pessoa
            </button>
          </div>
        )}
      </div>
      {adding && (
        <AddUserForm
          school={school}
          onCancel={() => setAdding(false)}
          onAdded={(inv) => {
            setAdding(false)
            setInvite(inv)
            load()
            onChange()
          }}
        />
      )}
      {invite && <InviteBox invite={invite} onClose={() => setInvite(null)} />}
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      {users?.length > 0 && (
        <div className="bo-toolbar">
          <div className="bo-search">
            <IconSearch className="bo-search__icon" aria-hidden="true" />
            <input
              className="input bo-search__input"
              type="search"
              placeholder="Buscar por nome ou login"
              aria-label="Buscar pessoa"
              value={filters.text}
              onChange={(e) => setFilters({ ...filters, text: e.target.value })}
            />
          </div>
          <select className="select" aria-label="Status" value={filters.status} onChange={(e) => setFilters({ ...filters, status: e.target.value })}>
            <option value="">Todos os status</option>
            {Object.entries(USER_STATUS_LABEL).map(([k, v]) => (
              <option key={k} value={k}>
                {v}
              </option>
            ))}
          </select>
        </div>
      )}
      {users === null && !error && <p className="bo__muted">Carregando…</p>}
      {users?.length === 0 && (
        <div className="bo-empty">
          <p className="bo-empty__title">Nenhuma pessoa nesta escola</p>
          <p className="bo-empty__desc">Adicione a administração ou a direção da escola: ela recebe o convite e, na escola, convida os professores e cadastra os alunos.</p>
        </div>
      )}
      {users?.length > 0 && (
        <div className="bo__tablewrap">
          <table className="bo__table bo__table--cards" aria-label="Pessoas">
            <thead>
              <tr>
                <th>Nome</th>
                {showRole && <th>Papel</th>}
                <th>Status</th>
                {showClasses && <th>Turmas</th>}
                <th aria-label="Ações" />
              </tr>
            </thead>
            <tbody>
              {pager.items.map((u) => (
                <tr key={u.id}>
                  <td data-primary className="bo__cell-name">
                    <div className="bo__strong">{u.name}</div>
                    <div className="bo__muted bo__sublogin" title={u.login}>
                      {u.login}
                      {u.username && u.username !== u.login ? ` · ${u.username}` : ''}
                    </div>
                  </td>
                  {showRole && (
                    <td data-label="Papel" className="bo__nowrap">
                      {ROLE_LABEL[u.role] ?? u.role}
                    </td>
                  )}
                  <td data-label="Status">
                    <StatusPill status={u.status} labels={USER_STATUS_LABEL} />
                  </td>
                  {showClasses && (
                    <td data-label="Turmas" className="bo__cell-classes">
                      <ClassList classes={u.classes} />
                    </td>
                  )}
                  <td className="bo__actions">
                    {u.status !== 'disabled' && (
                      <Tip label={u.status === 'active' ? 'Redefinir senha' : 'Gerar convite'}>
                        <button
                          type="button"
                          className="bo__iconbtn"
                          disabled={busyId === u.id}
                          onClick={() => generate(u)}
                          aria-label={u.status === 'active' ? 'Redefinir senha' : 'Gerar convite'}
                        >
                          <IconLink aria-hidden="true" />
                        </button>
                      </Tip>
                    )}
                    <Tip label={u.status === 'disabled' ? 'Reativar usuário' : 'Desativar usuário'}>
                      <button
                        type="button"
                        className={`bo__iconbtn ${u.status === 'disabled' ? 'bo__iconbtn--positive' : 'bo__iconbtn--danger'}`}
                        disabled={busyId === u.id}
                        onClick={() => toggle(u)}
                        aria-label={u.status === 'disabled' ? 'Reativar' : 'Desativar'}
                      >
                        <IconPower aria-hidden="true" />
                      </button>
                    </Tip>
                  </td>
                </tr>
              ))}
              {visible.length === 0 && (
                <tr>
                  <td colSpan={6} className="bo__muted">
                    {filters.text || filters.status
                      ? 'Ninguém com essa busca e esse status nesta aba.'
                      : `Ninguém em ${active.label}.`}
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      )}
      <Pagination pager={pager} noun={['pessoa', 'pessoas']} label="Paginação das pessoas" />
    </div>
  )
}

/** Turmas do usuário: cada turma uma vez, com as disciplinas dele como etiquetas. */
function ClassList({ classes }) {
  const groups = classesById(classes)
  if (groups.length === 0) return <span className="bo__muted">—</span>
  return (
    <ul className="bo__classlist">
      {groups.map((g) => (
        <li key={g.id} className="bo__classgroup">
          <span className="bo__classname">{g.name}</span>
          {g.subjects.length > 0 && (
            <span className="bo__chips">
              {g.subjects.map((subject) => (
                <span key={subject} className="bo__chip">
                  {subject}
                </span>
              ))}
            </span>
          )}
        </li>
      ))}
    </ul>
  )
}

function ClassesTab({ schoolId }) {
  const [classes, setClasses] = useState(null)
  const [error, setError] = useState('')
  const pager = usePagination(classes ?? [])
  useEffect(() => {
    listClasses(schoolId)
      .then(setClasses)
      .catch((err) => setError(err.message))
  }, [schoolId])
  if (error)
    return (
      <p className="bo__alert" role="alert">
        {error}
      </p>
    )
  if (classes === null) return <p className="bo__muted">Carregando…</p>
  if (classes.length === 0)
    return (
      <div className="bo-empty">
        <p className="bo-empty__title">Nenhuma turma</p>
        <p className="bo-empty__desc">A escola monta as turmas no Didax: administração e coordenação criam as turmas, vinculam os professores e matriculam os alunos.</p>
      </div>
    )
  return (
    <>
      <div className="bo__tablewrap">
        <table className="bo__table bo__table--cards" aria-label="Turmas">
          <thead>
            <tr>
              <th>Turma</th>
              <th>Série</th>
              <th>Disciplina</th>
              <th>Professor</th>
              <th className="num">Alunos</th>
            </tr>
          </thead>
          <tbody>
            {pager.items.map((c) => (
              <tr key={c.id}>
                <td data-primary className="bo__strong">
                  {c.name}
                </td>
                <td data-label="Série">{c.grade || '—'}</td>
                <td data-label="Disciplina">{c.subject || '—'}</td>
                <td data-label="Professor">{c.owner_name}</td>
                <td data-label="Alunos" className="num">
                  {c.students}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <Pagination pager={pager} noun={['turma', 'turmas']} label="Paginação das turmas" />
    </>
  )
}
