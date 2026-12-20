package tenant

import (
	"context"
	"testing"
)

func TestRequire(t *testing.T) {
	t.Parallel()

	ctx := WithID(context.Background(), "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11")
	id, err := Require(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if id != "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11" {
		t.Fatalf("tenant = %q", id)
	}

	if _, err := Require(context.Background()); err == nil {
		t.Fatal("consulta sem tenant deve falhar")
	}
	if _, err := Require(WithID(context.Background(), "")); err == nil {
		t.Fatal("tenant vazio deve falhar")
	}
}
