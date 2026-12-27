package ai

import (
	"context"
	"fmt"

	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

var _ ports.FluencyMaterialAI = (*Fake)(nil)

// GenerateFluencyMaterial devolve um rascunho simulado adequado ao ano.
func (f *Fake) GenerateFluencyMaterial(ctx context.Context, in ports.FluencyMaterialInput) (ports.GeneratedFluencyMaterial, error) {
	f.seen(ctx)
	if err := f.wait(ctx); err != nil {
		return ports.GeneratedFluencyMaterial{}, err
	}
	code := "EF35LP01"
	switch in.Grade {
	case 1:
		code = "EF01LP01"
	case 2:
		code = "EF02LP01"
	}
	if fluency.NormalizeKind(in.Kind) == fluency.MaterialWords {
		return ports.GeneratedFluencyMaterial{
			Title: fmt.Sprintf("Lista do %dº ano", in.Grade), Words: []string{"casa", "bola", "pato"},
			BNCCCodes: []string{code},
		}, nil
	}
	return ports.GeneratedFluencyMaterial{
		Title: fmt.Sprintf("Texto do %dº ano", in.Grade), Body: "O gato pulou a bola no quintal.",
		BNCCCodes: []string{code},
	}, nil
}
