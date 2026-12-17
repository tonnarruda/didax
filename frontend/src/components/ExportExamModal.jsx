import { useState } from 'react'

import { IconDownload, IconHistory, IconPlus, IconTrash } from './icons/Icons.jsx'
import { Modal, ModalFeedback, Spinner } from './ui.jsx'
import { sheetSummary, sheetSupport } from '../lib/answerSheet.js'
import './ExportExamModal.css'

const LAYOUTS = [
  { id: 'one_column', title: 'Uma coluna', subtitle: 'Questões em coluna única' },
  { id: 'two_column', title: 'Duas colunas', subtitle: 'Questões lado a lado' },
]

const HEADER_LABELS = ['Escola', 'Unidade escolar', 'Instituição de ensino']

/**
 * Modal de exportação da prova — cabeçalho, layout e downloads DOCX/PDF. O PDF
 * sai, por padrão, com a folha de respostas com QR de cada aluno na frente da
 * prova (PRD correcao-impressa-sem-ia, P1): a correção fica sem IA.
 */
export default function ExportExamModal({
  assessment,
  classes = [],
  onOpenSheets,
  busy = false,
  onClose,
  onDownloadDocx,
  onDownloadPdf,
  feedback = null,
  onDismissFeedback,
}) {
  const [includeHeader, setIncludeHeader] = useState(true)
  const [headerVariant, setHeaderVariant] = useState(0)
  const [layout, setLayout] = useState('one_column')
  const [includePoints, setIncludePoints] = useState(true)
  const [includeSource, setIncludeSource] = useState(true)
  const support = sheetSupport(assessment?.items ?? [])
  const classOptions = classes.filter((c) => (assessment?.class_ids ?? []).includes(c.id))
  const [includeSheets, setIncludeSheets] = useState(support.ok && classOptions.length > 0)
  const [classId, setClassId] = useState(classOptions.length === 1 ? classOptions[0].id : '')
  const withSheets = includeSheets && support.ok && classOptions.length > 0
  const sheetsBlocked = withSheets && !classId

  const options = {
    include_header: includeHeader,
    header_variant: headerVariant,
    layout,
    include_points: includePoints,
    include_source: includeSource,
    include_answer_key: false,
  }
  const pdfOptions = withSheets ? { ...options, with_sheets: true, class_id: classId } : options

  return (
    <Modal
      wide
      title="Exportar prova"
      onClose={onClose}
      footer={(
        <>
          <button
            className="btn btn--primary"
            type="button"
            disabled={busy}
            onClick={() => onDownloadDocx(options)}
            title="O DOCX sai sem a folha de respostas: baixe as folhas à parte."
          >
            {busy ? <Spinner /> : <IconDownload />} Baixar DOCX
          </button>
          <button
            className="btn btn--primary"
            type="button"
            disabled={busy || sheetsBlocked}
            onClick={() => onDownloadPdf(pdfOptions)}
          >
            {busy ? <Spinner /> : <IconDownload />} {withSheets ? 'Baixar PDF com folhas' : 'Baixar PDF'}
          </button>
        </>
      )}
    >
      <ModalFeedback feedback={feedback} onDismiss={onDismissFeedback} />
      <div className="export-exam">
        <section className="export-exam__section export-exam__sheets" aria-labelledby="export-sheets-title">
          <h3 className="export-exam__heading" id="export-sheets-title">Folha de respostas com QR</h3>
          {support.ok && classOptions.length > 0 ? (
            <>
              <label className="export-exam__check">
                <input
                  type="checkbox"
                  checked={includeSheets}
                  onChange={(e) => setIncludeSheets(e.target.checked)}
                />
                Incluir a folha de cada aluno na frente da prova (só no PDF)
              </label>
              {includeSheets && classOptions.length > 1 && (
                <label className="export-exam__field">
                  <span>Turma</span>
                  <select className="module-select" value={classId} onChange={(e) => setClassId(e.target.value)} aria-label="Turma das folhas">
                    <option value="">Selecione…</option>
                    {classOptions.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
                  </select>
                </label>
              )}
              <p className="export-exam__hint">
                {includeSheets
                  ? `O PDF sai com o caderno de cada aluno, em ordem alfabética: folha de respostas, prova e respostas discursivas. ${sheetSummary(support)}. Depois, em Correções, abra a avaliação e envie as fotos das páginas com QR: as objetivas são corrigidas pelo gabarito e as discursivas, pela IA.`
                  : 'Sem a folha, a prova impressa só pode ser corrigida pela foto com IA.'}
              </p>
            </>
          ) : (
            <p className="export-exam__hint export-exam__hint--warn" role="note">
              {support.ok
                ? 'Vincule uma turma à avaliação e salve para incluir as folhas de resposta.'
                : `A folha de respostas não acompanha esta prova: ${support.reason}`}
            </p>
          )}
          {support.ok && (
          <p className="export-exam__hint">
            No DOCX a folha não entra.{' '}
            {onOpenSheets ? (
              <button type="button" className="export-exam__link" onClick={onOpenSheets}>Baixar só as folhas de resposta</button>
            ) : 'Baixe as folhas em Mais ações → Folhas de resposta.'}
          </p>
          )}
        </section>

        <section className="export-exam__section">
          <h3 className="export-exam__heading">Cabeçalho do documento</h3>
          {includeHeader ? (
            <div className="export-exam__header-preview">
              <div className="export-exam__header-fields">
                <p className="export-exam__school">{HEADER_LABELS[headerVariant % 3]}</p>
                <p>Aluno(a): ________________________________</p>
                <p>Professor(a): ______________________________</p>
                <p>
                  Ano escolar:
                  {' '}
                  {assessment?.grade || '________'}
                  {' '}
                  &nbsp; Turma: ________
                </p>
                <p>Data: ____ / ____ / ________</p>
              </div>
              <div className="export-exam__header-art" aria-hidden="true">📚</div>
            </div>
          ) : (
            <p className="export-exam__empty-header">Cabeçalho removido deste documento.</p>
          )}
          <div className="export-exam__header-actions">
            {includeHeader ? (
              <>
                <button
                  type="button"
                  className="btn btn--ghost"
                  onClick={() => setIncludeHeader(false)}
                >
                  <IconTrash /> Remover cabeçalho
                </button>
                <button
                  type="button"
                  className="btn btn--ghost"
                  onClick={() => setHeaderVariant((v) => (v + 1) % 3)}
                >
                  <IconHistory /> Alterar cabeçalho
                </button>
              </>
            ) : (
              <button
                type="button"
                className="btn btn--ghost"
                onClick={() => setIncludeHeader(true)}
              >
                <IconPlus /> Restaurar cabeçalho
              </button>
            )}
          </div>
        </section>

        <section className="export-exam__section">
          <div className="export-exam__layout-head">
            <h3 className="export-exam__heading">Layout da prova</h3>
          </div>
          <div className="export-exam__layouts" role="listbox" aria-label="Layout da prova">
            {LAYOUTS.map((item) => {
              const on = layout === item.id
              return (
                <button
                  key={item.id}
                  type="button"
                  role="option"
                  aria-selected={on}
                  className={`export-exam__layout${on ? ' is-active' : ''}`}
                  onClick={() => setLayout(item.id)}
                >
                  <strong>{item.title}</strong>
                  <span>{item.subtitle}</span>
                </button>
              )
            })}
          </div>
        </section>

        <section className="export-exam__section">
          <h3 className="export-exam__heading">Informações adicionais</h3>
          <label className="export-exam__check">
            <input
              type="checkbox"
              checked={includePoints}
              onChange={(e) => setIncludePoints(e.target.checked)}
            />
            Incluir pontuação da questão
          </label>
          <label className="export-exam__check">
            <input
              type="checkbox"
              checked={includeSource}
              onChange={(e) => setIncludeSource(e.target.checked)}
            />
            Incluir fonte da questão
          </label>
        </section>
      </div>
    </Modal>
  )
}
