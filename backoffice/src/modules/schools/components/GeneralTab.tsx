import { useState } from 'react'
import { Button, Card, ConfirmDialog, StatusBadge, useToast } from '@/components'
import { useMutation } from '@/hooks/useMutation'
import { formatCNPJ, formatDate, formatNumber } from '@/utils/format'
import { schoolsApi } from '../services/api'
import type { School } from '../types'
import { FINANCE, MODULE_LABEL, ONBOARDING, SCHOOL_STATUS, lookup } from '../utils/labels'
import { maskCEP, maskPhone, profileFromSchool } from '../validations/schoolProfile'
import { SchoolForm } from './SchoolForm'

/** Aba Dados gerais: cadastro, situação e ativar/desativar (§3.2). */
export function GeneralTab({ school, onChange }: { school: School; onChange: (s: School) => void }) {
  const toast = useToast()
  const [editing, setEditing] = useState(false)
  const [confirming, setConfirming] = useState(false)
  const suspended = school.status !== 'active'

  const toggle = useMutation(() => (suspended ? schoolsApi.activate(school.id) : schoolsApi.suspend(school.id)), {
    success: suspended ? 'Escola reativada.' : 'Escola desativada.',
    onDone: (s) => {
      setConfirming(false)
      // A resposta de suspend/activate não traz as contagens: recarrega a escola inteira.
      schoolsApi.get(school.id).then(onChange, () => onChange({ ...school, status: s.status }))
    },
  })

  if (editing) {
    return (
      <Card title="Editar cadastro">
        <SchoolForm
          mode="edit"
          initial={profileFromSchool(school)}
          onCancel={() => setEditing(false)}
          onSubmit={async (profile) => {
            const updated = await schoolsApi.update(school.id, profile)
            onChange(updated)
            setEditing(false)
            toast.success('Cadastro salvo.')
          }}
        />
      </Card>
    )
  }

  const a = school.address ?? ({} as School['address'])
  const st = lookup(SCHOOL_STATUS, school.status)
  const fin = lookup(FINANCE, school.finance)
  const onb = lookup(ONBOARDING, school.onboarding)
  const users = school.users ?? 0
  const impact = users === 0 ? 'Ninguém da escola conseguirá entrar' : users === 1 ? '1 pessoa perde o acesso' : `${users} pessoas perdem o acesso`

  return (
    <>
      <Card
        title="Cadastro"
        actions={
          <>
            <Button onClick={() => setEditing(true)}>Editar</Button>
            <Button variant={suspended ? 'primary' : 'danger'} onClick={() => setConfirming(true)}>
              {suspended ? 'Reativar escola' : 'Desativar escola'}
            </Button>
          </>
        }
      >
        <dl className="dl">
          <div>
            <dt>Nome da escola</dt>
            <dd>{school.name}</dd>
          </div>
          <div>
            <dt>Razão social</dt>
            <dd>{school.legal_name || '—'}</dd>
          </div>
          <div>
            <dt>CNPJ</dt>
            <dd>{formatCNPJ(school.cnpj)}</dd>
          </div>
          <div>
            <dt>ID no sistema</dt>
            <dd>{school.id}</dd>
          </div>
          <div>
            <dt>Responsável</dt>
            <dd>{school.contact?.name || '—'}</dd>
          </div>
          <div>
            <dt>E-mail do responsável</dt>
            <dd>{school.contact?.email || '—'}</dd>
          </div>
          <div>
            <dt>Telefone</dt>
            <dd>{school.contact?.phone ? maskPhone(school.contact.phone) : '—'}</dd>
          </div>
          <div>
            <dt>Endereço</dt>
            <dd>
              {a.street ? `${a.street}, ${a.number}${a.complement ? ` ${a.complement}` : ''} · ${a.district} · ${a.city}/${a.uf} · ${maskCEP(a.cep)}` : '—'}
            </dd>
          </div>
          <div>
            <dt>Situação cadastral</dt>
            <dd>
              <StatusBadge tone={st.tone}>{st.label}</StatusBadge>
            </dd>
          </div>
          <div>
            <dt>Situação comercial</dt>
            <dd>
              <StatusBadge tone={fin.tone}>{fin.label}</StatusBadge>
            </dd>
          </div>
          <div>
            <dt>Onboarding</dt>
            <dd>
              <StatusBadge tone={onb.tone}>{onb.label}</StatusBadge>
              {school.stalled_days > 0 && <div className="cell-sub">parado há {school.stalled_days} dia(s)</div>}
            </dd>
          </div>
          <div>
            <dt>Data de cadastro</dt>
            <dd>{formatDate(school.created_at)}</dd>
          </div>
        </dl>
      </Card>
      <Card title="Uso">
        <dl className="dl">
          <div>
            <dt>Usuários</dt>
            <dd>
              {formatNumber(school.users)} ({formatNumber(school.active)} ativos, {formatNumber(school.pending)} aguardando senha, {formatNumber(school.disabled)} desativados)
            </dd>
          </div>
          <div>
            <dt>Professores</dt>
            <dd>
              {formatNumber((school.teachers_active ?? 0) + (school.teachers_pending ?? 0))}
              {school.teacher_limit > 0 ? ` de ${formatNumber(school.teacher_limit)} vagas` : ' (sem limite)'}
            </dd>
          </div>
          <div>
            <dt>Estudantes</dt>
            <dd>{formatNumber(school.students)}</dd>
          </div>
          <div>
            <dt>Turmas</dt>
            <dd>{formatNumber(school.classes)}</dd>
          </div>
          <div>
            <dt>Módulos</dt>
            <dd>{['Core', ...(school.modules ?? []).map((m) => MODULE_LABEL[m] ?? m)].join(', ')}</dd>
          </div>
        </dl>
      </Card>
      <ConfirmDialog
        open={confirming}
        title={suspended ? 'Reativar escola' : 'Desativar escola'}
        message={
          suspended
            ? `${school.name} volta a ter acesso. Os usuários conseguem entrar de novo.`
            : `${impact} a ${school.name} até você reativar. Quem estiver usando é desconectado em até 1 minuto. Nenhum dado é excluído.`
        }
        confirmLabel={suspended ? 'Reativar' : 'Desativar'}
        danger={!suspended}
        busy={toggle.busy}
        onConfirm={() => void toggle.run()}
        onCancel={() => setConfirming(false)}
      />
    </>
  )
}
