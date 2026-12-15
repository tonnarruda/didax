package domain

import "github.com/tonnarruda/didax/backend/shared/errs"

// Mensagens do 402 (FR-52, FR-54). Vão para o cliente.
const (
	MsgSeatLimit = "Limite de professores contratados atingido."
	MsgBlocked   = "Assinatura suspensa ou cancelada: novos convites e reativações estão bloqueados."
)

// SeatEntry é a operação do identity que pode aumentar o uso da escola
// (FR-52, FR-54).
type SeatEntry int

// Operações conferidas.
const (
	EntryInvite     SeatEntry = iota // convite de qualquer papel (FR-21, FR-31)
	EntryReactivate                  // reativação de vínculo suspenso (FR-26, FR-32)
	EntryRoleChange                  // troca de papel de um vínculo existente (FR-26, FR-32)
)

// SeatRequest é o pedido de entrada: a operação, se o vínculo resultante é
// TEACHER e quantas vagas já estão ocupadas na escola (TEACHER ACTIVE ou
// INVITED, contado pelo identity, FR-51).
type SeatRequest struct {
	Entry       SeatEntry
	AsTeacher   bool
	UsedSeats   int
	OccupiesNow bool // o vínculo já ocupa vaga antes da operação (ex.: TEACHER convidado de novo)
}

// SeatUsage é o retrato das vagas (FR-55).
type SeatUsage struct {
	TeacherSeats int `json:"teacherSeats"`
	Used         int `json:"used"`
	Available    int `json:"available"`
}

// Usage monta o retrato. Available nunca é negativo: com as vagas reduzidas
// abaixo do ocupado (FR-53), sobra zero.
func Usage(teacherSeats, used int) SeatUsage {
	return SeatUsage{TeacherSeats: teacherSeats, Used: used, Available: max(0, teacherSeats-used)}
}

// CheckSeatEntry decide se a operação pode acontecer (FR-52, FR-54):
//   - assinatura SUSPENDED ou CANCELED: convite e reativação de qualquer papel → 402;
//   - operação que faz alguém passar a ocupar vaga de professor com as vagas
//     ocupadas ≥ contratadas → 402.
//
// Troca de papel com a assinatura bloqueada só é barrada pelas vagas: a FR-54
// cita convites e reativações.
func CheckSeatEntry(status string, teacherSeats int, req SeatRequest) error {
	if Blocked(status) && (req.Entry == EntryInvite || req.Entry == EntryReactivate) {
		return errs.NewPaymentRequired(MsgBlocked)
	}
	if req.AsTeacher && !req.OccupiesNow && req.UsedSeats >= teacherSeats {
		return errs.NewPaymentRequired(MsgSeatLimit)
	}
	return nil
}
