import { ListEmpty, ListHead } from '../components/ListPage.jsx'
import {
  IconBookText,
  IconCalendar,
  IconHistory,
  IconLibrary,
  IconReports,
  IconTarget,
} from '../components/icons/Icons.jsx'

const PAGES = {
  '/letramento': { title: 'Letramento', subtitle: 'Produção textual, fluência leitora e evolução da turma.', icon: IconBookText, empty: 'Nenhuma atividade de letramento ainda', text: 'Quando a escola publicar uma atividade, ela aparece aqui.' },
  '/relatorios': { title: 'Relatórios', subtitle: 'Desempenho, evolução e conteúdos que pedem atenção.', icon: IconReports, empty: 'Ainda não há notas neste período', text: 'Os relatórios aparecem quando houver avaliação corrigida.' },
  '/diagnostico': { title: 'Diagnóstico', subtitle: 'O que a turma já sabe e o que precisa retomar.', icon: IconTarget, empty: 'Nenhum diagnóstico ainda', text: 'O diagnóstico aparece depois das primeiras avaliações.' },
  '/gestao': { title: 'Gestão', subtitle: 'Acompanhamento da escola no ano letivo.', icon: IconReports, empty: 'Sem indicadores neste período', text: 'Os números da escola aparecem aqui quando houver movimento.' },
  '/biblioteca': { title: 'Biblioteca', subtitle: 'Planos, avaliações e materiais da escola.', icon: IconLibrary, empty: 'Ainda não existem materiais', text: 'Crie um plano, uma avaliação ou um material para começar.' },
  '/calendario': { title: 'Calendário', subtitle: 'Aulas, provas e eventos da escola.', icon: IconCalendar, empty: 'Nenhum evento neste mês', text: 'As aulas agendadas e os eventos da escola aparecem aqui.' },
  '/historico': { title: 'Histórico', subtitle: 'O que mudou na escola.', icon: IconHistory, empty: 'Nenhum registro ainda', text: 'As ações da escola aparecem neste histórico.' },
  '/boletim': { title: 'Boletim', subtitle: 'Suas notas e frequência no ano.', icon: IconReports, empty: 'Boletim ainda não disponível', text: 'Quando o período fechar, o boletim aparece aqui.' },
}

export default function ModulePage({ path }) {
  const page = PAGES[path] ?? { title: 'Didax', subtitle: '', icon: IconLibrary, empty: 'Nada por aqui', text: 'Esta área ainda não tem conteúdo.' }
  return (
    <div className="pe pl">
      <ListHead title={page.title} subtitle={page.subtitle} />
      <ListEmpty icon={page.icon} title={page.empty} text={page.text} />
    </div>
  )
}
