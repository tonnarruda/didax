import { useState } from 'react'

import { periodOptions } from '../../lib/radarOverview.js'
import { IconDownload } from '../icons/Icons.jsx'
import { FilterSelect, Spinner } from '../ui.jsx'
import { HeadTools } from './RadarLayout.jsx'

/**
 * A barra de filtros do Radar, igual em todas as seções: período, turma,
 * disciplina e exportar, nessa ordem e com largura fixa, para nada mudar de
 * lugar entre as abas nem quando a escolha tem nome maior. O período só entra
 * onde recorta os dados; por ser o primeiro, a falta dele não move os outros.
 * As ações da seção (criar, buscar, ordenar) ficam na própria seção.
 */
export default function RadarFilters({ period, classes, subject, exporting }) {
  return (
    <HeadTools>
      {period && (
        <div className="rf rf--period ov-period">
          <FilterSelect label="Período" value={period.value || period.data?.period?.id || ''} options={periodOptions(period.data)} onChange={period.onChange} />
        </div>
      )}
      {classes && (
        <div className="rf rf--class">
          <FilterSelect label="Todas as turmas" value={classes.value} options={classes.options} onChange={classes.onChange} />
        </div>
      )}
      {subject && (
        // No Diagnóstico há sempre uma disciplina: não é um filtro ligado.
        <div className={`rf rf--subject${subject.always ? ' ov-period' : ''}`}>
          <FilterSelect label={subject.always ? 'Disciplina' : 'Todas as disciplinas'} value={subject.value} options={subject.options.map((s) => ({ value: s, label: s }))} onChange={subject.onChange} />
        </div>
      )}
      {exporting && <ExportButton {...exporting} />}
    </HeadTools>
  )
}

function ExportButton({ disabled, title, onExport }) {
  const [state, setState] = useState('')
  const run = async () => {
    setState('busy')
    try {
      await onExport()
      setState('')
    } catch {
      setState('failed')
    }
  }
  return (
    <>
      <div className="rf rf--export">
        <button type="button" className="pe-btn pe-btn--secondary" onClick={run} disabled={disabled || state === 'busy'} title={title}>
          {state === 'busy' ? <Spinner /> : <IconDownload />} {state === 'busy' ? 'Gerando…' : 'Exportar Relatório'}
        </button>
      </div>
      {state === 'failed' && <span className="ov-failed" role="alert">Não foi possível gerar o relatório. Tente de novo.</span>}
    </>
  )
}
