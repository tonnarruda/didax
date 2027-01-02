import SmallSample from '../SmallSample.jsx'
import InfoTip from '../InfoTip.jsx'
import { BELOW_MIN, CLASSES_FLAGGED, explain, isSmallSample, withGrade } from '../../lib/indicatorTerms.js'
import { ofTotal, score } from '../../lib/management.js'
import { pendingHelp, studentsCount } from '../../lib/pendingInterventions.js'

function Kpi({ label, value, sub, tip, alert, children }) {
  return (
    <div className={`ov-kpi${alert ? ' ov-kpi--alert' : ''}`}>
      <dt>{label}{tip && <InfoTip label={label} text={tip} />}</dt>
      <dd><strong>{value}</strong><span>{sub}</span>{children}</dd>
    </div>
  )
}

/** Escola sem o recurso Radar, ou administração: os números de nota. */
export default function SchoolNumbers({ school, pending, flagged }) {
  const { data } = school
  if (!data) return null
  const s = data.summary
  const cut = data.thresholds?.small_sample
  const small = isSmallSample(s.students, cut) && <SmallSample cut={cut} block />
  return (
    <dl className="ov-kpis ov-kpis--school" aria-label="Resumo" data-testid="mgmt-summary">
      <Kpi label="Média" value={score(s.average)} sub={withGrade(s.students)} tip={explain('average', { minGrade: data.min_grade })}>{small}</Kpi>
      <Kpi label={BELOW_MIN} value={ofTotal(s.attention, s.students, 'aluno', 'alunos')} alert={s.attention > 0}
        sub={`média abaixo de ${score(data.min_grade)}`} tip={explain('attention', { minGrade: data.min_grade })}>{small}</Kpi>
      {pending
        ? <Kpi label="Com dificuldade e sem intervenção" value={studentsCount(pending.students)} sub="a lista não faz parte do plano da escola" tip={pendingHelp()} />
        : <Kpi label={CLASSES_FLAGGED} value={ofTotal(flagged, s.classes, 'turma', 'turmas')} sub="pela nota ou por habilidade" tip={explain('classes_flagged', { minGrade: data.min_grade })} />}
    </dl>
  )
}
