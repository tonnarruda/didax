package fluency

import "time"

// AudioQuality é a pré-checagem de SNR e clipping (PRD §5.1).
type AudioQuality struct {
	SNRDB float64  `json:"snr_db"`
	Valid bool     `json:"valid"`
	Flags []string `json:"flags"`
}

// AuditLog registra ator, ação e o antes/depois da revisão.
type AuditLog struct {
	ID        string    `json:"id" bson:"_id"`
	TenantID  string    `json:"tenant_id" bson:"tenant_id"`
	SessionID string    `json:"session_id" bson:"session_id"`
	ActorID   string    `json:"actor_id" bson:"actor_id"`
	ActorRole string    `json:"actor_role" bson:"actor_role"`
	Action    string    `json:"action" bson:"action"`
	Before    any       `json:"before" bson:"before"`
	After     any       `json:"after" bson:"after"`
	Timestamp time.Time `json:"timestamp" bson:"timestamp"`
}
