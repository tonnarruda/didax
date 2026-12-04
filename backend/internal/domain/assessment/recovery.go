package assessment

import "github.com/tonnarruda/didax/backend/internal/domain/diagnosis"

// Recovery é a origem de uma atividade de recuperação gerada a partir do
// diagnóstico (F2-07): a foto do diagnóstico no momento da geração. É a
// mesma foto da intervenção (F2-08), por isso um apelido de
// diagnosis.Snapshot.
type Recovery = diagnosis.Snapshot

// RecoveryStudent é a situação de um aluno na foto.
type RecoveryStudent = diagnosis.SnapshotStudent

// IsRecovery diz se a atividade foi gerada a partir do diagnóstico.
func (a *Assessment) IsRecovery() bool { return a.Recovery != nil }
