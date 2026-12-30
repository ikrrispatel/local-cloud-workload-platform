package main

import (
	"context"
	"errors"
	"testing"
)

func harness(t *testing.T) (*Controller, *Sim) {
	db, e := openStore(testHome(t), simID)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(db.close)
	sim := simulate()
	c := &Controller{db: db, rt: sim}
	if e = db.change(Change{Action: "apply", Spec: example()}); e != nil {
		t.Fatal(e)
	}
	return c, sim
}
func ticks(t *testing.T, c *Controller, n int) {
	t.Helper()
	for range n {
		if e := c.step(context.Background()); e != nil {
			t.Fatal(e)
		}
	}
}
func TestRecover(t *testing.T) {
	c, s := harness(t)
	ticks(t, c, 1)
	r := c.db.load().Apps["atlas"].Replicas[0]
	if e := s.Create(context.Background(), r); e != nil {
		t.Fatal(e)
	}
	ticks(t, c, 12)
	if len(s.objects) != 2 || s.serial != 2 {
		t.Fatal("duplicate adoption")
	}
	snapshot := c.db.load()
	s.Fault = context.DeadlineExceeded
	ticks(t, c, 2)
	if len(c.db.load().Apps["atlas"].Replicas) != 2 {
		t.Fatal("lost reservation")
	}
	s.Fault = nil
	for i := 1; i <= 4; i++ {
		a := c.db.load().Apps["atlas"]
		delete(s.objects, a.Replicas[0].Name)
		ticks(t, c, 1)
		a = c.db.load().Apps["atlas"]
		if a.Failures != i {
			t.Fatal(i, a.Failures)
		}
		if i < 4 {
			if e := c.db.edit(func(s *State) error { s.Apps["atlas"].RetryAt = 0; return nil }); e != nil {
				t.Fatal(e)
			}
			ticks(t, c, 6)
		}
	}
	ticks(t, c, 5)
	if c.db.load().Apps["atlas"].Phase != "Failed" || snapshot.Apps["atlas"].Failures != 0 {
		t.Fatal("retry bound or mutable read")
	}
}

type lateCreate struct{ *Sim }

func (s lateCreate) Create(ctx context.Context, r *Replica) error {
	_ = s.Sim.Create(ctx, r)
	return errors.New("ambiguous response")
}
func TestTimeout(t *testing.T) {
	c, s := harness(t)
	c.rt = lateCreate{s}
	ticks(t, c, 9)
	if len(s.objects) != 2 || s.serial != 2 {
		t.Fatal("lost response duplicated")
	}
}
