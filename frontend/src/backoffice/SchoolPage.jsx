import { Link, NavLink, Navigate, Route, Routes, useLocation, useParams, useSearchParams } from 'react-router-dom'
import { useCallback, useEffect, useMemo, useState } from 'react'

import { getSchool, getSchoolModules, importFiles, issueInvite, listClasses, listUsers, setSchoolModules, setSchoolStatus, setTeacherLimit, setUserStatus, updateSchool } from './api.js'
import { AuditTable } from './AuditPage.jsx'
import Pagination from '../components/Pagination.jsx'
import { Tabs } from '../components/Tabs.jsx'
import { usePagination } from '../hooks/usePagination.js'
import { Tip, useConfirm } from './Confirm.jsx'
import { IconLink, IconPower } from '../components/icons/Icons.jsx'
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
  formatCNPJ,
  formatPhone,
  groupClasses,
  roleTabs,
  invitesCsv,
  inviteConfirm,
  profileFromSchool,
  schoolStatusConfirm,
  userStatusConfirm,
  summarizeImport,
} from './format.js'
import { StatusPill } from './SchoolsPage.jsx'
import InviteBox from './InviteBox.jsx'
import AddUserForm from './AddUserForm.jsx'
import SchoolForm from './SchoolForm.jsx'
import SchoolCreditsTab from './SchoolCreditsTab.jsx'
import SchoolHistoryTab from './SchoolHistoryTab.jsx'

