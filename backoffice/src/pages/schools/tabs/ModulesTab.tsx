import { useState } from 'react'
import { schoolOpsApi, type LetramentoView, type SchoolModules } from '@/api/schoolOps'
import type { School } from '@/api/schools'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { ApiError, errorMessage } from '@/services/errors'
import { Async, Badge, Button, Card, ConfirmDialog, EmptyState, Field, useToast } from '@/ui'
import { formatNumber } from '@/utils/format'
import { MODULE_LABELS, parseLimit } from '../profile'

const ALL_MODULES = ['gestao', 'fluencia']

const MODULE_HINTS: Record<string, string> = {
  gestao: 'Materiais, quiz ao vivo, diagnóstico, intervenções, portal dos responsáveis, frequência e boletim.',
  fluencia: 'Letramento: produção textual e fluência leitora.',
}

/** Aba Módulos: módulos ligados, limite de professores e Letramento. */
export function ModulesTab({ school, onChanged }: { school: School; onChanged: () => void }) {
  const state = useAsync(() => schoolOpsApi.modules(school.id), [school.id])
  return (
    <Async state={state}>
      {(m) => (
        <div className="stack">
          <div className="grid-2">
            <ModulesCard schoolId={school.id} data={m} onSaved={(x) => (state.setData(x), onChanged())} onConflict={state.reload} />
            <TeacherLimitCard schoolId={school.id} data={m} onSaved={(x) => (state.setData(x), onChanged())} />
          </div>
          {m.modules.includes('fluencia') ? <LetramentoCard schoolId={school.id} /> : null}
        </div>
      )}
    </Async>
  )
}

