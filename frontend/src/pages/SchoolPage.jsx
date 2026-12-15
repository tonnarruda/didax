import { useState } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'

import * as schoolApi from '../api/school.js'
import { useSession } from '../app/session.jsx'
import { useResource } from '../app/useResource.js'
import { PageHeader } from '../components/shell/PageHeader.jsx'
import { Badge, Banner, Button, Confirm, DataTable, Field, Menu, Modal, PanelState, Tabs } from '../components/ui'
import { cnpjDigits, formatCNPJ, validCNPJ } from '../lib/cnpj.js'
import { describeError } from '../lib/errors.js'
import './SchoolPage.css'

const loadSchool = (api, signal) => schoolApi.currentSchool(api, { signal })
const loadYears = (api, signal) => schoolApi.listYears(api, { signal })

export const schoolStatus = {
  ACTIVE: ['Ativa', 'success'],
  PAST_DUE: ['Pagamento em atraso', 'warning'],
  SUSPENDED: ['Suspensa', 'danger'],
  CANCELED: ['Cancelada', 'danger'],
}

export const yearStatus = {
  DRAFT: ['Em preparação', 'neutral'],
  ACTIVE: ['Ativo', 'success'],
  CLOSED: ['Encerrado', 'neutral'],
}

/** Escola (SPEC-005 FR-84, FR-86): dados e anos letivos. Só a direção altera. */
export default function SchoolPage() {
  const { pathname } = useLocation()
  const navigate = useNavigate()
  const tab = pathname.startsWith('/escola/anos') ? 'anos' : 'dados'
  return (
    <>
      <PageHeader title="Escola" />
      <Tabs
        label="Escola"
        active={tab}
        onChange={(id) => navigate(id === 'anos' ? '/escola/anos' : '/escola')}
        tabs={[
          { id: 'dados', label: 'Dados da escola' },
          { id: 'anos', label: 'Anos letivos' },
        ]}
      >
        {tab === 'dados' ? <SchoolData /> : <Years />}
      </Tabs>
    </>
  )
}