/** Detalhe da escola (BO-05): usuários, turmas, importação e auditoria. */
export default function SchoolPage() {
  const { id } = useParams()
  const base = `/backoffice/escolas/${encodeURIComponent(id)}`
  const [school, setSchool] = useState(null)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const confirm = useConfirm()
  const { pathname } = useLocation()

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

  const toggleStatus = async () => {
    const suspend = school.status === 'active'
    if (!(await confirm(schoolStatusConfirm(school)))) return
    setBusy(true)
    try {
      await setSchoolStatus(id, suspend)
      load()
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  if (error && !school)
    return (
      <p className="bo__alert" role="alert">
        {error}
      </p>
    )
  if (!school) return <p className="bo__muted">Carregando…</p>

  return (
    <section>
      <div className="bo__titlebar">
        <div>
          <h1 className="bo__title">{school.name}</h1>
          <div className="bo__subtitle">
            <StatusPill status={school.status} labels={SCHOOL_STATUS_LABEL} />
            <span className="bo__mono">{school.cnpj ? `CNPJ ${formatCNPJ(school.cnpj)}` : 'CNPJ pendente'}</span>
            {school.address?.city && (
              <span>
                {school.address.city}/{school.address.uf}
              </span>
            )}
            <span>
              {plural(school.students, 'aluno', 'alunos')} · {plural(school.active, 'ativo', 'ativos')} ·{' '}
              {school.pending} aguardando senha · {plural(school.classes, 'turma', 'turmas')}
            </span>
          </div>
        </div>
        <div className="bo__headactions">
          <Link to={`${base}/dados`} className="btn btn--ghost">
            Editar dados
          </Link>
          <button
            type="button"
            className={school.status === 'active' ? 'btn btn--danger' : 'btn btn--primary'}
            onClick={toggleStatus}
            disabled={busy}
          >
            {school.status === 'active' ? 'Desativar escola' : 'Reativar escola'}
          </button>
        </div>
      </div>
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      {school.status !== 'active' && (
        <p className="bo__alert" role="status">
          Escola desativada: ninguém dela consegue entrar no Didax até ser reativada.
        </p>
      )}
      <nav className="tabs bo__sectiontabs" aria-label="Seções da escola">
        {/* Caminhos absolutos: links relativos dentro de rota com * se acumulam na URL. */}
        <NavLink className="tabs__tab" to={`${base}/usuarios`}>Usuários</NavLink>
        <NavLink className="tabs__tab" to={`${base}/turmas`}>Turmas</NavLink>
        <NavLink className="tabs__tab" to={`${base}/importar`}>Importar</NavLink>
        <NavLink className="tabs__tab" to={`${base}/creditos`}>Créditos de IA</NavLink>
        <NavLink className="tabs__tab" to={`${base}/dados`}>Dados da escola</NavLink>
        <NavLink className="tabs__tab" to={`${base}/historico`}>Histórico da escola</NavLink>
        <NavLink className="tabs__tab" to={`${base}/auditoria`}>Auditoria</NavLink>
      </nav>
      <Routes>
        <Route index element={<Navigate to="usuarios" replace />} />
        <Route path="usuarios" element={<UsersTab school={school} schoolId={id} onChange={load} />} />
        <Route path="turmas" element={<ClassesTab schoolId={id} />} />
        <Route path="importar" element={<ImportTab schoolId={id} onImported={load} />} />
        {/* A aba Módulos virou o campo Plano em Dados da escola (SPEC-022). */}
        <Route path="modulos" element={<Navigate to="../dados" replace />} />
        <Route path="creditos" element={<SchoolCreditsTab school={school} />} />
        <Route path="dados" element={<ProfileTab school={school} onSaved={load} />} />
        <Route path="historico" element={<SchoolHistoryTab schoolId={id} />} />
        <Route path="auditoria" element={<AuditTable schoolId={id} />} />
      </Routes>
    </section>
  )
}

/**
 * Dados cadastrais (BO-11) e plano (SPEC-022): resumo e edição. Trocar para um
 * plano menor pede confirmação com o que fica oculto; o plano e o limite de
 * professores são gravados nas rotas próprias, com a versão lida (409 se
 * outra pessoa salvou antes).
 */
function ProfileTab({ school, onSaved }) {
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
          Dados salvos.
        </p>
      )}
      {!incomplete && (
        <div className="bo__card bo__contact" data-testid="school-contact">
          <strong>Responsável:</strong> {school.contact.name} · {school.contact.email} · {formatPhone(school.contact.phone)}
        </div>
      )}
      {(modsError || conflict) && (
        <p className="bo__alert" role="alert">
          {modsError || conflict}
        </p>
      )}
      {!mods && !modsError && <p className="bo__muted">Carregando…</p>}
      {mods && (
        <SchoolForm
          key={`${school.updated_at ?? school.name}-${mods.version}-${mods.teacher_limit}`}
          mode="edit"
          initial={profileFromSchool(school)}
          plan={{ package: planOf(mods.modules).level?.id ?? '', fluency: planOf(mods.modules).fluency, teacherLimit: mods.teacher_limit, teachersHint: `Hoje: ${teachersBreakdown(mods)}.` }}
          onSubmit={async (body, plan) => {
            setSaved(false)
            setConflict('')
            // Escola fora da escada só muda quando o operador escolhe um nível.
            const target = planModules(plan.package, plan.fluency)
            const changePlan = target !== null && target.join(',') !== sortModules(mods.modules).join(',')
            if (changePlan) {
              const ask = modulesConfirm(school.name, mods.modules, target, mods.hidden, mods.cache_seconds)
              if (ask && !(await confirm({ ...ask, title: `Mudar os módulos para ${planLabel(target)}?`, confirmLabel: 'Mudar módulos' }))) return
            }
            if (body) await updateSchool(school.id, body)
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
          <button type="button" className="btn btn--primary" onClick={() => setAdding(true)}>
            Adicionar usuário
          </button>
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
      <div className="bo__filters">
        <input
          className="input"
          placeholder="Buscar por nome ou login"
          aria-label="Buscar usuário"
          value={filters.text}
          onChange={(e) => setFilters({ ...filters, text: e.target.value })}
        />
        <select
          className="select"
          aria-label="Status"
          value={filters.status}
          onChange={(e) => setFilters({ ...filters, status: e.target.value })}
        >
          <option value="">Todos os status</option>
          {Object.entries(USER_STATUS_LABEL).map(([k, v]) => (
            <option key={k} value={k}>
              {v}
            </option>
          ))}
        </select>
      </div>
      {users === null && !error && <p className="bo__muted">Carregando…</p>}
      {users?.length === 0 && <p className="bo__empty">Nenhum usuário. Use "Adicionar usuário" ou a aba Importar.</p>}
      {users?.length > 0 && (
        <div className="bo__tablewrap">
          <table className="bo__table bo__table--cards" aria-label="Usuários">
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
                    <div className="bo__mono bo__sublogin" title={u.login}>
                      {u.login}
                    </div>
                    {u.username && u.username !== u.login && (
                      <div className="bo__mono bo__sublogin" title={`Usuário: ${u.username}`}>
                        {u.username}
                      </div>
                    )}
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
                      ? 'Nenhum usuário com esses filtros nesta aba.'
                      : `Nenhum usuário em ${active.label}.`}
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      )}
      <Pagination pager={pager} noun={['usuário', 'usuários']} label="Paginação dos usuários" />
    </div>
  )
}

/** Turmas do usuário: o nome uma vez e as disciplinas como etiquetas. */
function ClassList({ classes }) {
  const groups = groupClasses(classes)
  if (groups.length === 0) return <span className="bo__muted">—</span>
  return (
    <ul className="bo__classlist">
      {groups.map((g) => (
        <li key={g.name} className="bo__classgroup">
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
  if (classes.length === 0) return <p className="bo__empty">Nenhuma turma. Use a aba Importar.</p>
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

/**
 * Importação (BO-07). "Importar" só fica disponível depois de uma validação
 * sem erros dos mesmos arquivos.
 */
function ImportTab({ schoolId, onImported }) {
  const [classes, setClasses] = useState(null)
  const [users, setUsers] = useState(null)
  const [reissue, setReissue] = useState(false)
  const [report, setReport] = useState(null)
  const [validated, setValidated] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const changeFiles = (setter) => (e) => {
    setter(e.target.files?.[0] ?? null)
    setValidated(false)
    setReport(null)
  }

  const run = async (dryRun) => {
    setBusy(true)
    setError('')
    try {
      const rep = await importFiles(schoolId, { classes, users, dryRun, reissuePending: reissue })
      setReport(rep)
      setValidated(dryRun && rep.errors.length === 0)
      if (!dryRun) onImported()
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  const download = () => {
    const blob = new Blob([invitesCsv(report.users)], { type: 'text/csv;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `convites-${schoolId}.csv`
    a.click()
    URL.revokeObjectURL(url)
  }

  const summary = report ? summarizeImport(report) : null
  const done = report && !report.dry_run

  return (
    <div className="bo__import">
      <div className="bo__card">
        <p className="bo__muted">
          CSV separado por <code>;</code> ou <code>,</code>, salvo como UTF-8. <strong>turmas.csv</strong>: codigo, nome,
          serie, disciplina, professor. <strong>usuarios.csv</strong>: papel, nome, email, usuario, turmas (várias com{' '}
          <code>|</code>). Aluno sem e-mail nem usuário ganha usuário gerado.
        </p>
        <div className="bo__import-files">
          <FilePick label="turmas.csv" file={classes} onChange={changeFiles(setClasses)} />
          <FilePick label="usuarios.csv" file={users} onChange={changeFiles(setUsers)} />
        </div>
        <label className="bo__check">
          <input
            type="checkbox"
            checked={reissue}
            onChange={(e) => {
              setReissue(e.target.checked)
              setValidated(false)
            }}
          />
          Gerar link novo para quem ainda não definiu a senha (os links anteriores deixam de valer)
        </label>
        <div className="bo__import-actions">
          <button type="button" className="btn btn--ghost" disabled={busy || (!classes && !users)} onClick={() => run(true)}>
            {busy && !validated ? 'Validando…' : 'Validar'}
          </button>
          <button type="button" className="btn btn--primary" disabled={busy || !validated} onClick={() => run(false)}>
            {busy && validated ? 'Importando…' : 'Importar'}
          </button>
          {!validated && !done && (classes || users) && <span className="bo__muted">Valide antes de importar.</span>}
        </div>
      </div>

      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}

      {report?.errors.length > 0 && (
        <div className="bo__card bo__errors" role="alert">
          <strong>{report.errors.length} erro(s). Nada foi gravado.</strong>
          <ul>
            {report.errors.map((e, i) => (
              <li key={i}>
                {e.file}
                {e.line ? ` linha ${e.line}` : ''}: {e.message}
              </li>
            ))}
          </ul>
        </div>
      )}

      {report?.failure && (
        <p className="bo__alert" role="alert">
          A importação parou no meio: {report.failure}. Rode de novo: é seguro e completa o que faltou.
        </p>
      )}

      {summary && report.errors.length === 0 && (
        <div className="bo__card" data-testid="import-summary">
          <strong>{report.dry_run ? 'Validação ok. Nada foi gravado ainda.' : 'Importação concluída.'}</strong>
          <ul className="bo__summary">
            <li>Usuários: {fmtCounts(summary.users)}</li>
            <li>Turmas: {fmtCounts(summary.classes)}</li>
            <li>
              Matrículas {report.dry_run ? 'previstas' : 'novas'}: {summary.enrollments}
            </li>
            {done && <li>Convites gerados: {summary.invites}</li>}
          </ul>
          {done && summary.invites > 0 && (
            <div className="bo__warn">
              <p>Os links dão acesso às contas. Baixe agora: eles não aparecem de novo nesta tela.</p>
              <button type="button" className="btn btn--primary" onClick={download}>
                Baixar convites (.csv)
              </button>
            </div>
          )}
        </div>
      )}
    </div>
  )
}

function plural(n, one, many) {
  return `${n} ${n === 1 ? one : many}`
}

/** Seletor de arquivo com o visual do Didax (no lugar do "Escolher arquivo" do navegador). */
function FilePick({ label, file, onChange }) {
  return (
    <div className="bo__file">
      <span className="field__label">{label}</span>
      <label className="bo__filepick">
        <input type="file" accept=".csv,text/csv" onChange={onChange} aria-label={label} className="sr-only" />
        <span className="btn btn--ghost" aria-hidden="true">
          {file ? 'Trocar arquivo' : 'Escolher arquivo'}
        </span>
        <span className={file ? 'bo__filename' : 'bo__muted'}>{file ? file.name : 'Nenhum arquivo'}</span>
      </label>
    </div>
  )
}

function fmtCounts(m) {
  const parts = Object.entries(m).map(([k, v]) => `${v} ${k}`)
  return parts.length ? parts.join(', ') : 'nenhum'
}
