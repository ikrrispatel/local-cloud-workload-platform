package main

import (
	"context"
	"errors"
	"testing"
)

func TestSim(t *testing.T) {
	s := simulate()
	ctx := context.Background()
	r := &Replica{Name: "one", Spec: example()}
	if e := s.Create(ctx, r); e != nil {
		t.Fatal(e)
	}
	if s.Create(ctx, r) == nil {
		t.Fatal("duplicate")
	}
	x, _ := s.Inspect(ctx, r)
	r.ID = "wrong"
	if s.Remove(ctx, r) == nil {
		t.Fatal("foreign")
	}
	r.ID = x.ID
	if s.Start(ctx, r) != nil || s.Stop(ctx, r) != nil || s.Remove(ctx, r) != nil {
		t.Fatal("lifecycle")
	}
	if _, e := s.Inspect(ctx, r); !errors.Is(e, errMissing) {
		t.Fatal(e)
	}
}
