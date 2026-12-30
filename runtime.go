package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var errMissing = errors.New("missing")
var errForeign = errors.New("identity mismatch")

type Observation struct {
	ID, Status     string
	Port           int
	Ready, Drift   bool
	CPUTime, Bytes uint64
}
type Runtime interface {
	Verify(context.Context) error
	Create(context.Context, *Replica) error
	Start(context.Context, *Replica) error
	Stop(context.Context, *Replica) error
	Remove(context.Context, *Replica) error
	Inspect(context.Context, *Replica) (Observation, error)
	Logs(context.Context, *Replica) (string, error)
	Events(context.Context, chan<- struct{})
}
type Sim struct {
	mu      sync.Mutex
	objects map[string]Observation
	serial  int
	Fault   error
}

func simulate() *Sim                        { return &Sim{objects: map[string]Observation{}} }
func (s *Sim) Verify(context.Context) error { return s.Fault }
func (s *Sim) Create(_ context.Context, r *Replica) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.objects[r.Name]; ok {
		return errConflict
	}
	s.serial++
	s.objects[r.Name] = Observation{ID: fmt.Sprintf("sim-%d", s.serial), Status: "created"}
	return nil
}
func (s *Sim) Inspect(_ context.Context, r *Replica) (Observation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	x, ok := s.objects[r.Name]
	if s.Fault != nil {
		return x, s.Fault
	}
	if !ok {
		return x, errMissing
	}
	if r.ID != "" && x.ID != r.ID {
		return x, errForeign
	}
	return x, nil
}
func (s *Sim) set(r *Replica, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	x, ok := s.objects[r.Name]
	if !ok || x.ID != r.ID {
		return errForeign
	}
	if status == "" {
		delete(s.objects, r.Name)
		return nil
	}
	x.Status = status
	x.Ready = status == "running" && r.Spec.Health != "fail"
	s.objects[r.Name] = x
	return nil
}
func (s *Sim) Start(_ context.Context, r *Replica) error  { return s.set(r, "running") }
func (s *Sim) Stop(_ context.Context, r *Replica) error   { return s.set(r, "exited") }
func (s *Sim) Remove(_ context.Context, r *Replica) error { return s.set(r, "") }
func (s *Sim) Logs(ctx context.Context, r *Replica) (string, error) {
	x, e := s.Inspect(ctx, r)
	return "simulated " + x.Status, e
}
func (s *Sim) Events(ctx context.Context, _ chan<- struct{}) { <-ctx.Done() }