function SchoolData() {
  const s = useSession()
  const school = useResource(loadSchool)
  const [form, setForm] = useState(null)
  const [error, setError] = useState(null)
  const [saved, setSaved] = useState(false)
  const [busy, setBusy] = useState(false)
  const admin = s.role === 'SCHOOL_ADMIN'

  if (school.loading && !school.data) return <PanelState kind="loading" title="Carregando a escola" />
  if (school.error) return <PanelState kind="error" title="Não deu para carregar a escola." action={<Button onClick={school.retry}>Tentar de novo</Button>} />

  const data = school.data
  const values = form ?? { name: data.name, document: formatCNPJ(data.document ?? '') }
  const [statusText, statusTone] = schoolStatus[data.status] ?? [data.status, 'neutral']
  const docDigits = cnpjDigits(values.document)
  const localErrors = {
    name: values.name.trim().length < 2 ? 'Use pelo menos 2 caracteres.' : '',
    document: docDigits && !validCNPJ(docDigits) ? 'CNPJ inválido. Confira os números.' : '',
  }
  const fields = { ...(error?.fields ?? {}) }
  const changed = values.name.trim() !== data.name || docDigits !== (data.document ?? '')

  const submit = async (e) => {
    e.preventDefault()
    if (localErrors.name || localErrors.document) {
      setError({ fields: {} })
      return
    }
    setBusy(true)
    setError(null)
    setSaved(false)
    try {
      const patch = {}
      if (values.name.trim() !== data.name) patch.name = values.name.trim()
      if (docDigits !== (data.document ?? '')) patch.document = docDigits
      const updated = await schoolApi.updateSchool(s.api, patch)
      school.setData(updated)
      s.renameSchool(updated.id, updated.name)
      setForm(null)
      setSaved(true)
    } catch (err) {
      setError(describeError(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className="school__form" onSubmit={submit} noValidate>
      <div className="school__status">
        <span className="school__status-label">Situação da escola</span>
        <Badge tone={statusTone}>{statusText}</Badge>
      </div>
      {data.status !== 'ACTIVE' && (
        <Banner tone="warning" title="A assinatura da escola não está ativa.">
          Convites, reativações e a IA ficam bloqueados. Fale com a equipe Didax.
        </Banner>
      )}
      {saved && <Banner tone="success" title="Dados salvos." />}
      {error?.title && error.kind !== 'invalid' && (
        <Banner tone={error.tone} title={error.title}>
          {error.message}
        </Banner>
      )}
      <Field
        label="Nome da escola"
        value={values.name}
        disabled={!admin}
        error={(error && localErrors.name) || fields.name}
        onChange={(e) => (setForm({ ...values, name: e.target.value }), setSaved(false))}
      />
      <Field
        label="CNPJ"
        hint="Opcional."
        inputMode="numeric"
        value={values.document}
        disabled={!admin}
        error={(error && localErrors.document) || fields.document}
        onChange={(e) => (setForm({ ...values, document: formatCNPJ(e.target.value) }), setSaved(false))}
      />
      {admin ? (
        <div className="school__actions">
          <Button type="submit" variant="primary" loading={busy} disabled={!changed}>
            Salvar
          </Button>
        </div>
      ) : (
        <p className="school__readonly">Só a direção altera os dados da escola.</p>
      )}
    </form>
  )
}

function Years() {
  const s = useSession()
  const years = useResource(loadYears)
  const [creating, setCreating] = useState(false)
  const [pending, setPending] = useState(null) // {year, action}
  const [busy, setBusy] = useState(false)
  const [notice, setNotice] = useState(null)
  const admin = s.role === 'SCHOOL_ADMIN'

  const run = async () => {
    setBusy(true)
    try {
      const fn = pending.action === 'activate' ? schoolApi.activateYear : schoolApi.closeYear
      await fn(s.api, pending.year.id)
      setNotice({ tone: 'success', title: pending.action === 'activate' ? `${pending.year.year} é o ano letivo ativo.` : `${pending.year.year} foi encerrado.` })
      years.retry()
    } catch (err) {
      const d = describeError(err)
      setNotice({ tone: d.tone, title: d.title, message: d.message })
    } finally {
      setBusy(false)
      setPending(null)
    }
  }

  if (years.loading && !years.data) return <PanelState kind="loading" title="Carregando os anos letivos" />
  if (years.error) return <PanelState kind="error" title="Não deu para carregar os anos letivos." action={<Button onClick={years.retry}>Tentar de novo</Button>} />

  const items = years.data?.items ?? []
  const columns = [
    { key: 'year', label: 'Ano', primary: true, render: (y) => y.year },
    {
      key: 'status',
      label: 'Situação',
      render: (y) => {
        const [text, tone] = yearStatus[y.status] ?? [y.status, 'neutral']
        return <Badge tone={tone}>{text}</Badge>
      },
    },
  ]
  if (admin) {
    columns.push({
      key: 'actions',
      label: '',
      align: 'end',
      render: (y) => {
        const actions = y.status === 'DRAFT' ? [{ label: 'Tornar ativo', onSelect: () => setPending({ year: y, action: 'activate' }) }] : y.status === 'ACTIVE' ? [{ label: 'Encerrar ano', danger: true, onSelect: () => setPending({ year: y, action: 'close' }) }] : []
        return actions.length ? <Menu label={`Ações do ano ${y.year}`} items={actions} /> : null
      },
    })
  }

  return (
    <div className="years">
      <div className="years__bar">
        <p className="years__hint">Turmas e planos ficam no ano letivo ativo. Só um ano fica ativo por vez; encerrar é definitivo.</p>
        {admin && (
          <Button icon="plus" onClick={() => setCreating(true)}>
            Abrir ano letivo
          </Button>
        )}
      </div>
      {notice && (
        <Banner tone={notice.tone} title={notice.title} action={<Button size="sm" variant="ghost" onClick={() => setNotice(null)}>Fechar</Button>}>
          {notice.message}
        </Banner>
      )}
      {items.length ? (
        <DataTable caption="Anos letivos" columns={columns} rows={items} rowKey={(y) => y.id} />
      ) : (
        <PanelState kind="empty" title="Nenhum ano letivo">Abra o primeiro ano letivo da escola.</PanelState>
      )}
      <Confirm
        open={Boolean(pending)}
        title={pending?.action === 'activate' ? `Tornar ${pending?.year.year} o ano ativo?` : `Encerrar ${pending?.year.year}?`}
        confirmLabel={pending?.action === 'activate' ? 'Tornar ativo' : 'Encerrar ano'}
        danger={pending?.action === 'close'}
        busy={busy}
        onCancel={() => setPending(null)}
        onConfirm={run}
      >
        {pending?.action === 'activate'
          ? 'Só dá para ativar se nenhum outro ano estiver ativo. Encerre o atual antes, se for o caso.'
          : 'Um ano encerrado não volta a ficar ativo.'}
      </Confirm>
      <NewYearModal
        open={creating}
        suggestion={Math.max(new Date().getFullYear(), ...items.map((y) => y.year + 1))}
        onClose={() => setCreating(false)}
        onCreated={(y) => {
          setCreating(false)
          setNotice({ tone: 'success', title: `${y.year} aberto em preparação.`, message: 'Torne-o ativo quando o ano começar.' })
          years.retry()
        }}
      />
    </div>
  )
}

function NewYearModal({ open, suggestion, onClose, onCreated }) {
  const s = useSession()
  const [year, setYear] = useState('')
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)
  const value = year === '' ? String(suggestion) : year

  const submit = async (e) => {
    e.preventDefault()
    const n = Number(value)
    if (!Number.isInteger(n) || n < 2000 || n > 2100) {
      setError({ kind: 'invalid', fields: { year: 'Use um ano entre 2000 e 2100.' } })
      return
    }
    setBusy(true)
    setError(null)
    try {
      const created = await schoolApi.createYear(s.api, n)
      setYear('')
      onCreated(created)
    } catch (err) {
      setError(describeError(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      open={open}
      title="Abrir ano letivo"
      description="O ano começa em preparação. Turmas novas entram no ano ativo."
      size="sm"
      onClose={() => (setError(null), setYear(''), onClose())}
      dismissable={!busy}
      footer={
        <>
          <Button onClick={onClose} disabled={busy}>
            Cancelar
          </Button>
          <Button variant="primary" type="submit" form="new-year" loading={busy}>
            Abrir ano
          </Button>
        </>
      }
    >
      <form id="new-year" className="school__form" onSubmit={submit} noValidate>
        {error?.title && error.kind !== 'invalid' && <Banner tone={error.tone} title={error.title}>{error.message}</Banner>}
        <Field label="Ano" type="number" inputMode="numeric" min="2000" max="2100" value={value} error={error?.fields?.year} onChange={(e) => setYear(e.target.value)} />
      </form>
    </Modal>
  )
}
