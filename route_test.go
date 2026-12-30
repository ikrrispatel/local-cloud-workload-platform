package main

import (
	"context"
	"strings"
	"sync"
	"testing"
)

func TestRoute(t *testing.T) {
	c, s := harness(t)
	ticks(t, c, 8)
	router := &Router{c: c}
	ctx := context.Background()
	var wg sync.WaitGroup
	var mu sync.Mutex
	seen := map[string]int{}
	for range 40 {
		wg.Go(func() {
			b, e := router.route(ctx, "atlas")
			if e != nil {
				t.Error(e)
				return
			}
			mu.Lock()
			seen[strings.Fields(string(b))[0]]++
			mu.Unlock()
		})
	}
	wg.Wait()
	if len(seen) != 2 {
		t.Fatal(seen)
	}
	for _, v := range seen {
		if v != 20 {
			t.Fatal(seen)
		}
	}
	for _, r := range c.db.load().Apps["atlas"].Replicas {
		_ = s.Stop(ctx, r)
	}
	if _, e := router.route(ctx, "atlas"); e == nil {
		t.Fatal("stale")
	}
	if _, e := router.route(ctx, "http://example.org"); e == nil {
		t.Fatal("external")
	}
}
