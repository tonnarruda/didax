// Package credits é a franquia de IA da escola.
package credits

import "errors"

const (
	// ModeShadow registra o consumo sem bloquear.
	ModeShadow = "shadow"
	// ModeActive bloqueia quando o saldo ou o teto acaba.
	ModeActive = "active"
)

// Wallet é a franquia da escola.
type Wallet struct {
	Quota int
	Used  int
	Mode  string
}

// CanSpend confere saldo da escola e teto do professor.
func (w Wallet) CanSpend(cost, cap, teacherUsed int) error {
	if cost <= 0 {
		return errors.New("custo inválido")
	}
	if w.Mode != ModeActive {
		return nil
	}
	if w.Used+cost > w.Quota {
		return errors.New("saldo da escola esgotado")
	}
	if cap > 0 && teacherUsed+cost > cap {
		return errors.New("teto do professor esgotado")
	}
	return nil
}

// Spend registra o consumo.
func (w *Wallet) Spend(cost int) {
	w.Used += cost
}