function ModulesCard({ schoolId, data, onSaved, onConflict }: { schoolId: string; data: SchoolModules; onSaved: (m: SchoolModules) => void; onConflict: () => void }) {
  const canEdit = useCan('organizacoes.editar')
  const toast = useToast()
  const [sel, setSel] = useState<string[]>(data.modules)
  const [confirm, setConfirm] = useState(false)
  const [busy, setBusy] = useState(false)
  const changed = sel.slice().sort().join() !== data.modules.slice().sort().join()
  const removed = data.modules.filter((m) => !sel.includes(m))
  const h = data.hidden

  async function save() {
    setBusy(true)
    try {
      const r = await schoolOpsApi.setModules(schoolId, ALL_MODULES.filter((m) => sel.includes(m)), data.version)
      onSaved(r)
      setSel(r.modules)
      toast.success('Módulos atualizados.')
      setConfirm(false)
    } catch (e) {
      if (e instanceof ApiError && e.isConflict) {
        toast.error('Outra pessoa mudou os módulos agora há pouco. Recarregamos a tela; confira e salve de novo.')
        onConflict()
      } else toast.error(errorMessage(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card
      title="Módulos contratados"
      subtitle="O Core está sempre incluído."
      actions={
        canEdit && (
          <Button size="sm" variant="primary" disabled={!changed} onClick={() => setConfirm(true)}>
            Salvar módulos
          </Button>
        )
      }
    >
      <div className="stack stack--sm">
        {ALL_MODULES.map((m) => (
          <div key={m}>
            <label className="check">
              <input
                type="checkbox"
                checked={sel.includes(m)}
                disabled={!canEdit}
                onChange={(e) => setSel((x) => (e.target.checked ? [...x, m] : x.filter((y) => y !== m)))}
              />
              {MODULE_LABELS[m] ?? m}
            </label>
            <span className="cell-sub">{MODULE_HINTS[m]}</span>
          </div>
        ))}
      </div>
      <p className="muted small">A mudança vale na hora nesta instância e em até {formatNumber(data.cache_seconds)} s nas demais.</p>
      {confirm && (
        <ConfirmDialog
          danger={removed.length > 0}
          title="Alterar módulos"
          confirmLabel="Salvar módulos"
          busy={busy}
          onClose={() => setConfirm(false)}
          onConfirm={() => void save()}
          message={
            <div className="stack stack--sm">
              <p>
                Fica: Core{sel.length ? ` + ${ALL_MODULES.filter((m) => sel.includes(m)).map((m) => MODULE_LABELS[m]).join(' + ')}` : ''}.
              </p>
              {removed.includes('gestao') && (
                <p className="notice notice--warn">
                  Sem o Gestão, somem da escola (sem apagar): {formatNumber(h.materials)} materiais, {formatNumber(h.quizzes)} quizzes,{' '}
                  {formatNumber(h.open_live_sessions)} sessões ao vivo abertas e {formatNumber(h.guardian_links)} vínculos de responsáveis.
                </p>
              )}
              {removed.includes('fluencia') && (
                <p className="notice notice--warn">Sem o Letramento, somem da escola (sem apagar) {formatNumber(h.literacy_activities)} atividades de letramento.</p>
              )}
              <p className="muted">O contrato não muda; confira se ele está coerente. A ação fica na auditoria.</p>
            </div>
          }
        />
      )}
    </Card>
  )
}

function TeacherLimitCard({ schoolId, data, onSaved }: { schoolId: string; data: SchoolModules; onSaved: (m: SchoolModules) => void }) {
  const canEdit = useCan('organizacoes.editar')
  const toast = useToast()
  const [text, setText] = useState(String(data.teacher_limit))
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)
  const occupied = data.teachers_active + data.teachers_pending
  const value = parseLimit(text)

  async function save() {
    if (value === null) return setError('Informe um número inteiro de 0 a 100.000 (0 = sem limite).')
    setError(undefined)
    setBusy(true)
    try {
      onSaved(await schoolOpsApi.setTeacherLimit(schoolId, value))
      toast.success('Limite de professores atualizado.')
    } catch (e) {
      setError(errorMessage(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card title="Limite de professores" subtitle="Ocupam vaga os professores ativos e os que aguardam senha.">
      <dl className="dl">
        <dt>Ocupadas</dt>
        <dd>
          {formatNumber(occupied)} ({formatNumber(data.teachers_active)} ativos, {formatNumber(data.teachers_pending)} aguardando senha)
        </dd>
        <dt>Limite atual</dt>
        <dd>{data.teacher_limit ? formatNumber(data.teacher_limit) : 'Sem limite'}</dd>
      </dl>
      {canEdit && (
        <form
          className="stack stack--sm"
          noValidate
          aria-label="Limite de professores"
          onSubmit={(e) => {
            e.preventDefault()
            void save()
          }}
        >
          <Field label="Novo limite" hint="0 = sem limite. Abaixo do ocupado, ninguém perde acesso, mas a escola não convida mais." error={error}>
            <input className="input" inputMode="numeric" value={text} onChange={(e) => setText(e.target.value)} />
          </Field>
          {value !== null && value > 0 && value < occupied && <p className="notice notice--warn">O novo limite fica abaixo das {formatNumber(occupied)} vagas ocupadas.</p>}
          <div>
            <Button type="submit" variant="primary" size="sm" busy={busy} disabled={value === data.teacher_limit}>
              Salvar limite
            </Button>
          </div>
        </form>
      )}
    </Card>
  )
}

function LetramentoCard({ schoolId }: { schoolId: string }) {
  const state = useAsync(() => schoolOpsApi.letramento(schoolId), [schoolId])
  return (
    <Card title="Letramento" subtitle="Quantos e quais professores usam o Letramento, e a Produção Textual.">
      <Async state={state}>{(v) => <LetramentoEditor schoolId={schoolId} view={v} onSaved={state.setData} />}</Async>
    </Card>
  )
}

function LetramentoEditor({ schoolId, view, onSaved }: { schoolId: string; view: LetramentoView; onSaved: (v: LetramentoView) => void }) {
  const canEdit = useCan('organizacoes.editar')
  const toast = useToast()
  const [limitText, setLimitText] = useState(String(view.limit))
  const [chosen, setChosen] = useState<string[]>(view.teachers.filter((t) => t.chosen).map((t) => t.id))
  const [busy, setBusy] = useState<string>()
  const [limitError, setLimitError] = useState<string>()
  const limit = parseLimit(limitText)
  const chosenChanged = chosen.slice().sort().join() !== view.teachers.filter((t) => t.chosen).map((t) => t.id).sort().join()

  async function act(key: string, fn: () => Promise<LetramentoView>, ok: string) {
    setBusy(key)
    try {
      const v = await fn()
      onSaved(v)
      setChosen(v.teachers.filter((t) => t.chosen).map((t) => t.id))
      toast.success(ok)
    } catch (e) {
      toast.error(errorMessage(e))
    } finally {
      setBusy(undefined)
    }
  }

  return (
    <div className="stack">
      <dl className="dl">
        <dt>Professores com Letramento</dt>
        <dd>
          <span className="row">
            {formatNumber(view.chosen)} de {view.limit ? formatNumber(view.limit) : 'todos'}
            {view.over_limit && <Badge tone="warn">Acima do limite</Badge>}
          </span>
        </dd>
        <dt>Produção Textual</dt>
        <dd>
          <Badge tone={view.writing_enabled ? 'ok' : 'neutral'}>{view.writing_enabled ? 'Liberada' : 'Desligada'}</Badge>
        </dd>
      </dl>
      {canEdit && (
        <div className="row">
          <Field label="Limite de professores no Letramento" hint="0 = todos os professores." error={limitError}>
            <input className="input" inputMode="numeric" value={limitText} onChange={(e) => setLimitText(e.target.value)} />
          </Field>
          <Button
            size="sm"
            busy={busy === 'limit'}
            disabled={limit === view.limit}
            onClick={() => {
              if (limit === null) return setLimitError('Número inteiro, 0 ou mais.')
              setLimitError(undefined)
              void act('limit', () => schoolOpsApi.setFluencyLimit(schoolId, limit), 'Limite do Letramento atualizado.')
            }}
          >
            Salvar limite
          </Button>
          <Button
            size="sm"
            variant={view.writing_enabled ? 'danger' : 'primary'}
            busy={busy === 'writing'}
            onClick={() =>
              void act('writing', () => schoolOpsApi.setLiteracyWriting(schoolId, !view.writing_enabled), view.writing_enabled ? 'Produção Textual desligada.' : 'Produção Textual liberada.')
            }
          >
            {view.writing_enabled ? 'Desligar Produção Textual' : 'Liberar Produção Textual'}
          </Button>
        </div>
      )}
      {view.teachers.length === 0 ? (
        <EmptyState title="Nenhum professor na escola" />
      ) : (
        <fieldset className="stack stack--sm" disabled={!canEdit}>
          <legend className="strong">Professores com acesso</legend>
          {view.teachers.map((t) => (
            <label key={t.id} className="check">
              <input type="checkbox" checked={chosen.includes(t.id)} onChange={(e) => setChosen((x) => (e.target.checked ? [...x, t.id] : x.filter((y) => y !== t.id)))} />
              <span>
                {t.name}
                <span className="cell-sub">
                  {[t.email, t.portuguese ? 'Língua Portuguesa' : '', t.pending ? 'aguardando senha' : ''].filter(Boolean).join(' · ')}
                </span>
              </span>
            </label>
          ))}
          {canEdit && (
            <div>
              <Button
                size="sm"
                variant="primary"
                busy={busy === 'teachers'}
                disabled={!chosenChanged}
                onClick={() => void act('teachers', () => schoolOpsApi.setLetramentoTeachers(schoolId, chosen), 'Professores do Letramento atualizados.')}
              >
                Salvar professores
              </Button>
            </div>
          )}
        </fieldset>
      )}
    </div>
  )
}
