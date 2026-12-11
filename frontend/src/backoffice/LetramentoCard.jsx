import { useCallback, useEffect, useId, useState } from 'react'

import LetramentoTeachers from '../components/LetramentoTeachers.jsx'
import { getSchoolLetramento, getSchoolLiteracyAgreement, setSchoolFluencyLimit, setSchoolLetramentoTeachers, setSchoolLiteracyWriting } from './api.js'
import { agreementSummary } from './format.js'
import { useConfirm } from './Confirm.jsx'

/**
 * Letramento por professor no backoffice: quantos professores o contrato
 * cobre (0 = todos, como antes) e quais têm o módulo. A escola também
 * escolhe, em Turmas; o limite só a equipe Didax muda.
 */
export default function LetramentoCard({ schoolId }) {
  const uid = useId()
  const confirm = useConfirm()
  const [view, setView] = useState(null)
  const [limit, setLimit] = useState('')
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(false)
  const [picking, setPicking] = useState(false)

  const apply = (v) => {
    setView(v)
    setLimit(String(v.limit))
  }
  useEffect(() => {
    getSchoolLetramento(schoolId)
      .then(apply)
      .catch((err) => setError(err.message))
  }, [schoolId])

  const load = useCallback(() => getSchoolLetramento(schoolId), [schoolId])
  const save = useCallback((ids) => setSchoolLetramentoTeachers(schoolId, ids), [schoolId])

  if (error && !view)
    return (
      <p className="bo__alert" role="alert">
        {error}
      </p>
    )
  if (!view) return null

  const n = Number(limit)
  const valid = /^\d+$/.test(limit) && n <= 100000
  const changed = valid && n !== view.limit

  const submit = async (e) => {
    e.preventDefault()
    if (!changed) return
    // Ligar o limite com ninguém escolhido tira a criação de tarefas de todos.
    if (view.limit === 0 && n > 0 && view.chosen === 0) {
      const ok = await confirm({
        title: `Limitar o Letramento a ${n} ${n === 1 ? 'professor' : 'professores'}?`,
        message: 'Até alguém escolher quais, nenhum professor da escola cria tarefas de fluência. As tarefas já publicadas continuam com os alunos.',
        confirmLabel: 'Limitar',
      })
      if (!ok) return
    }
    setBusy(true)
    setError('')
    setNotice('')
    try {
      apply(await setSchoolFluencyLimit(schoolId, n))
      setNotice(n === 0 ? 'Agora todos os professores têm o Letramento.' : 'Limite salvo.')
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  // Feature flag da Produção Textual (SPEC-023 D-07): respeita o contrato,
  // então só liga com o Letramento na escola.
  const toggleWriting = async (on) => {
    // Desligar tira o módulo da escola inteira na hora: confirma nos dois sentidos.
    const ok = await confirm(
      on
        ? {
            title: 'Liberar o Letramento para esta escola?',
            message: 'Professores, alunos, coordenação e direção passam a ver o item Letramento (Produção Textual, Fluência Leitora, Redação ENEM e Evolução) na próxima vez que abrirem o app.',
            confirmLabel: 'Liberar',
          }
        : {
            title: 'Desligar o Letramento desta escola?',
            message: 'O item Letramento some do menu de todos na escola e as rotas passam a recusar acesso. Nada é apagado: ao religar, propostas, produções, correções e intervenções voltam como estavam.',
            confirmLabel: 'Desligar',
            tone: 'danger',
          },
    )
    if (!ok) return
    setBusy(true)
    setError('')
    setNotice('')
    try {
      apply(await setSchoolLiteracyWriting(schoolId, on))
      setNotice(on ? 'Letramento liberado.' : 'Letramento desligado.')
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  const summary =
    view.limit === 0
      ? 'Todos os professores da escola têm o Letramento.'
      : `${view.chosen} de ${view.limit} escolhidos${view.over_limit ? ': acima do limite, a escola precisa desmarcar alguém' : ''}.`

  return (
    <section className="bo__card bo-letr" aria-labelledby={`${uid}-title`}>
      <h2 id={`${uid}-title`} className="bo-section__title">
        Letramento
      </h2>
      <p className="bo-section__sub">O contrato pode cobrir só parte dos professores, em geral os de Língua Portuguesa. A direção e a coordenação também escolhem quem tem, em Turmas.</p>
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      {notice && (
        <p className="bo__ok" role="status">
          {notice}
        </p>
      )}
      <div className="bo-letr__row bo-letr__row--stack">
        <label className="bo-letr__flag" htmlFor={`${uid}-writing`}>
          <input
            id={`${uid}-writing`}
            type="checkbox"
            checked={Boolean(view.writing_enabled)}
            disabled={busy || (!view.enabled && !view.writing_enabled)}
            onChange={(e) => toggleWriting(e.target.checked)}
            aria-describedby={`${uid}-writing-note`}
          />
          <span>Letramento liberado</span>
        </label>
        <span id={`${uid}-writing-note`} className="field__hint">
          {view.enabled ? 'Feature flag desta escola: liga quando a escola estiver pronta para usar.' : 'Ligue o módulo Letramento da escola antes de liberar.'}
        </span>
      </div>
      <form className="bo-letr__row bo-letr__row--field" onSubmit={submit} noValidate>
        <div className={`field${valid ? '' : ' field--error'}`}>
          <label className="field__label" htmlFor={`${uid}-limit`}>
            Professores com Letramento
          </label>
          <input id={`${uid}-limit`} className="input" inputMode="numeric" value={limit} onChange={(e) => setLimit(e.target.value.replace(/\D/g, '').slice(0, 6))} aria-describedby={`${uid}-note`} />
          <span id={`${uid}-note`} className={valid ? 'field__hint' : 'field__error'}>
            {valid ? '0 = todos os professores.' : 'Use um número de 0 a 100.000.'}
          </span>
        </div>
        <button type="submit" className="btn btn--ghost" disabled={busy || !changed}>
          {busy ? 'Salvando…' : 'Salvar limite'}
        </button>
      </form>
      <div className="bo-letr__row">
        <p className={view.over_limit ? 'bo-letr__summary bo-letr__summary--over' : 'bo-letr__summary'}>{summary}</p>
        {view.limit > 0 && (
          <button type="button" className="btn btn--primary" onClick={() => setPicking(true)}>
            Escolher professores
          </button>
        )}
      </div>
      {view.writing_enabled && <Agreement schoolId={schoolId} />}
      {picking && <LetramentoTeachers load={load} save={save} onSaved={apply} onClose={() => setPicking(false)} />}
    </section>
  )
}

/**
 * Concordância entre a correção da IA e a publicada pelo professor (OB-03).
 * Publicar sem mexer conta como concordância: a taxa é um teto.
 */
function Agreement({ schoolId }) {
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  useEffect(() => {
    getSchoolLiteracyAgreement(schoolId)
      .then(setData)
      .catch((err) => setError(err.message))
  }, [schoolId])
  if (error) return <p className="field__hint">Concordância indisponível: {error}</p>
  if (!data) return null
  return (
    <div className="bo-letr__row">
      <p className="bo-letr__summary">{agreementSummary(data)}</p>
    </div>
  )
}
