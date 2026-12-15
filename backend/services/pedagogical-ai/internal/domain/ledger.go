package domain

import "time"

// LedgerKind é o tipo de movimento do ledger (BR-45).
type LedgerKind string

// Tipos de movimento.
const (
	LedgerDebit        LedgerKind = "DEBIT"
	LedgerGrant        LedgerKind = "GRANT"
	LedgerMonthlyReset LedgerKind = "MONTHLY_RESET"
)

// LedgerEntry é um movimento imutável de créditos (ai_usage_ledger). O ID é
// determinístico quando o mesmo movimento pode ser gravado duas vezes (débito
// de uma operação, renovação de um mês): a 2ª gravação esbarra no _id.
type LedgerEntry struct {
	ID                 string
	SchoolID           string
	UserID             string
	Kind               LedgerKind
	Action             Action
	Credits            int
	FromMonthly        int
	FromExtra          int
	Period             string
	CreditTableVersion string
	LessonPlanID       string
	Reason             string
	CreatedAt          time.Time
}

// DebitEntry é o débito de uma operação concluída (BR-43). ID = operationID: o
// débito de uma operação existe uma vez só, e o varredor o procura por ele (BR-44).
func DebitEntry(schoolID, userID string, r Reservation, lessonPlanID string, now time.Time) LedgerEntry {
	return LedgerEntry{
		ID: r.OperationID, SchoolID: schoolID, UserID: userID, Kind: LedgerDebit, Action: r.Action,
		Credits: r.Total(), FromMonthly: r.Monthly, FromExtra: r.Extra, Period: r.Period,
		CreditTableVersion: CreditTableVersion, LessonPlanID: lessonPlanID, CreatedAt: now,
	}
}

// GrantEntry é a concessão de extras pelo backoffice (FR-61).
func GrantEntry(id, schoolID, operatorID string, credits int, reason, period string, now time.Time) LedgerEntry {
	return LedgerEntry{
		ID: id, SchoolID: schoolID, UserID: operatorID, Kind: LedgerGrant, Credits: credits, FromExtra: credits,
		Period: period, Reason: reason, CreatedAt: now,
	}
}

// ResetEntryID é o ID do MONTHLY_RESET de uma escola num mês: a renovação é
// registrada uma vez, mesmo se duas escritas a perceberem juntas.
func ResetEntryID(schoolID, period string) string { return "reset:" + schoolID + ":" + period }

// ResetEntry registra a renovação da cota do mês (AC-65).
func ResetEntry(schoolID, period string, allowance int, now time.Time) LedgerEntry {
	return LedgerEntry{
		ID: ResetEntryID(schoolID, period), SchoolID: schoolID, Kind: LedgerMonthlyReset, Credits: allowance,
		FromMonthly: allowance, Period: period, CreatedAt: now,
	}
}
