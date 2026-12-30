package main

import (
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

func TestStore(t *testing.T) {
	dir := t.TempDir()
	db, e := openStore(dir, simID)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = openStore(dir, simID); e == nil {
		t.Fatal("second owner")
	}
	var wins atomic.Int32
	var wg sync.WaitGroup
	for range 24 {
		wg.Go(func() {
			if db.change(Change{Action: "apply", Spec: example()}) == nil {
				wins.Add(1)
			}
		})
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatal(wins.Load())
	}
	s := example()
	s.Replicas = 8
	s.Limit.CPU = 1000
	if db.change(Change{Action: "apply", Spec: s, Generation: 1}) == nil {
		t.Fatal("quota")
	}
	db.close()
	if e = os.WriteFile(filepath.Join(dir, "next"), []byte("{"), 0600); e != nil {
		t.Fatal(e)
	}
	db, e = openStore(dir, simID)
	if e != nil {
		t.Fatal(e)
	}
	defer db.close()
	if db.load().Apps["atlas"].Generation != 1 {
		t.Fatal("lost update")
	}
	if db.change(Change{Action: "scale", Name: "atlas", Count: new(1), Generation: 1}) != nil || db.change(Change{Action: "rollback", Name: "atlas", Generation: 2}) != nil {
		t.Fatal("revision")
	}
	if db.load().Apps["atlas"].Spec.Replicas != 2 {
		t.Fatal("rollback")
	}
}
