package main

import (
	"context"
	"testing"
)

func TestRoll(t *testing.T) {
	c, _ := harness(t)
	ticks(t, c, 9)
	update := example()
	update.Health = "fail"
	if e := c.db.change(Change{Action: "apply", Generation: 1, Spec: update}); e != nil {
		t.Fatal(e)
	}
	ticks(t, c, 6)
	a := c.db.load().Apps["atlas"]
	if healthy(a) != 2 || len(a.Replicas) != 3 {
		t.Fatal(a)
	}
	if e := c.db.change(Change{Action: "rollback", Name: "atlas", Generation: 2}); e != nil {
		t.Fatal(e)
	}
	for range 12 {
		ticks(t, c, 1)
		if healthy(c.db.load().Apps["atlas"]) < 2 {
			t.Fatal("rolled over healthy")
		}
	}
	a = c.db.load().Apps["atlas"]
	if a.Phase != "Ready" || len(a.Replicas) != 2 {
		t.Fatal(a)
	}
	for _, v := range []int{4, 1, 0} {
		if e := c.db.change(Change{Action: "scale", Name: "atlas", Generation: c.db.load().Sequence, Count: &v}); e != nil {
			t.Fatal(e)
		}
		ticks(t, c, 12)
		if healthy(c.db.load().Apps["atlas"]) != v {
			t.Fatal(v)
		}
	}
}
func TestSpread(t *testing.T) {
	c, s := harness(t)
	v := example()
	v.Spread = true
	v.Worker = 1
	if e := c.db.change(Change{Action: "apply", Spec: v, Generation: 1}); e != nil {
		t.Fatal(e)
	}
	ticks(t, c, 8)
	if len(s.objects) != 1 || c.db.load().Apps["atlas"].Phase != "Pending" {
		t.Fatal("fragmentation")
	}
	if e := c.db.change(Change{Action: "delete", Name: v.Name, Generation: 2}); e != nil {
		t.Fatal(e)
	}
	ticks(t, c, 3)
	if len(s.objects) != 0 || len(c.db.load().Apps) > 0 {
		t.Fatal("leak")
	}
	s.Fault = context.Canceled
	if c.db.change(Change{Action: "apply", Spec: v}) != nil {
		t.Fatal("reuse")
	}
	if c.db.change(Change{Action: "delete", Name: v.Name, Generation: 2}) == nil {
		t.Fatal("ABA")
	}
}
