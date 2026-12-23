import { useState } from 'react'
import { schoolOpsApi, type LetramentoView, type SchoolModules } from '@/api/schoolOps'
import type { School } from '@/api/schools'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { ApiError, errorMessage } from '@/services/errors'
import { Async, Badge, Button, Card, ConfirmDialog, EmptyState, Field, useToast } from '@/ui'
import { formatNumber } from '@/utils/format'
import { ModulePicker } from '@/components/ModulePicker'
import { labelOf, modulesSummary, sameModules } from '@/utils/modules'
import { parseLimit } from '../profile'

const LETRAMENTO_PARTS = ['producao_textual', 'redacao_enem', 'fluencia_leitora']

/** Aba Módulos: recursos ligados (DIDAX-COM-004), limite de professores e Letramento. */
export function ModulesTab({ school, onChanged }: { school: School; onChanged: () => void }) {
  const state = useAsync(() => schoolOpsApi.modules(school.id), [school.id])
  return (
    <Async state={state}>
      {(m) => (
        <div className="stack">
          <ModulesCard schoolId={school.id} data={m} onSaved={(x) => (state.setData(x), onChanged())} onConflict={state.reload} />
          <div className="grid-2">
            <TeacherLimitCard schoolId={school.id} data={m} onSaved={(x) => (state.setData(x), onChanged())} />
          </div>
          {m.modules.some((x) => LETRAMENTO_PARTS.includes(x)) ? <LetramentoCard schoolId={school.id} /> : null}
        </div>
      )}
    </Async>
  )
}

/** O que some da escola (sem apagar) quando cada recurso sai (MD-42). */
function hiddenNotes(removed: string[], h: SchoolModules['hidden']): string[] {
  const out: string[] = []
  if (removed.includes('materiais') && h.materials) out.push(`${formatNumber(h.materials)} materiais`)
  if (removed.includes('quiz_ao_vivo') && (h.quizzes || h.open_live_sessions))
    out.push(`${formatNumber(h.quizzes)} quizzes (as ${formatNumber(h.open_live_sessions)} partidas ao vivo abertas terminam já)`)
  if (removed.includes('familia_boletim') && h.guardian_links) out.push(`${formatNumber(h.guardian_links)} vínculos de responsáveis (o portal fecha)`)
  if (removed.some((m) => LETRAMENTO_WRITING.includes(m)) && h.literacy_activities) out.push(`${formatNumber(h.literacy_activities)} atividades de letramento`)
  return out
}

const LETRAMENTO_WRITING = ['producao_textual', 'redacao_enem']

function ModulesCard({ schoolId, data, onSaved, onConflict }: { schoolId: string; data: SchoolModules; onSaved: (m: SchoolModules) => void; onConflict: () => void }) {
  const canEdit = useCan('organizacoes.editar')
  const toast = useToast()
  const catalog = data.catalog ?? []
  const [sel, setSel] = useState<string[]>(data.modules)
  const [confirm, setConfirm] = useState(false)
  const [busy, setBusy] = useState(false)
  const changed = !sameModules(sel, data.modules)
  const removed = data.modules.filter((m) => !sel.includes(m))
  const added = sel.filter((m) => !data.modules.includes(m))
  const notes = hiddenNotes(removed, data.hidden)

  async function save() {
    setBusy(true)
    try {
      const r = await schoolOpsApi.setModules(schoolId, sel, data.version)
      onSaved(r)
      setSel(r.modules)
      toast.success('Recursos da escola atualizados.')
      setConfirm(false)
    } catch (e) {
      if (e instanceof ApiError && e.isConflict) {
        toast.error('Outra pessoa mudou os recursos agora há pouco. Recarregamos a tela; confira e salve de novo.')
        onConflict()
      } else toast.error(errorMessage(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card
      title="Recursos da escola"
      subtitle={`Hoje: ${modulesSummary(catalog, data.modules)}. Em geral vêm do contrato; mude aqui só para exceção.`}
      actions={
        canEdit && (
          <Button size="sm" variant="primary" disabled={!changed || !sel.length} onClick={() => setConfirm(true)}>
            Salvar recursos
          </Button>
        )
      }
    >
      <ModulePicker catalog={catalog} value={sel} onChange={setSel} disabled={!canEdit} error={canEdit && !sel.length ? 'A escola precisa de ao menos um recurso.' : undefined} />
      <p className="muted small">A mudança vale na hora nesta instância e em até {formatNumber(data.cache_seconds)} s nas demais.</p>
      {confirm && (
        <ConfirmDialog
          danger={removed.length > 0}
          title="Alterar recursos da escola"
          confirmLabel="Salvar recursos"
          busy={busy}
          onClose={() => setConfirm(false)}
          onConfirm={() => void save()}
          message={
            <div className="stack stack--sm">
              <p>Fica: {modulesSummary(catalog, sel)}.</p>
              {added.length > 0 && <p>Entra: {added.map((m) => labelOf(catalog, m)).join(', ')}.</p>}
              {removed.length > 0 && <p>Sai: {removed.map((m) => labelOf(catalog, m)).join(', ')}.</p>}
              {notes.length > 0 && <p className="notice notice--warn">Somem da escola (sem apagar; voltam se o recurso voltar): {notes.join('; ')}.</p>}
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
    <Card title="Letramento" subtitle="Quantos e quais professores usam o Letramento, e a liberação do Letramento na escola.">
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
        <dt>Letramento na escola</dt>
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
              void act('writing', () => schoolOpsApi.setLiteracyWriting(schoolId, !view.writing_enabled), view.writing_enabled ? 'Letramento desligado na escola.' : 'Letramento liberado na escola.')
            }
          >
            {view.writing_enabled ? 'Desligar Letramento' : 'Liberar Letramento'}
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
