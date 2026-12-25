import { useMemo, useState } from 'react'

import { listClasses } from '../api/classes.js'
import { anonymizeStudent, deleteStudent, downloadStudentData, getPrivacyCatalog } from '../api/privacy.js'
import { useAsync } from '../hooks/useAsync.js'
import { FATE_LABEL, confirmMatches, erasurePlan, erasureSummary, isAnonymized } from '../lib/privacy.js'
import { PanelError, PanelLoading } from './PanelState.jsx'
import { Banner, Modal } from './ui.jsx'
import './StudentPrivacy.css'

/**
 * Dados de alunos (F4-03, LGPD art. 18), só para a administração da escola:
 * exportar os dados de um aluno, anonimizar (aluno com histórico escolar) ou
 * excluir o cadastro (sem histórico, cadastro por engano), e o registro de
 * finalidade e base legal de cada categoria de dado.
 */
export default function StudentPrivacy() {
  const catalog = useAsync((signal) => getPrivacyCatalog(signal), { deps: [] })
  const classes = useAsync((signal) => listClasses(signal, { archived: true, year: 'all' }), { deps: [] })
  const [classId, setClassId] = useState('')
  const [action, setAction] = useState(null) // { mode, student, className }
  const [feedback, setFeedback] = useState(null)
  const [busy, setBusy] = useState('')

  const list = classes.data?.items ?? []
  const klass = list.find((c) => c.id === classId) ?? null
  const students = useMemo(() => [...(klass?.students ?? [])].sort((a, b) => a.name.localeCompare(b.name, 'pt-BR')), [klass])

  const onExport = async (st) => {
    setBusy(st.id)
    setFeedback(null)
    try {
      const file = await downloadStudentData(st.id)
      setFeedback({ tone: 'success', text: `Dados de ${st.name} baixados em ${file}. A exportação ficou registrada no histórico.` })
    } catch (err) {
      setFeedback({ tone: 'error', text: err?.message || 'Não foi possível exportar os dados.' })
    } finally {
      setBusy('')
    }
  }

  const onDone = (result) => {
    setAction(null)
    setFeedback({ tone: 'success', text: erasureSummary(result) })
    classes.reload()
  }

  return (
    <div className="privacy">
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)} autoCloseMs={0}>{feedback.text}</Banner>}

      <section className="settings-group" aria-labelledby="privacy-students">
        <h2 className="settings-group__title" id="privacy-students">Pedidos dos alunos e das famílias</h2>
        <p className="privacy__hint">
          Escolha a turma e o aluno. <strong>Exportar</strong> baixa tudo o que o Didax guarda dele (LGPD, art. 18).
          {' '}<strong>Anonimizar</strong> apaga os dados pessoais e mantém notas, frequência e boletim sob um código, para a escola não perder o registro da vida escolar.
          {' '}<strong>Excluir cadastro</strong> só vale para aluno sem nenhum registro, como um cadastro feito por engano.
        </p>
        {classes.loading && !classes.data && <PanelLoading rows={2} />}
        {classes.error && <PanelError error={classes.error} onRetry={classes.reload} />}
        {classes.data && (
          <label className="privacy__filter">
            <span>Turma</span>
            <select className="module-select" value={classId} onChange={(e) => setClassId(e.target.value)} data-testid="privacy-class">
              <option value="">Escolha a turma</option>
              {list.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
            </select>
          </label>
        )}
        {klass && (students.length === 0 ? (
          <p className="privacy__hint">Nenhum aluno nesta turma.</p>
        ) : (
          <div className="reports-table__wrap">
            <table className="reports-table privacy__table" data-testid="privacy-students">
              <thead>
                <tr>
                  <th scope="col">Aluno</th>
                  <th scope="col">E-mail</th>
                  <th scope="col"><span className="sr-only">Ações</span></th>
                </tr>
              </thead>
              <tbody>
                {students.map((st) => (
                  <tr key={st.id} data-student={st.id}>
                    <th scope="row">
                      {st.name}
                      {isAnonymized(st.name) && <span className="privacy__tag">anonimizado</span>}
                    </th>
                    <td data-label="E-mail">{st.email || '—'}</td>
                    <td data-label="Ações">
                      <div className="privacy__actions">
                        <button type="button" className="btn btn--ghost" disabled={busy === st.id} onClick={() => onExport(st)}>
                          {busy === st.id ? 'Exportando…' : 'Exportar dados'}
                        </button>
                        {!isAnonymized(st.name) && (
                          <button type="button" className="btn btn--ghost" onClick={() => setAction({ mode: 'anonymize', student: st, className: klass.name })}>
                            Anonimizar
                          </button>
                        )}
                        <button type="button" className="btn btn--ghost privacy__danger" onClick={() => setAction({ mode: 'delete', student: st, className: klass.name })}>
                          Excluir cadastro
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ))}
      </section>

      <section className="settings-group" aria-labelledby="privacy-catalog">
        <h2 className="settings-group__title" id="privacy-catalog">Finalidade e base legal</h2>
        {catalog.loading && !catalog.data && <PanelLoading rows={3} />}
        {catalog.error && <PanelError error={catalog.error} onRetry={catalog.reload} />}
        {catalog.data && <Catalog data={catalog.data} />}
      </section>

      {action && (
        <EraseModal action={action} catalog={catalog.data} onClose={() => setAction(null)} onDone={onDone} />
      )}
    </div>
  )
}

function Catalog({ data }) {
  return (
    <>
      {data.legal_review_pending && (
        <p className="privacy__review" role="note" data-testid="privacy-review">
          Rascunho técnico (versão {data.version}): as bases legais precisam da revisão do jurídico ou do encarregado de dados (DPO) da escola antes de valer como registro oficial de tratamento.
        </p>
      )}
      <div className="reports-table__wrap">
        <table className="reports-table privacy__table privacy__catalog" data-testid="privacy-catalog">
          <thead>
            <tr>
              <th scope="col">Categoria</th>
              <th scope="col">Finalidade</th>
              <th scope="col">Base legal</th>
              <th scope="col">Retenção</th>
              <th scope="col">Ao anonimizar</th>
            </tr>
          </thead>
          <tbody>
            {data.categories.map((c) => (
              <tr key={c.id}>
                <th scope="row">{c.name}<span className="privacy__sub">{c.data}</span></th>
                <td data-label="Finalidade">{c.purpose}</td>
                <td data-label="Base legal">{c.legal_base}</td>
                <td data-label="Retenção">{c.retention}</td>
                <td data-label="Ao anonimizar"><span className={`privacy__fate privacy__fate--${c.on_erasure}`}>{FATE_LABEL[c.on_erasure] ?? c.on_erasure}</span></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </>
  )
}

function EraseModal({ action, catalog, onClose, onDone }) {
  const { mode, student, className } = action
  const [typed, setTyped] = useState('')
  const [error, setError] = useState('')
  const [sending, setSending] = useState(false)
  const plan = erasurePlan(catalog)
  const ok = confirmMatches(typed, student.name)
  const anonymize = mode === 'anonymize'

  const submit = async (e) => {
    e.preventDefault()
    if (!ok || sending) return
    setSending(true)
    setError('')
    try {
      const result = anonymize ? await anonymizeStudent(student.id, typed) : await deleteStudent(student.id, typed)
      onDone(result)
    } catch (err) {
      setError(err?.message || 'Não foi possível concluir.')
      setSending(false)
    }
  }

  return (
    <Modal title={anonymize ? `Anonimizar ${student.name}` : `Excluir o cadastro de ${student.name}`} onClose={onClose}
      footer={(
        <>
          <button type="button" className="btn btn--ghost" onClick={onClose}>Cancelar</button>
          <button type="submit" form="privacy-erase" className="btn btn--primary privacy__confirm" disabled={!ok || sending}>
            {sending ? 'Processando…' : anonymize ? 'Anonimizar definitivamente' : 'Excluir definitivamente'}
          </button>
        </>
      )}>
      <form id="privacy-erase" className="privacy__modal" onSubmit={submit} data-testid="privacy-modal">
        {anonymize ? (
          <>
            <p>O nome de <strong>{student.name}</strong> ({className}) vira um código anônimo em todo o Didax. Não dá para desfazer.</p>
            <div className="privacy__plan">
              <div><h3>Apagado</h3><ul>{plan.erased.map((n) => <li key={n}>{n}</li>)}</ul></div>
              <div><h3>Mantido sob o código</h3><ul>{plan.kept.map((n) => <li key={n}>{n}</li>)}</ul></div>
            </div>
            <p className="privacy__hint">Exporte os dados antes, se a família pediu uma cópia.</p>
          </>
        ) : (
          <p>
            Tira <strong>{student.name}</strong> de todas as turmas e apaga a conta de acesso. Só é possível se o aluno não tem nenhuma correção,
            chamada, leitura, redação ou boletim; se tiver, use <strong>Anonimizar</strong>. Não dá para desfazer.
          </p>
        )}
        <label className="privacy__type">
          <span>Para confirmar, digite o nome do aluno: <strong>{student.name}</strong></span>
          <input className="module-input" value={typed} onChange={(e) => setTyped(e.target.value)} autoComplete="off" autoFocus data-testid="privacy-confirm" />
        </label>
        {error && <p className="privacy__error" role="alert">{error}</p>}
      </form>
    </Modal>
  )
}
