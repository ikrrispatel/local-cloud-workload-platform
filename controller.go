package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync/atomic"
	"time"
)

type Controller struct {
	db                    *Store
	rt                    Runtime
	Steps, Micros, Errors atomic.Uint64
}

func (a *App) fail(s *State, why string) {
	a.Failures++
	a.RetryAt = now() + int64(250<<min(5, a.Failures-1))
	a.Reason = why
	s.event(a, why)
}
func (s *State) reserve(a *App) {
	i, cost := place(s.bins(a.Spec.Name), a.Spec.Limit, "balance", a.Spec.Worker, 0)
	if i < 0 {
		if a.Reason != "no eligible capacity" {
			s.event(a, "no eligible capacity")
		}
		a.Reason = "no eligible capacity"
		a.Phase = "Pending"
		return
	}
	s.Serial++
	r := &Replica{Name: fmt.Sprintf("ks-%s-%d", s.Owner, s.Serial), Spec: a.Spec, Revision: a.Revision, Worker: i + 1, Phase: "Scheduled", Created: now()}
	a.Replicas = append(a.Replicas, r)
	a.Phase = "Deploying"
	a.Reason = fmt.Sprintf("worker %d score %.3f", i+1, cost)
	s.event(a, a.Reason)
}

// The preceding committed phase is the durable intent. Lost replies are resolved by inspection.
func (c *Controller) observe(ctx context.Context, s *State, a *App, r *Replica) (bool, error) {
	obsolete := r.Revision != a.Revision
	x, e := c.rt.Inspect(ctx, r)
	if errors.Is(e, errMissing) {
		if r.Phase == "Stopping" {
			return true, nil
		}
		if r.Phase != "Scheduled" {
			if !obsolete {
				a.fail(s, "container disappeared")
			}
			return true, nil
		}
		if a.Deleting || a.Revision != r.Revision || a.Spec.Replicas == 0 {
			return true, nil
		}
		if now() < a.RetryAt || a.exhausted() {
			return false, nil
		}
		if e = c.rt.Verify(ctx); e != nil {
			a.fail(s, "image or runtime unavailable")
			return true, nil
		}
		if e = c.rt.Create(ctx, r); e != nil {
			x, e = c.rt.Inspect(ctx, r)
			if errors.Is(e, errMissing) {
				a.fail(s, "unconfirmed create")
				return a.exhausted(), nil
			}
			if e != nil {
				return false, e
			}
		} else {
			return false, nil
		}
	} else if e != nil {
		return false, e
	}
	r.ID = x.ID
	r.Port = x.Port
	r.CPUTime = x.CPUTime
	r.Bytes = x.Bytes
	if obsolete && x.Status == "created" {
		r.Phase = "Stopping"
	}
	if r.Phase == "Stopping" {
		if x.Status == "running" {
			if e = c.rt.Stop(ctx, r); e != nil {
				return false, e
			}
		}
		e = c.rt.Remove(ctx, r)
		return e == nil || errors.Is(e, errMissing), e
	}
	switch {
	case x.Drift || x.Status == "exited" || x.Status == "dead":
		r.Phase = "Stopping"
		if !obsolete {
			a.fail(s, "exit or configuration drift")
		}
	case x.Status == "created":
		if e = c.rt.Start(ctx, r); e != nil {
			observed, check := c.rt.Inspect(ctx, r)
			if check != nil {
				return false, check
			}
			if observed.Status == "running" {
				r.Phase = "Starting"
				r.Created = now()
			} else {
				r.Phase = "Stopping"
				a.fail(s, "start failed")
			}
		} else {
			r.Phase = "Starting"
			r.Created = now()
		}
	case x.Ready && x.Status == "running":
		r.Phase = "Healthy"
		r.Misses = 0
	default:
		r.Phase = "Degraded"
		r.Misses++
		if r.Misses >= 3 && now()-r.Created >= 1000 {
			r.Phase = "Stopping"
			if !obsolete {
				a.fail(s, "readiness deadline")
			}
		}
	}
	return false, nil
}
func (a *App) exhausted() bool { return a.Failures >= 4 || a.Failures > 0 && a.Spec.Restart == "never" }
func (c *Controller) step(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	begin := time.Now()
	defer func() { c.Steps.Add(1); c.Micros.Add(uint64(time.Since(begin).Microseconds())) }()
	return c.db.edit(func(s *State) error {
		if d, ok := c.rt.(*Docker); ok {
			if e := d.reap(ctx, s); e != nil {
				c.Errors.Add(1)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(s.Apps)) {
			a := s.Apps[name]
			blocked := false
			keep := a.Replicas[:0]
			for _, r := range a.Replicas {
				if a.Deleting || a.Spec.Replicas == 0 {
					r.Phase = "Stopping"
				}
				prev := r.Phase
				gone, e := c.observe(ctx, s, a, r)
				if e != nil {
					blocked = true
					c.Errors.Add(1)
					a.Phase = "Unknown"
					a.Reason = "inspection or operation failed"
					if r.Phase == "Healthy" {
						r.Phase = "Unknown"
					}
				}
				if gone {
					s.event(a, r.Name+" released")
					continue
				}
				if prev != r.Phase {
					s.event(a, r.Name+" "+r.Phase)
				}
				keep = append(keep, r)
			}
			a.Replicas = keep
			if blocked {
				continue
			}
			if a.Deleting && len(keep) == 0 {
				s.event(a, "terminated")
				delete(s.Apps, name)
				continue
			}
			if a.Deleting || a.Spec.Replicas == 0 {
				for _, r := range keep {
					r.Phase = "Stopping"
				}
				a.Phase = "Stopping"
				if len(keep) == 0 {
					a.Phase = "Ready"
				}
				continue
			}
			if a.exhausted() {
				a.Phase = "Failed"
				continue
			}
			if now() < a.RetryAt {
				a.Phase = "Backoff"
				continue
			}
			s.plan(a)
		}
		return nil
	})
}
