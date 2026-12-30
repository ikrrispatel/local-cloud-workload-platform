package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

type counters struct{ requests, failures, micros atomic.Uint64 }

func api(c *Controller, token string, wake chan<- struct{}) http.Handler {
	router := &Router{c: c}
	slots := make(chan struct{}, 16)
	stats := new(counters)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
		defer cancel()
		r = r.WithContext(ctx)
		start := time.Now()
		stats.requests.Add(1)
		defer func() { stats.micros.Add(uint64(time.Since(start).Microseconds())) }()
		fail := func(code int) { stats.failures.Add(1); http.Error(w, http.StatusText(code), code) }
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			fail(429)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		host, _, e := net.SplitHostPort(r.Host)
		if e != nil || host != "127.0.0.1" || r.URL.RawQuery != "" || r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+r.Host {
			fail(403)
			return
		}
		path := r.URL.Path
		if r.Method == "GET" && static(w, path) {
			return
		}
		if token == "" || subtle.ConstantTimeCompare([]byte("Bearer "+token), []byte(r.Header.Get("Authorization"))) != 1 {
			fail(401)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if r.Method == "POST" && path == "/v1" {
			b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 8192))
			if e != nil {
				fail(413)
				return
			}
			var change Change
			if r.Header.Get("Content-Type") != "application/json" || strict(b, &change) != nil {
				fail(400)
				return
			}
			if e = c.db.changeContext(ctx, change); e != nil {
				switch {
				case errors.Is(e, errConflict):
					fail(409)
				case errors.Is(e, errQuota):
					fail(422)
				case errors.Is(e, errInvalid):
					fail(400)
				default:
					fail(503)
				}
				return
			}
			select {
			case wake <- struct{}{}:
			default:
			}
			w.WriteHeader(202)
			return
		}
		if r.Method != "GET" {
			fail(405)
			return
		}
		s := c.db.load()
		switch {
		case path == "/v1":
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(struct {
				*State
				Bins      []Bin
				Simulator bool
			}{s, s.bins(""), s.Image == simID})
		case path == "/metrics":
			fmt.Fprintf(w, "ks_api_requests_total %d\nks_api_failures_total %d\nks_api_microseconds_total %d\nks_reconciles_total %d\nks_reconcile_microseconds_total %d\nks_runtime_errors_total %d\nks_routes_total %d\nks_route_failures_total %d\nks_route_microseconds_total %d\n", stats.requests.Load(), stats.failures.Load(), stats.micros.Load(), c.Steps.Load(), c.Micros.Load(), c.Errors.Load(), router.Requests.Load(), router.Failed.Load(), router.Micros.Load())
			if d, ok := c.rt.(*Docker); ok {
				fmt.Fprintf(w, "ks_engine_calls_total %d\nks_engine_microseconds_total %d\n", d.Calls.Load(), d.Micros.Load())
			}
			for name, a := range s.Apps {
				fmt.Fprintf(w, "ks_desired{app=%q} %d\nks_healthy{app=%q} %d\nks_failures{app=%q} %d\nks_rollout_ms{app=%q} %d\n", name, a.Spec.Replicas, name, healthy(a), name, a.Failures, name, a.DurationMS)
				for _, p := range a.Replicas {
					fmt.Fprintf(w, "ks_memory_bytes{instance=%q} %d\nks_cpu_usec{instance=%q} %d\n", p.Name, p.Bytes, p.Name, p.CPUTime)
				}
			}
			for i, b := range s.bins("") {
				fmt.Fprintf(w, "ks_reserved_mcpu{worker=\"%d\"} %d\nks_reserved_mib{worker=\"%d\"} %d\n", i+1, b.Used.CPU, i+1, b.Used.Memory)
			}
		case strings.HasPrefix(path, "/service/"):
			router.Requests.Add(1)
			b, e := router.route(r.Context(), strings.TrimPrefix(path, "/service/"))
			router.Micros.Add(uint64(time.Since(start).Microseconds()))
			if e != nil {
				router.Failed.Add(1)
				fail(503)
				return
			}
			w.Write(b)
		case strings.HasPrefix(path, "/logs/"):
			a := s.Apps[strings.TrimPrefix(path, "/logs/")]
			if a == nil {
				fail(404)
				return
			}
			for _, p := range a.Replicas {
				line, e := c.rt.Logs(r.Context(), p)
				if e == nil {
					fmt.Fprintln(w, line)
				}
			}
		default:
			fail(404)
		}
	})
}
