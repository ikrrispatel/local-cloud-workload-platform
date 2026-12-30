package main

import (
	"context"
	"errors"

	"sync"
	"testing"
	"time"
)

func TestRealTrial(t *testing.T) {
	for _, mode := range []string{"poll", "events"} {
		t.Run(mode, func(t *testing.T) {
			d, db := realEngine(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			c := &Controller{db: db, rt: d}
			wake := make(chan struct{}, 1)
			if mode == "events" {
				go d.Events(ctx, wake)
			}
			signals := 0
			spec := example()
			spec.Image = d.image
			apply := func() {
				t.Helper()
				if e := c.db.change(Change{Action: "apply", Spec: spec, Generation: c.db.load().Sequence}); e != nil {
					t.Fatal(e)
				}
			}
			current := func() *App { return c.db.load().Apps["atlas"] }
			trial := func(name string, inject func(), done func(*App) bool) {
				t.Helper()
				begin := time.Now()
				var wg sync.WaitGroup
				var probes, failed int
				var latency time.Duration
				stop, end := context.WithCancel(ctx)
				defer func() { end(); wg.Wait() }()
				route := Router{c: c}
				if name != "initial" {
					wg.Go(func() {
						for {
							select {
							case <-stop.Done():
								return
							case <-time.After(20 * time.Millisecond):
								start := time.Now()
								_, e := route.route(ctx, "atlas")
								latency += time.Since(start)
								probes++
								if e != nil {
									failed++
								}
							}
						}
					})
				}
				inject()
				var detected, started time.Duration
				peak := 0
				passes := 0
				for {
					if name == "kill" || passes > 0 {
						select {
						case <-wake:
							signals++
						case <-time.After(200 * time.Millisecond):
						}
					}
					ticks(t, c, 1)
					passes++
					a := current()
					if a != nil {
						peak = max(peak, len(a.Replicas))
						if name == "kill" && a.Failures > 0 && detected == 0 {
							detected = time.Since(begin)
						}
						if detected > 0 && started == 0 {
							for _, r := range a.Replicas {
								if r.Phase == "Starting" {
									started = time.Since(begin)
								}
							}
						}
					}
					if done(a) {
						break
					}
					if time.Since(begin) > 18*time.Second {
						t.Fatalf("timeout %s %+v", name, a)
					}
				}
				elapsed := time.Since(begin)
				end()
				wg.Wait()
				t.Logf("%s elapsed_ms=%d detection_ms=%d start_ms=%d passes=%d peak_reserved=%d requests=%d failed=%d route_mean_us=%d", name, elapsed.Milliseconds(), detected.Milliseconds(), started.Milliseconds(), passes, peak, probes, failed, latency.Microseconds()/int64(max(probes, 1)))
			}
			ready := func(a *App) bool { return a != nil && a.Phase == "Ready" && healthy(a) == 2 && len(a.Replicas) == 2 }
			trial("initial", apply, ready)
			// Restart after committing one new revision intent, before its external create.
			spec.Args = "green"
			trial("rolling", func() {
				apply()
				ticks(t, c, 1)
				db.mu.Lock()
				db.close()
				next, e := openStore(db.dir, d.image)
				if e != nil {
					t.Fatal(e)
				}
				db.lease = next.lease
				db.current.Store(next.load())
				db.mu.Unlock()
			}, ready)
			old := current().Replicas[0]
			trial("kill", func() {
				if e := d.owned(ctx, old, "POST", "/kill"); e != nil {
					t.Fatal(e)
				}
			}, func(a *App) bool { return ready(a) && a.Failures > 0 })
			if _, e := d.Inspect(ctx, old); !errors.Is(e, errMissing) {
				t.Fatal("orphan")
			}
			spec.Strategy = "recreate"
			spec.Args = "gold"
			trial("recreate", apply, ready)
			spec.Strategy = "rolling"
			spec.Health = "fail"
			trial("unhealthy", apply, func(a *App) bool { return a.Failures > 0 })
			if healthy(current()) != 2 {
				t.Fatal("retired old service")
			}
			original := map[string]bool{}
			for _, r := range current().Replicas {
				if r.Phase == "Healthy" {
					original[r.ID] = true
				}
			}
			trial("rollback", func() {
				if e := c.db.change(Change{Action: "rollback", Name: "atlas", Generation: c.db.load().Sequence}); e != nil {
					t.Fatal(e)
				}
			}, ready)
			for _, r := range current().Replicas {
				if !original[r.ID] {
					t.Fatal("rollback lost original")
				}
			}
			t.Logf("consumed signals=%d", signals)
			if mode == "events" && signals == 0 {
				t.Fatal("no event")
			}
			if e := c.db.change(Change{Action: "delete", Name: "atlas", Generation: c.db.load().Sequence}); e != nil {
				t.Fatal(e)
			}
			ticks(t, c, 3)
			if current() != nil {
				t.Fatal("delete")
			}
			var list []struct{ ID string }
			if e := d.call(ctx, "GET", "containers/json?all=1&filters="+d.filter(), nil, &list); e != nil || len(list) != 0 {
				t.Fatal("leaked replica", e)
			}
			t.Logf("engine_calls=%d mean_us=%d orphan_count=%d", d.Calls.Load(), d.Micros.Load()/d.Calls.Load(), len(list))
		})
	}
}
