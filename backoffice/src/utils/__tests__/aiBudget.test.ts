import { aiBudget } from '../aiBudget'
import { formatMicroUSD, microUSDToCents } from '../format'

describe('aiBudget', () => {
  it('calcula o percentual e a faixa', () => {
    expect(aiBudget(10_000_000, 5_000_000)).toEqual({ percent: 50, tone: 'ok', leftMicro: 5_000_000 })
    expect(aiBudget(10_000_000, 9_000_000).tone).toBe('warn')
    expect(aiBudget(10_000_000, 12_000_000)).toMatchObject({ tone: 'danger', leftMicro: -2_000_000 })
  })

  it('sem reserva não inventa percentual', () => {
    expect(aiBudget(0, 0)).toMatchObject({ percent: null, tone: 'ok' })
    expect(aiBudget(0, 1)).toMatchObject({ percent: null, tone: 'warn' })
  })
})

describe('conversão de micro-dólares', () => {
  it('converte pelo câmbio com arredondamento do backend', () => {
    // US$ 3,60 a R$ 5,50 = R$ 19,80
    expect(microUSDToCents(3_600_000, 550)).toBe(1980)
    expect(formatMicroUSD(3_600_000).replace(/\s/g, ' ')).toBe('US$ 3,60')
    expect(formatMicroUSD(5)).toBe('< US$ 0,01')
  })
})
