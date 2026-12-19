import { useSearchParams } from 'react-router-dom'

import * as api from '../../api/literacy.js'
import { useAsync } from '../../hooks/useAsync.js'
import { useRole } from '../../hooks/useRole.jsx'
import { READING_KIND_LABEL, dueLabel, genreLabel, gradeLabel } from '../../lib/literacy.js'
import { GROUPS, groupWork, readingState, studentWritingGroups } from '../../lib/studentWork.js'
import { PanelEmpty, PanelError, PanelLoading } from '../PanelState.jsx'
import { TabPanel, Tabs } from '../Tabs.jsx'
import StudentWorkGroups from './StudentWorkGroups.jsx'
import './Literacy.css'

const day = (iso) => (iso ? new Date(iso).toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' }) : '')

const EMPTY = {
  todo: 'Nada para fazer agora. Quando o professor publicar uma proposta para a sua turma, ela aparece aqui.',
  waiting: 'Nenhuma redação esperando o professor.',
  done: 'Nenhuma redação corrigida ainda. Quando o professor publicar o feedback, ela aparece aqui.',
  closed: 'Nenhuma redação encerrada.',
}

/**
 * Minhas redações: as das aulas (as da matriz ENEM ficam na Preparação ENEM),
 * em abas pela situação do aluno, no mesmo padrão de Minha evolução.
 */
export function StudentWritingList() {
  const { href } = useRole()
  const [params, setParams] = useSearchParams()
  const { data, error, loading, reload } = useAsync(async (signal) => {
    const [acts, subs] = await Promise.all([api.listActivities({}, signal), api.listSubmissions({}, signal)])
    return studentWritingGroups(acts.items ?? [], subs.items ?? [])
  })
  if (loading && !data) return <PanelLoading rows={3} label="Carregando redações…" />
  if (error) return <PanelError error={error} onRetry={reload} />
  const byId = Object.fromEntries(data.map((g) => [g.id, g]))
  const tabs = GROUPS.map((g) => ({ id: g.id, label: byId[g.id] ? `${g.label} (${byId[g.id].items.length})` : g.label }))
  // "Para fazer" é a principal: abre sempre nela (o endereço guarda outra aba escolhida).
  const tab = GROUPS.some((g) => g.id === params.get('aba')) ? params.get('aba') : 'todo'
  const setTab = (id) => setParams(id === 'todo' ? {} : { aba: id }, { replace: true })
  const group = byId[tab]
  return (
    <>
      <Tabs tabs={tabs} active={tab} onChange={setTab} idPrefix="red" label="Minhas redações por situação" />
      <TabPanel idPrefix="red" id={tab}>
        {group ? (
          <StudentWorkGroups
            groups={[group]}
            hideTitles
            to={(a) => href(`/letramento/producao-textual/atividades/${a.id}`)}
            title={(a) => a.prompt.title}
            meta={(a, g) =>
              [gradeLabel(a.prompt.grade), genreLabel(a.prompt.genre), g === 'todo' ? dueLabel(a.due_at) : '', g === 'todo' && a.modes.includes('handwritten') ? 'aceita foto ou PDF' : '']
                .filter(Boolean)
                .join(' · ')
            }
          />
        ) : (
          <PanelEmpty message={EMPTY[tab]} />
        )}
      </TabPanel>
    </>
  )
}

/** Minhas leituras, com a situação da leitura do aluno em cada uma. */
export function StudentReadingList() {
  const { href } = useRole()
  const { data, error, loading, reload } = useAsync((signal) => api.listReadingActivities(signal))
  if (loading && !data) return <PanelLoading rows={3} label="Carregando leituras…" />
  if (error) return <PanelError error={error} onRetry={reload} />
  const groups = groupWork(data?.items ?? [], readingState)
  if (!groups.length) return <PanelEmpty message="Nenhuma leitura por enquanto. Quando o professor publicar uma leitura para a sua turma, ela aparece aqui." />
  return (
    <StudentWorkGroups
      groups={groups}
      labels={{ done: 'Com resultado' }}
      to={(a) => href(`/letramento/leitura/${a.id}`)}
      title={(a) => a.text.title}
      meta={(a, group) => {
        const t = a.my_attempt
        const when =
          group === 'done' ? `resultado de ${day(t?.published_at)}` : group === 'waiting' ? `enviada em ${day(t?.submitted_at)}` : a.due_at ? dueLabel(a.due_at) : `publicada em ${day(a.created_at)}`
        const extra = a.questions?.length ? `${a.questions.length} ${a.questions.length === 1 ? 'pergunta' : 'perguntas'}` : ''
        return [READING_KIND_LABEL[a.kind], when, extra].filter(Boolean).join(' · ')
      }}
    />
  )
}
