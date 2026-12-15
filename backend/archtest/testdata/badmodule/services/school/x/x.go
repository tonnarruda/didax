package x

import (
	"example.com/badmodule/services/curriculum"       // viola AR-01 (raiz de outro serviço)
	_ "example.com/badmodule/services/curriculum/api" // permitido
)

var _ = curriculum.Collection

const ok = "sch_class_groups" // permitido

func other() string { return "curr_bncc_skills" } // viola AR-05
