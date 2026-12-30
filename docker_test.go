package main

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
)

func realEngine(t *testing.T) (*Docker, *Store) {
	t.Helper()
	image := os.Getenv("KS_IMAGE")
	if image == "" {
		t.Skip("set KS_IMAGE for Docker")
	}
	db, e := openStore(t.TempDir(), image)
	if e != nil {
		t.Fatal(e)
	}
	d := engine(os.Getenv("KS_SOCKET"), db.load())
	ctx := context.Background()
	t.Cleanup(func() {
		defer db.close()
		if e := d.cleanup(ctx); e != nil {
			t.Error("cleanup", e)
		}
	})
	if e = d.Verify(ctx); e != nil {
		t.Fatal(e)
	}
	return d, db
}
func TestDocker(t *testing.T) {
	d, db := realEngine(t)
	ctx := context.Background()
	r := &Replica{Name: "ks-" + d.owner + "-1", Spec: example()}
	r.Spec.Image = d.image
	begin := time.Now()
	if e := d.Create(ctx, r); e != nil {
		t.Fatal(e)
	}
	x, e := d.Inspect(ctx, r)
	if e != nil {
		t.Fatal(e)
	}
	r.ID = x.ID
	created := time.Since(begin)
	if e = d.Start(ctx, r); e != nil {
		t.Fatal(e)
	}
	started := time.Since(begin)
	for range 50 {
		x, e = d.Inspect(ctx, r)
		if x.Ready {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !x.Ready || x.Drift || x.Bytes == 0 {
		b, err := fetch(ctx, x.Port, "/ready")
		t.Logf("ready %q %v", b, err)
		t.Log(d.Logs(ctx, r))
		t.Fatalf("%+v %v", x, e)
	}
	t.Logf("image=%s create=%v start=%v ready=%v memory.current=%d cpu_usec=%d", db.load().Image, created, started-created, time.Since(begin), x.Bytes, x.CPUTime)
	if log, e := d.Logs(ctx, r); e != nil || log == "" {
		t.Fatal(log, e)
	}
	other := *r
	other.ID = "foreign"
	if !errors.Is(d.Remove(ctx, &other), errForeign) {
		t.Fatal("ownership")
	}
	if d.Stop(ctx, r) != nil || d.Remove(ctx, r) != nil {
		t.Fatal("remove")
	}
	if _, e = d.Inspect(ctx, r); !errors.Is(e, errMissing) {
		t.Fatal(e)
	}
}
