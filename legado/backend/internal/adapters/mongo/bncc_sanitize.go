package mongo

import (
	"context"
	"fmt"
	"slices"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SanitizeSkillCodes percorre, em todas as escolas, os códigos BNCC do banco
// de questões e das questões das avaliações e aplica ports.FixSkillCodes.
// Devolve todo registro com grafia a corrigir ou com código fora do
// catálogo. Com apply, grava só a grafia corrigida, campo a campo, sem mexer
// em updated_at (é saneamento, não edição do professor). Código fora do
// catálogo nunca é removido aqui.
//
// É operação do operador (didax-admin), por isso atravessa escolas: cada
// escrita continua filtrada por _id e tenant_id.
func (r *Repo) SanitizeSkillCodes(ctx context.Context, cat ports.SkillCatalog, apply bool) ([]ports.SkillCodeFinding, error) {
	ctx = CrossTenant(ctx, "saneamento BNCC do operador (didax-admin), todas as escolas")
	var out []ports.SkillCodeFinding

	type questionRow struct {
		ID         string   `bson:"_id"`
		TenantID   string   `bson:"tenant_id"`
		SkillCodes []string `bson:"skill_codes"`
	}
	qcur, err := r.questions.Find(ctx, bson.M{"skill_codes.0": bson.M{"$exists": true}},
		options.Find().SetProjection(bson.M{"tenant_id": 1, "skill_codes": 1}).SetSort(bson.D{{Key: "tenant_id", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, fmt.Errorf("ler questões: %w", err)
	}
	var questions []questionRow
	if err := qcur.All(ctx, &questions); err != nil {
		return nil, fmt.Errorf("ler questões: %w", err)
	}
	for _, q := range questions {
		f, ok := finding(cat, q.TenantID, "question", q.ID, -1, q.SkillCodes)
		if !ok {
			continue
		}
		if apply && f.Changed {
			if _, err := r.questions.UpdateOne(ctx, bson.M{"_id": q.ID, "tenant_id": q.TenantID},
				bson.M{"$set": bson.M{"skill_codes": f.After}}); err != nil {
				return out, fmt.Errorf("corrigir questão %s: %w", q.ID, err)
			}
		}
		out = append(out, f)
	}

	type assessmentRow struct {
		ID       string `bson:"_id"`
		TenantID string `bson:"tenant_id"`
		Items    []struct {
			SkillCodes []string `bson:"skill_codes"`
		} `bson:"items"`
	}
	acur, err := r.assessments.Find(ctx, bson.M{"items.skill_codes.0": bson.M{"$exists": true}},
		options.Find().SetProjection(bson.M{"tenant_id": 1, "items.skill_codes": 1}).SetSort(bson.D{{Key: "tenant_id", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return out, fmt.Errorf("ler avaliações: %w", err)
	}
	var assessments []assessmentRow
	if err := acur.All(ctx, &assessments); err != nil {
		return out, fmt.Errorf("ler avaliações: %w", err)
	}
	for _, a := range assessments {
		set := bson.M{}
		for i, item := range a.Items {
			f, ok := finding(cat, a.TenantID, "assessment", a.ID, i, item.SkillCodes)
			if !ok {
				continue
			}
			if f.Changed {
				set[fmt.Sprintf("items.%d.skill_codes", i)] = f.After
			}
			out = append(out, f)
		}
		if apply && len(set) > 0 {
			if _, err := r.assessments.UpdateOne(ctx, bson.M{"_id": a.ID, "tenant_id": a.TenantID}, bson.M{"$set": set}); err != nil {
				return out, fmt.Errorf("corrigir avaliação %s: %w", a.ID, err)
			}
		}
	}
	return out, nil
}

func finding(cat ports.SkillCatalog, tenantID, kind, id string, item int, codes []string) (ports.SkillCodeFinding, bool) {
	if len(codes) == 0 {
		return ports.SkillCodeFinding{}, false
	}
	fixed, unknown := ports.FixSkillCodes(cat, codes)
	changed := !slices.Equal(codes, fixed)
	if !changed && len(unknown) == 0 {
		return ports.SkillCodeFinding{}, false
	}
	return ports.SkillCodeFinding{TenantID: tenantID, Kind: kind, ID: id, Item: item,
		Before: append([]string(nil), codes...), After: fixed, Unknown: unknown, Changed: changed}, true
}
