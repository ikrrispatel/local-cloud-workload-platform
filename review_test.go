package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestCancelledIntent(t *testing.T) {
	c, s := harness(t)
	ticks(t, c, 2)
	if e := c.db.change(Change{Action: "delete", Name: "atlas", Generation: 1}); e != nil {
		t.Fatal(e)
	}
	ticks(t, c, 1)
	for _, x := range s.objects {
		if x.Status == "running" {
			t.Fatal("stale launch")
		}
	}
}
func TestFullRollback(t *testing.T) {
	c, s := harness(t)
	v := example()
	v.Spread = true
	v.Replicas = 4
	update := func() {
		if e := c.db.change(Change{Action: "apply", Generation: c.db.load().Sequence, Spec: v}); e != nil {
			t.Fatal(e)
		}
		ticks(t, c, 10)
	}
	update()
	v.Args = "green"
	update()
	if e := c.db.change(Change{Action: "rollback", Name: v.Name, Generation: 3}); e != nil {
		t.Fatal(e)
	}
	ticks(t, c, 4)
	if a := c.db.load().Apps[v.Name]; s.serial != 4 || a.Phase != "Ready" {
		t.Fatal(a.Phase, s.serial)
	}
}
func TestCorrupt(t *testing.T) {
	d := testHome(t)
	db, e := openStore(d, simID)
	if e != nil {
		t.Fatal(e)
	}
	if e = db.edit(func(s *State) error { s.Apps["bad"] = nil; return nil }); e != nil {
		t.Fatal(e)
	}
	db.close()
	if x, e := openStore(d, simID); e == nil {
		x.close()
		t.Fatal("invalid snapshot")
	}
}
func TestPrivateFiles(t *testing.T) {
	d := testHome(t)
	target := filepath.Join(d, "victim")
	if os.WriteFile(target, []byte("safe"), 0600) != nil || os.Symlink(target, filepath.Join(d, "next")) != nil {
		t.Fatal("fixture")
	}
	db, e := openStore(d, simID)
	if e != nil {
		t.Fatal(e)
	}
	db.close()
	b, _ := os.ReadFile(target)
	if string(b) != "safe" {
		t.Fatal("followed link")
	}
}

type delayed struct{ *Sim }

func (d delayed) Create(context.Context, *Replica) error { return context.DeadlineExceeded }
func TestLate(t *testing.T) {
	c, s := harness(t)
	c.rt = delayed{s}
	ticks(t, c, 1)
	r := c.db.load().Apps["atlas"].Replicas[0]
	ticks(t, c, 1)
	if e := s.Create(context.Background(), r); e != nil {
		t.Fatal(e)
	}
	c.rt = s
	time.Sleep(280 * time.Millisecond)
	ticks(t, c, 8)
	if len(s.objects) != 2 || healthy(c.db.load().Apps["atlas"]) != 2 {
		t.Fatal("late orphan")
	}
}

type lostStart struct{ *Sim }

func (s lostStart) Start(ctx context.Context, r *Replica) error {
	_ = s.Sim.Start(ctx, r)
	return errors.New("timeout")
}
func TestLostStart(t *testing.T) {
	c, s := harness(t)
	c.rt = lostStart{s}
	ticks(t, c, 10)
	if healthy(c.db.load().Apps["atlas"]) != 2 {
		t.Fatal("lost start")
	}
}

func testHome(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	if e := os.Chmod(d, 0700); e != nil {
		t.Fatal(e)
	}
	return d
}
func TestSimRestart(t *testing.T) {
	c, _ := harness(t)
	if e := c.db.change(Change{Action: "scale", Name: "atlas", Generation: 1, Count: new(5)}); e != nil {
		t.Fatal(e)
	}
	ticks(t, c, 12)
	c.rt = simulate()
	if e := c.db.resetSim(); e != nil {
		t.Fatal(e)
	}
	ticks(t, c, 12)
	if healthy(c.db.load().Apps["atlas"]) != 5 {
		t.Fatal("restart")
	}
}
func TestCancelledWriter(t *testing.T) {
	c, _ := harness(t)
	c.db.mu.Lock()
	defer c.db.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	if !errors.Is(c.db.changeContext(ctx, Change{}), context.DeadlineExceeded) {
		t.Fatal("unbounded wait")
	}
}

func TestDuplicateHintsAndSkippedEvents(t *testing.T) {
	c, s := harness(t)
	ticks(t, c, 6)
	for range 12 {
		ticks(t, c, 1)
	}
	if s.serial != 2 {
		t.Fatal("duplicated work")
	}
	delete(s.objects, c.db.load().Apps["atlas"].Replicas[0].Name)
	ticks(t, c, 1)
	if c.db.load().Apps["atlas"].Phase != "Backoff" {
		t.Fatal("poll missed death")
	}
}

type deniedImage struct{ *Sim }

func (s deniedImage) Verify(context.Context) error { return errMissing }
func TestImageFailure(t *testing.T) {
	c, s := harness(t)
	c.rt = deniedImage{s}
	ticks(t, c, 2)
	a := c.db.load().Apps["atlas"]
	if len(a.Replicas) != 0 || a.Failures != 1 || a.Phase != "Backoff" {
		t.Fatal(a)
	}
}
func TestConcurrentReservations(t *testing.T) {
	c, _ := harness(t)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 8 {
				if e := c.step(context.Background()); e != nil {
					t.Error(e)
				}
			}
		})
	}
	for i := range 12 {
		wg.Go(func() {
			s := example()
			s.Name = fmt.Sprintf("app-%d", i)
			s.Replicas = 1
			if e := c.db.change(Change{Action: "apply", Spec: s}); e != nil {
				t.Error(e)
			}
		})
	}
	wg.Wait()
	ticks(t, c, 8)
	total := 0
	for _, b := range c.db.load().bins("") {
		if !b.Used.Fits(b.Cap) {
			t.Fatal(b)
		}
		total += b.Used.CPU
	}
	if total > 3500 || total == 0 {
		t.Fatal(total)
	}
	for _, a := range c.db.load().Apps {
		if len(a.Replicas) > a.Spec.Replicas {
			t.Fatal("duplicate")
		}
	}
}
