import { toCSV } from '../csv'

describe('toCSV', () => {
  it('separa por ponto e vírgula, aspas quando precisa e BOM para o Excel', () => {
    const csv = toCSV([{ a: 'Escola; A', b: 3 }], [
      { header: 'Nome', value: (r) => r.a },
      { header: 'Qtd', value: (r) => r.b },
    ])
    expect(csv.startsWith('\uFEFF')).toBe(true)
    expect(csv).toContain('Nome;Qtd')
    expect(csv).toContain('"Escola; A";3')
  })

  it('neutraliza fórmula (injeção de CSV)', () => {
    const csv = toCSV([{ a: '=HYPERLINK("x")' }], [{ header: 'A', value: (r) => r.a }])
    expect(csv).toContain(`"'=HYPERLINK(""x"")"`)
  })
})
