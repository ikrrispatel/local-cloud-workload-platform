package main

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type job struct {
	size            Resources
	pin, ttl, group int
}

func trace(n int, seed int64, kind string) []job {
	r := rand.New(rand.NewSource(seed))
	jobs := make([]job, n)
	for i := range jobs {
		j := job{Resources{50 + r.Intn(450), 16 + r.Intn(240)}, 0, 20 + r.Intn(80), i % 2}
		switch kind {
		case "uniform":
			j.size = Resources{200, 100}
		case "cpu":
			j.size.Memory = 32
		case "memory":
			j.size.CPU = 50
		case "fragmented":
			if j.group == 0 {
				j.size = Resources{550, 36}
			} else {
				j.size = Resources{65, 280}
			}
		case "affinity":
			if i%3 == 0 {
				j.pin = 1 + r.Intn(4)
			}
		case "oversize":
			if i%5 == 0 {
				j.size.Memory = 700
			}
		case "burst":
			j.ttl = 100 - i%100
		case "short":
			j.ttl = 1 + r.Intn(18)
		}
		jobs[i] = j
	}
	return jobs
}
func percentile(v []int64, q int) int64 { return v[(len(v)*q+99)/100-1] }
func TestCorpus(t *testing.T) {
	if os.Getenv("KS_MEASURE") == "" {
		t.Skip("opt-in")
	}
	f, e := os.Create("reports/placement.csv")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	fmt.Fprintln(f, "kind,n,seed,policy,admitted,quota_reject,pending,violations,mean_cpu,mean_memory,mean_skew,jain_group_rates,p50_ns,p95_ns,p99_ns,arrivals_sec")
	for _, kind := range []string{"uniform", "mixed", "cpu", "memory", "fragmented", "affinity", "oversize", "burst", "short", "quota"} {
		for _, n := range []int{100, 1000, 10000} {
			for seed := int64(19); seed < 24; seed++ {
				jobs := trace(n, seed, kind)
				for k := range policies {
					policy := policies[(k+int(seed))%len(policies)]
					bins := append(inventory(), inventory()...)
					type alloc struct {
						index int
						v     Resources
					}
					expiry := make([][]alloc, n+101)
					cursor, total, quotaRejects, live := 0, 0, 0, 0
					var groups [2]float64
					var cpu, mem, skew float64
					begin := time.Now()
					var costs []int64
					for i, j := range jobs {
						for _, a := range expiry[i] {
							bins[a.index].Used = bins[a.index].Used.Sub(a.v)
							live--
						}
						if kind == "quota" && live >= 8 {
							quotaRejects++
						} else {
							start := time.Now()
							slot, _ := place(bins, j.size, policy, j.pin, cursor)
							elapsed := time.Since(start).Nanoseconds()
							costs = append(costs, elapsed)
							if slot >= 0 {
								if j.pin != 0 && slot+1 != j.pin {
									t.Fatal("affinity")
								}
								cursor = (slot + 1) % len(bins)
								total++
								live++
								groups[j.group]++
								bins[slot].Used = bins[slot].Used.Add(j.size)
								expiry[i+j.ttl] = append(expiry[i+j.ttl], alloc{slot, j.size})
							}
						}
						for _, b := range bins {
							if b.Used.CPU < 0 || b.Used.Memory < 0 || b.Used.CPU > b.Cap.CPU || b.Used.Memory > b.Cap.Memory {
								t.Fatal("capacity")
							}
							x, y := float64(b.Used.CPU)/float64(b.Cap.CPU), float64(b.Used.Memory)/float64(b.Cap.Memory)
							cpu += x
							mem += y
							skew += math.Abs(x - y)
						}
					}
					duration := time.Since(begin)
					slices.Sort(costs)
					denom := float64(n * len(bins))
					jain := float64(total*total) / (2 * (groups[0]*groups[0] + groups[1]*groups[1]))
					fmt.Fprintf(f, "%s,%d,%d,%s,%d,%d,%d,0,%.5f,%.5f,%.5f,%.5f,%d,%d,%d,%.0f\n", kind, n, seed, policy, total, quotaRejects, n-total-quotaRejects, cpu/denom, mem/denom, skew/denom, jain, percentile(costs, 50), percentile(costs, 95), percentile(costs, 99), float64(n)/duration.Seconds())
				}
			}
		}
	}
	if f.Sync() != nil {
		t.Fatal("sync")
	}
}
func TestProfile(t *testing.T) {
	if os.Getenv("KS_MEASURE") == "" {
		t.Skip("opt-in")
	}
	c, _ := harness(t)
	for i := 1; i < 16; i++ {
		s := example()
		s.Name = fmt.Sprintf("a-%d", i)
		s.Replicas = 1
		s.Limit = Resources{100, 48}
		if e := c.db.change(Change{Action: "apply", Spec: s}); e != nil {
			t.Fatal(e)
		}
	}
	ticks(t, c, 12)
	for _, a := range c.db.load().Apps {
		if a.Phase != "Ready" {
			t.Fatal(a)
		}
	}
	h := api(c, "test", make(chan struct{}, 1))
	req := httptest.NewRequest("GET", "/v1", nil)
	req.Host = address
	req.Header.Set("Authorization", "Bearer test")
	for _, op := range []string{"noop-sync", "steady-step", "api-in-process"} {
		n := 200
		if op == "api-in-process" {
			n = 3000
		}
		var latency []int64
		begin := time.Now()
		for range n {
			start := time.Now()
			switch op {
			case "steady-step":
				if e := c.step(context.Background()); e != nil {
					t.Fatal(e)
				}
			case "noop-sync":
				if e := c.db.edit(func(*State) error { return nil }); e != nil {
					t.Fatal(e)
				}
			default:
				w := httptest.NewRecorder()
				h.ServeHTTP(w, req)
				if w.Code != 200 {
					t.Fatal(w.Code)
				}
			}
			latency = append(latency, time.Since(start).Microseconds())
		}
		duration := time.Since(begin)
		slices.Sort(latency)
		f, e := os.Stat(filepath.Join(c.db.dir, "state"))
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("%s n=%d ops/s=%.1f p50=%d p95=%d p99=%d us metadata=%d", op, n, float64(n)/duration.Seconds(), percentile(latency, 50), percentile(latency, 95), percentile(latency, 99), f.Size())
	}
}
