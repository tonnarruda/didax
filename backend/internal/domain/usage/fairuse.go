package usage

// Uso justo de IA (SPEC-022 UJ-02): o backoffice avisa quando uma pessoa passa
// de um custo real no mês. Só avisa: a IA não bloqueia por custo (DIDAX-COM-001 §8).

// DefaultFairUseMicroUSD é o limite padrão do alerta: US$ 15 por mês.
const DefaultFairUseMicroUSD int64 = 15_000_000

// MaxFairUseMicroUSD é o maior limite aceito: US$ 10.000 por mês.
const MaxFairUseMicroUSD int64 = 10_000_000_000
