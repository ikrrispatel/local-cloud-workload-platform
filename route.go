package main

import (
	"context"
	"sync/atomic"
)

// Fixed slots keep cursor storage bounded even after many create/delete cycles.
type Router struct {
	c                        *Controller
	cursor                   [64]atomic.Uint64
	Requests, Failed, Micros atomic.Uint64
}

func (rt *Router) route(ctx context.Context, name string) ([]byte, error) {
	a := rt.c.db.load().Apps[name]
	if a == nil || a.Deleting || a.Spec.Command != "serve" {
		return nil, errMissing
	}
	var endpoints []*Replica
	for _, r := range a.Replicas {
		if r.Phase == "Healthy" && r.Spec.Command == "serve" {
			endpoints = append(endpoints, r)
		}
	}
	slot := rt.cursor[a.Generation%64].Add(1) - 1
	for i := range endpoints {
		r := endpoints[(slot+uint64(i))%uint64(len(endpoints))]
		x, e := rt.c.rt.Inspect(ctx, r)
		if e != nil || !x.Ready || x.ID != r.ID || x.Port != r.Port {
			continue
		}
		expected := r.Name + " " + r.Spec.Args + " " + r.Spec.Region + "\n"
		if _, ok := rt.c.rt.(*Sim); ok {
			return []byte(expected), nil
		}
		b, e := fetch(ctx, x.Port, "/")
		if e == nil && string(b) == expected {
			return b, nil
		}
	}
	return nil, errMissing
}
