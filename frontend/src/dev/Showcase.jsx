// Vitrine dos componentes (SPEC-005 T-01), só no desenvolvimento: /_ui.
// Cada componente em todos os estados, para conferir em 375, 768 e 1440 px e
// pelo teclado antes de qualquer tela usá-lo.
import { useState } from 'react'

import { Badge, Banner, Button, Checkbox, Chip, Confirm, Field, Icon, iconNames, LoadMore, Menu, Modal, PanelState, Spinner, Tabs } from '../components/ui'
import './Showcase.css'

function Section({ title, children }) {
  return (
    <section className="showcase__section" aria-labelledby={`sc-${title}`}>
      <h2 id={`sc-${title}`}>{title}</h2>
      <div className="showcase__body">{children}</div>
    </section>
  )
}

export default function Showcase() {
  const [modal, setModal] = useState(false)
  const [confirm, setConfirm] = useState(false)
  const [busy, setBusy] = useState(false)
  const [tab, setTab] = useState('assinatura')
  const [chips, setChips] = useState(['EF06MA07', 'EF06MA09 · Resolver problemas que envolvam o cálculo da fração de uma quantidade'])
  const [last, setLast] = useState('nenhuma')

  return (
    <main className="showcase">
      <header className="showcase__head">
        <h1>Componentes</h1>
        <p>Vitrine do desenvolvimento (SPEC-005 T-01). Última ação: {last}</p>
      </header>

      <Section title="Botões">
        <div className="showcase__row">
          <Button variant="primary">Gerar plano</Button>
          <Button>Cancelar</Button>
          <Button variant="ghost" icon="plus">
            Nova turma
          </Button>
          <Button variant="danger">Apagar plano</Button>
          <Button variant="primary" loading>
            Gerando
          </Button>
          <Button disabled>Desabilitado</Button>
          <Button variant="secondary" size="sm">
            Pequeno
          </Button>
          <Button icon="search" iconOnly aria-label="Buscar" />
        </div>
        <Button variant="primary" block>
          Botão de largura total
        </Button>
      </Section>

      <Section title="Campos">
        <div className="showcase__grid">
          <Field label="Nome da turma" placeholder="6º A" hint="Como aparece para os professores." />
          <Field label="E-mail" type="email" required error="Este e-mail já está na escola." defaultValue="ana@escola" />
          <Field label="Turno" control="select" defaultValue="MORNING">
            <option value="MORNING">Manhã</option>
            <option value="AFTERNOON">Tarde</option>
          </Field>
          <Field label="Desabilitado" disabled defaultValue="Não editável" />
          <Field label="Objetivos" control="textarea" placeholder="O que os alunos devem aprender" />
        </div>
        <Checkbox label="Aula de 50 minutos" hint="Padrão da escola" defaultChecked />
      </Section>

      <Section title="Avisos">
        <Banner tone="info" title="Esclarecer custa 1 crédito">A IA faz até 3 perguntas sobre a aula.</Banner>
        <Banner tone="success">Plano salvo.</Banner>
        <Banner tone="warning" title="Restam 4 créditos" action={<Button size="sm">Ver extrato</Button>}>
          Gerar um plano de aula custa 6.
        </Banner>
        <Banner tone="danger" title="A IA está indisponível no momento.">
          Seus créditos não foram debitados.
        </Banner>
      </Section>

      <Section title="Selos e chips">
        <div className="showcase__row">
          <Badge>Rascunho</Badge>
          <Badge tone="info">Convite pendente</Badge>
          <Badge tone="success">Ativa</Badge>
          <Badge tone="warning">Em atraso</Badge>
          <Badge tone="danger">Suspensa</Badge>
        </div>
        <div className="showcase__row">
          {chips.map((c) => (
            <Chip key={c} onRemove={() => setChips((cs) => cs.filter((x) => x !== c))} removeLabel={`Remover ${c.split(' ')[0]}`}>
              {c}
            </Chip>
          ))}
        </div>
      </Section>

      <Section title="Menu e abas">
        <div className="showcase__row">
          <Menu
            label="Ações do plano"
            items={[
              { label: 'Simplificar', onSelect: () => setLast('simplificar') },
              { label: 'Adaptar para TEA', onSelect: () => setLast('adaptar') },
              { label: 'Exportar (em breve)', onSelect: () => {}, disabled: true },
              { label: 'Apagar', onSelect: () => setLast('apagar'), danger: true },
            ]}
          />
          <Menu label="Escola" icon="chevronDown" iconOnly={false} align="start" items={[{ label: 'Colégio Ágape', onSelect: () => setLast('escola') }]} />
        </div>
        <Tabs
          label="Escola"
          active={tab}
          onChange={setTab}
          tabs={[
            { id: 'assinatura', label: 'Assinatura' },
            { id: 'equipe', label: 'Equipe' },
            { id: 'ia', label: 'Créditos de IA' },
          ]}
        >
          <p>Painel da aba “{tab}”.</p>
        </Tabs>
      </Section>

      <Section title="Modal e confirmação">
        <div className="showcase__row">
          <Button onClick={() => setModal(true)}>Abrir modal</Button>
          <Button variant="danger" onClick={() => setConfirm(true)}>
            Apagar plano
          </Button>
        </div>
        <Modal
          open={modal}
          title="Nova turma"
          description="A turma fica no ano letivo ativo."
          onClose={() => setModal(false)}
          footer={
            <>
              <Button onClick={() => setModal(false)}>Cancelar</Button>
              <Button variant="primary" onClick={() => setModal(false)}>
                Criar turma
              </Button>
            </>
          }
        >
          <div className="showcase__grid">
            <Field label="Nome" placeholder="6º A" />
            <Field label="Turno" control="select">
              <option>Manhã</option>
            </Field>
          </div>
        </Modal>
        <Confirm
          open={confirm}
          title="Apagar o plano?"
          confirmLabel="Apagar"
          danger
          busy={busy}
          onCancel={() => setConfirm(false)}
          onConfirm={() => {
            setBusy(true)
            setTimeout(() => (setBusy(false), setConfirm(false), setLast('apagado')), 1200)
          }}
        >
          O plano some da lista. Os créditos usados para gerá-lo não voltam.
        </Confirm>
      </Section>

      <Section title="Estados">
        <div className="showcase__grid">
          <PanelState kind="loading" title="Carregando planos" />
          <PanelState kind="empty" title="Nenhum plano ainda" action={<Button variant="primary">Gerar plano</Button>}>
            Gere o primeiro com a IA ou escreva à mão.
          </PanelState>
          <PanelState kind="error" title="Não deu para carregar as turmas" action={<Button>Tentar de novo</Button>}>
            Verifique a conexão.
          </PanelState>
          <PanelState kind="forbidden" title="Sem permissão">
            Só a direção edita os dados da escola.
          </PanelState>
        </div>
        <LoadMore hasMore loading={false} onLoad={() => setLast('carregar mais')} />
        <Spinner />
      </Section>

      <Section title="Ícones">
        <div className="showcase__row">
          {iconNames.map((n) => (
            <span key={n} className="showcase__icon">
              <Icon name={n} />
              <small>{n}</small>
            </span>
          ))}
        </div>
      </Section>

      <Section title="Texto longo">
        <p className="showcase__long">
          Colégio Estadual de Ensino Fundamental e Médio Professora Maria Aparecida dos Santos Albuquerque — 6º ano A
          (Matutino) — Língua Portuguesa — habilidade EF67LP28: Ler, de forma autônoma, e compreender textos literários
          de diferentes gêneros e extensões.
        </p>
      </Section>
    </main>
  )
}
