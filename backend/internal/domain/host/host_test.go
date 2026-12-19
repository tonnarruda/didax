package host

import "testing"

func TestParse(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  string
		kind Kind
		slug string
	}{
		{name: "escola com porta", raw: "demo.localhost:5173", kind: KindSchool, slug: "demo"},
		{name: "escola sem porta", raw: "colegio-alfa.localhost", kind: KindSchool, slug: "colegio-alfa"},
		{name: "slug em maiúsculas", raw: "Demo.LocalHost:8080", kind: KindSchool, slug: "demo"},
		{name: "admin com porta", raw: "admin.localhost:5173", kind: KindAdmin},
		{name: "admin sem porta", raw: "admin.localhost", kind: KindAdmin},
		{name: "localhost sozinho", raw: "localhost:5173", kind: KindUnknown},
		{name: "IP", raw: "127.0.0.1:5173", kind: KindUnknown},
		{name: "slug reservado www", raw: "www.localhost", kind: KindUnknown},
		{name: "slug reservado api", raw: "api.localhost", kind: KindUnknown},
		{name: "slug reservado backoffice", raw: "backoffice.localhost", kind: KindUnknown},
		{name: "dois níveis", raw: "a.b.localhost", kind: KindUnknown},
		{name: "vazio", raw: "", kind: KindUnknown},
		{name: "slug inválido", raw: "-demo.localhost", kind: KindUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := Parse(tt.raw)
			if got.Kind != tt.kind || got.Slug != tt.slug {
				t.Fatalf("Parse(%q) = %+v, quer kind=%s slug=%q", tt.raw, got, tt.kind, tt.slug)
			}
		})
	}
}
