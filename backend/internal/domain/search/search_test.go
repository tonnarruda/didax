package search

import "testing"

func TestDocKeepsKindAndTitle(t *testing.T) {
	item := Doc{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Kind: "plan", Title: "Frações", Path: "/planos"}
	if item.Kind != "plan" || item.Title == "" {
		t.Fatalf("doc = %+v", item)
	}
}
