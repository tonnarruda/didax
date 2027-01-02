import { Link } from 'react-router-dom'

import { getDiagnosis } from '../../api/diagnosis.js'
import { useAsync } from '../../hooks/useAsync.js'
import { CONFIDENCE, evidenceLabel, evidenceRows, pct } from '../../lib/diagnosis.js'
import { PRIORITY, priorityReasons } from '../../lib/radar.js'
import { PanelEmpty, PanelError, PanelLoading } from '../PanelState.jsx'
import { Tag } from '../planEditor/PlanEditorParts.jsx'
import { Modal } from '../ui.jsx'
import StatusPill from './StatusPill.jsx'
import '../../pages/ReportsPage.css'
import '../../pages/DiagnosisPage.css'
import './Radar.css'

// Separador que não começa linha: o espaço antes do ponto é inseparável.
const SEP = '\u00a0· '
const fmt = (n) => (typeof n === 'number' ? n.toLocaleString('pt-BR', { maximumFractionDigits: 2 }) : '—')

/**
 * As questões que deram a situação, com a prioridade e o que vem antes da
 * habilidade. É aqui que o professor confere o diagnóstico.
 */
export default function EvidenceModal({ query, who = '', href, onClose }) {
  const { data, error, loading, reload } = useAsync((signal) => getDiagnosis(query, signal), {
    deps: [query.period, query.subject, query.classId, query.studentId, query.skill],
  })
  const skill = data?.skills?.find((s) => s.skill_code === query.skill)
  const rows = evidenceRows(skill, data?.assessments)
  const group = !query.studentId
  return (
    <Modal title={who ? `Evidências de ${query.skill} · ${who}` : `Evidências de ${query.skill}`} onClose={onClose} wide>
      {loading && !data && <PanelLoading rows={4} label="Buscando as questões" />}
      {error && <PanelError error={error} onRetry={reload} />}
      {data && !skill && <PanelEmpty message="Esta habilidade não tem correção neste recorte." />}
      {skill && (
        <div className="diag-evidence" data-testid="diag-evidence">
          {skill.description && <p className="diag-evidence__desc">{skill.description}</p>}
          <p className="diag-evidence__head">
            <StatusPill status={skill.status} />
            <span>{pct(skill.percent)} de acerto{SEP}{evidenceLabel(skill)}{SEP}confiança {CONFIDENCE[skill.confidence] ?? '—'}</span>
          </p>
          {skill.priority && priorityReasons(skill).length > 0 && (
            <p className="diag-sub"><strong>{PRIORITY[skill.priority].label}:</strong> {priorityReasons(skill).join('; ')}.</p>
          )}
          {(skill.prerequisites ?? []).length > 0 && (
            <div data-testid="diag-prerequisites">
              <p className="diag-sub"><strong>O que vem antes desta habilidade</strong></p>
              <ul className="rd-rows">
                {skill.prerequisites.map((p) => (
                  <li key={p.skill_code} className="rd-row">
                    <span className="rd-row__main">
                      <strong>{p.skill_code}</strong>
                      {p.description && <span>{p.description}</span>}
                      <span>{p.questions > 0 ? `${pct(p.percent)} em ${p.questions} ${p.questions === 1 ? 'questão' : 'questões'}` : 'Ainda não avaliada'}{p.justification ? `${SEP}${p.justification}` : ''}</span>
                    </span>
                    {p.possible_cause && <Tag tone="warning">Possível causa</Tag>}
                  </li>
                ))}
              </ul>
            </div>
          )}
          {skill.status === 'insufficient_evidence' && data.criteria && (
            <p className="diag-sub">
              Para sair de “evidência insuficiente”, faltam questões desta habilidade: o mínimo é {data.criteria.min_questions} em {data.criteria.min_assessments} avaliações.
            </p>
          )}
          <div className="reports-table__wrap">
            <table className="reports-table diag-table">
              <thead>
                <tr>
                  <th scope="col">Avaliação</th>
                  <th scope="col">Questão</th>
                  <th scope="col" className="num">Pontos</th>
                  <th scope="col" className="num">Acerto</th>
                  {group && <th scope="col" className="num">Alunos</th>}
                </tr>
              </thead>
              <tbody>
                {rows.map((e) => (
                  <tr key={e.key}>
                    <th scope="row">
                      <Link to={href(`/avaliacoes/${e.assessmentId}`)}>{e.title}</Link>
                      {e.subject && <span className="diag-sub">{e.subject}</span>}
                    </th>
                    <td data-label="Questão">{e.question}</td>
                    <td data-label="Pontos" className="num">{fmt(e.points)} de {fmt(e.max)}</td>
                    <td data-label="Acerto" className="num">{pct(e.percent)}</td>
                    {group && <td data-label="Alunos" className="num">{e.students}</td>}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {group && <p className="reports-note">Na turma e na escola, os pontos somam as respostas de todos os alunos à questão.</p>}
        </div>
      )}
    </Modal>
  )
}
