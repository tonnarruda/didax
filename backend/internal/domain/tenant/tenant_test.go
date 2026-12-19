package tenant

import (
	"context"
	"testing"
)

func TestRequire(t *testing.T) {
	t.Parallel()

	ctx := WithID(context.Background(), "sch_demo")
	id, err := Require(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if id != "sch_demo" {
		t.Fatalf("tenant = %q", id)
	}

	if _, err := Require(context.Background()); err == nil {
		t.Fatal("consulta sem tenant deve falhar")
	}
	if _, err := Require(WithID(context.Background(), "")); err == nil {
		t.Fatal("tenant vazio deve falhar")
	}
}
