// Comando seed-escola monta os dados de Letramento das turmas de um professor
// (demonstração, ano de 2026): produção textual e redação ENEM corrigidas, com
// alunos ótimos, bons, regulares e ruins, trajetórias de melhora, queda e
// falta, e redações ENEM do 9º ano entregues e ainda sem correção (writing.go).
//
// Uso, em backend/ (MONGO_URI e MONGO_DB do ambiente ou do .env):
//
//	go run ./cmd/seed-escola --teacher ana@escola.didax
//	go run ./cmd/seed-escola --remove
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"go.mongodb.org/mongo-driver/bson"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/config"
)

const prefix = "seedflu_"

type classDoc struct {
	ID       string `bson:"_id"`
	Name     string `bson:"name"`
	Grade    string `bson:"grade"`
	Students []struct {
		ID   string `bson:"id"`
		Name string `bson:"name"`
	} `bson:"students"`
}

func main() {
	teacher := flag.String("teacher", "", "e-mail do professor das turmas")
	remove := flag.Bool("remove", false, "apaga os dados desta semente")
	flag.Parse()
	_ = config.LoadDotEnv(".env", "../.env")
	uri, dbName := os.Getenv("MONGO_URI"), os.Getenv("MONGO_DB")
	if uri == "" || dbName == "" || (*teacher == "" && !*remove) {
		fmt.Fprintln(os.Stderr, "uso: go run ./cmd/seed-escola --teacher prof@escola | --remove")
		os.Exit(2)
	}
	ctx := context.Background()
	_, raw, err := mongoadapter.Connect(ctx, uri, dbName)
	must(err)
	if *remove {
		for _, c := range []string{"writing_prompts", "literacy_activities", "writing_submissions", "writing_versions", "assessment_results"} {
			res, err := raw.Collection(c).DeleteMany(ctx, bson.M{"_id": bson.M{"$regex": "^" + prefix}})
			must(err)
			fmt.Printf("%s: %d apagados\n", c, res.DeletedCount)
		}
		return
	}

	var prof struct {
		ID       string `bson:"_id"`
		TenantID string `bson:"tenant_id"`
	}
	must(raw.Collection("users").FindOne(ctx, bson.M{"email": *teacher}).Decode(&prof))
	repo := mongoadapter.NewRepo(raw)
	classes := teacherClasses(ctx, repo, prof.TenantID, prof.ID)
	published, pending := seedWriting(ctx, repo, prof.TenantID, prof.ID, classes)
	fmt.Printf("pronto: %d turmas, %d redações corrigidas, %d aguardando correção\n", len(classes), published, pending)
}

// teacherClasses são as turmas ativas do professor, com os alunos.
// teacherClasses lê as turmas do professor com alunos matriculados. Os
// alunos vêm da matrícula (SPEC-025), pelo repositório.
func teacherClasses(ctx context.Context, repo *mongoadapter.Repo, tenant, teacherID string) []classDoc {
	list, err := repo.ListClasses(ctx, tenant, teacherID)
	must(err)
	var out []classDoc
	for _, c := range list {
		if len(c.Students) == 0 {
			continue
		}
		d := classDoc{ID: c.ID, Name: c.Name, Grade: c.Grade}
		for _, st := range c.Students {
			d.Students = append(d.Students, struct {
				ID   string `bson:"id"`
				Name string `bson:"name"`
			}{st.ID, st.Name})
		}
		out = append(out, d)
	}
	return out
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
