//go:build race

package mongo_test

// raceEnabled: o binário de teste foi compilado com -race. Os testes de carga
// pulam: o detector deixa o código de 5 a 20 vezes mais lento e o tempo
// medido deixa de ser o do produto. O CI os roda num passo próprio, sem -race.
const raceEnabled = true
