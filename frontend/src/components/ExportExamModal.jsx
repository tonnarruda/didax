import { useState } from 'react'

import { IconDownload, IconHistory, IconPlus, IconTrash } from './icons/Icons.jsx'
import { Modal, ModalFeedback, Spinner } from './ui.jsx'
import './ExportExamModal.css'

const LAYOUTS = [
  { id: 'one_column', title: 'Uma coluna', subtitle: 'Questões em coluna única' },
  { id: 'two_column', title: 'Duas colunas', subtitle: 'Questões lado a lado' },
]

const HEADER_LABELS = ['Escola', 'Unidade escolar', 'Instituição de ensino']

/**
 * Modal de exportação da prova — cabeçalho, layout e downloads DOCX/PDF.
 */
export default function ExportExamModal({
  assessment,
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

  const options = {
    include_header: includeHeader,
    header_variant: headerVariant,
    layout,
    include_points: includePoints,
    include_source: includeSource,
    include_answer_key: false,
  }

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
          >
            {busy ? <Spinner /> : <IconDownload />} Baixar DOCX
          </button>
          <button
            className="btn btn--primary"
            type="button"
            disabled={busy}
            onClick={() => onDownloadPdf(options)}
          >
            {busy ? <Spinner /> : <IconDownload />} Baixar PDF
          </button>
        </>
      )}
    >
      <ModalFeedback feedback={feedback} onDismiss={onDismissFeedback} />
      <div className="export-exam">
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
