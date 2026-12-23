import { CATALOG, CORE, GESTAO, LETRAMENTO } from '@/test/catalog'
import { missingRequirements, modulesSummary, normalize, requiredBy, toggleModule } from '../modules'

describe('recursos (DIDAX-COM-004)', () => {
  it('marcar traz o que o recurso precisa, em cadeia', () => {
    expect(toggleModule(CATALOG, [], 'correcao', true)).toEqual(['avaliacoes', 'correcao'])
    expect(toggleModule(CATALOG, [], 'intervencoes', true)).toEqual(['avaliacoes', 'correcao', 'diagnostico', 'intervencoes'])
    expect(toggleModule(CATALOG, [], 'redacao_enem', true)).toEqual(['redacao_enem'])
  })

  it('dependência de recurso marcado fica presa; desmarcar o dependente a solta', () => {
    const sel = toggleModule(CATALOG, [], 'correcao', true)
    expect(requiredBy(CATALOG, sel, 'avaliacoes')).toEqual(['correcao'])
    expect(toggleModule(CATALOG, sel, 'avaliacoes', false)).toEqual(['avaliacoes', 'correcao'])
    const solto = toggleModule(CATALOG, sel, 'correcao', false)
    expect(solto).toEqual(['avaliacoes'])
    expect(toggleModule(CATALOG, solto, 'avaliacoes', false)).toEqual([])
    expect(toggleModule(CATALOG, LETRAMENTO, 'producao_textual', false)).toEqual(['redacao_enem', 'fluencia_leitora'])
  })

  it('aponta o que falta na lista (o backend aceita, a tela evita ao marcar)', () => {
    expect(missingRequirements(CATALOG, ['correcao', 'intervencoes'])).toEqual({ correcao: ['avaliacoes'], intervencoes: ['diagnostico'] })
    expect(missingRequirements(CATALOG, CORE)).toEqual({})
  })

  it('resume pelos recursos, sem nome de grupo', () => {
    expect(modulesSummary(CATALOG, ['redacao_enem', 'planejamento'])).toBe('Planos de aula, Redação ENEM')
    expect(modulesSummary(CATALOG, ['redacao_enem'])).toBe('Redação ENEM')
    expect(modulesSummary(CATALOG, [...CORE, ...GESTAO, ...LETRAMENTO]).split(', ')).toHaveLength(12)
    expect(modulesSummary(CATALOG, [])).toBe('Nenhum recurso')
  })

  it('normaliza na ordem do catálogo, sem chave desconhecida', () => {
    expect(normalize(CATALOG, ['fluencia_leitora', 'x', 'planejamento', 'planejamento'])).toEqual(['planejamento', 'fluencia_leitora'])
  })
})
