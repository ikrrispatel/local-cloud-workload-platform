package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type Replica struct {
	Name, ID, Phase                string
	Spec                           Spec
	Revision, Worker, Port, Misses int
	Created                        int64
	CPUTime, Bytes                 uint64
}
type Revision struct {
	Generation int
	Spec       Spec
}
type App struct {
	Spec                         Spec
	Generation, Revision         int
	History                      []Revision
	Replicas                     []*Replica
	Deleting                     bool
	Failures                     int
	RetryAt, Changed, DurationMS int64
	Phase, Reason                string
}
type Event struct {
	Time          int64
	Name, Message string
	Generation    int
}
type State struct {
	Format, Sequence, Serial int
	Owner, Image             string
	Apps                     map[string]*App
	Events                   []Event
}

func now() int64 { return time.Now().UnixMilli() }
func (s *State) event(a *App, msg string) {
	s.Events = append(s.Events, Event{now(), a.Spec.Name, msg, a.Generation})
	if len(s.Events) > 128 {
		s.Events = s.Events[len(s.Events)-128:]
	}
}
func (s *State) bins(app string) []Bin {
	b := inventory()
	for name, a := range s.Apps {
		for _, r := range a.Replicas {
			x := &b[r.Worker-1]
			x.Used = x.Used.Add(r.Spec.Limit)
			x.Requested = x.Requested.Add(r.Spec.Request)
			if name == app && a.Spec.Spread {
				x.Excluded = true
			}
		}
	}
	return b
}

type Store struct {
	mu      sync.Mutex
	current atomic.Pointer[State]
	dir     string
	lease   *os.File
}

func (db *Store) load() *State { return db.current.Load() }
func (db *Store) close()       { db.lease.Close() }
func openStore(dir, image string) (*Store, error) {
	if !digest.MatchString(image) {
		return nil, errInvalid
	}
	if e := privateDir(dir); e != nil {
		return nil, e
	}
	l, e := privateOpen(filepath.Join(dir, "lock"), os.O_CREATE|os.O_RDWR)
	if e != nil {
		return nil, e
	}
	if e = syscall.Flock(int(l.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		l.Close()
		return nil, e
	}
	db := &Store{dir: dir, lease: l}
	s := new(State)
	b, e := privateRead(filepath.Join(dir, "state"))
	if errors.Is(e, os.ErrNotExist) {
		var id [16]byte
		rand.Read(id[:])
		s = &State{Format: 1, Image: image, Owner: hex.EncodeToString(id[:]), Apps: map[string]*App{}}
		e = db.save(s)
	} else if e == nil {
		if json.Unmarshal(b, s) != nil || !s.valid(b, image) {
			e = errInvalid
		}
		db.current.Store(s)
	}
	if e != nil {
		db.close()
		return nil, e
	}
	return db, nil
}
func (db *Store) save(s *State) error {
	b, e := json.Marshal(s)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(db.dir, ".write-")
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, e = f.Write(b); e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if e = os.Rename(tmp, filepath.Join(db.dir, "state")); e != nil {
		return e
	}
	db.current.Store(s)
	d, e := os.Open(db.dir)
	if e != nil {
		return e
	}
	defer d.Close()
	return d.Sync()
}
func (db *Store) edit(fn func(*State) error) error {
	return db.editContext(context.Background(), fn)
}
func (db *Store) editContext(ctx context.Context, fn func(*State) error) error {
	for !db.mu.TryLock() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Millisecond):
		}
	}
	defer db.mu.Unlock()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	s := new(State)
	b, e := json.Marshal(db.load())
	if e != nil {
		return e
	}
	if e = json.Unmarshal(b, s); e != nil {
		return e
	}
	if e = fn(s); e != nil {
		return e
	}
	after, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if bytes.Equal(b, after) {
		return nil
	}
	return db.save(s)
}

var errConflict = errors.New("stale generation or deleting")
var errQuota = errors.New("project quota exceeded")

type Change struct {
	Action, Name string
	Generation   int
	Count        *int `json:"Count,omitempty"`
	Spec         Spec
}

func (db *Store) change(c Change) error {
	return db.changeContext(context.Background(), c)
}
func (db *Store) changeContext(ctx context.Context, c Change) error {
	return db.editContext(ctx, func(s *State) error {
		name := c.Name
		if c.Action == "apply" {
			if name != "" || c.Count != nil {
				return errInvalid
			}
			name = c.Spec.Name
		} else if c.Spec != (Spec{}) || c.Action != "scale" && c.Count != nil {
			return errInvalid
		}
		if !identity.MatchString(name) {
			return errInvalid
		}
		a := s.Apps[name]
		if a == nil {
			if c.Generation != 0 || c.Action != "apply" {
				return errConflict
			}
			if len(s.Apps) >= 16 {
				return errQuota
			}
			a = &App{}
			s.Apps[name] = a
		}
		if a.Generation != c.Generation || a.Deleting {
			return errConflict
		}
		old := a.Spec
		next := old
		switch c.Action {
		case "apply":
			next = c.Spec
		case "scale":
			if c.Count == nil {
				return errInvalid
			}
			next.Replicas = *c.Count
		case "rollback":
			if len(a.History) == 0 {
				return errConflict
			}
			next = a.History[len(a.History)-1].Spec
		case "delete":
			a.Deleting = true
			next.Replicas = 0
		default:
			return errInvalid
		}
		if e := next.validate(s.Image); e != nil {
			return e
		}
		if a.Generation > 0 {
			a.History = append(a.History, Revision{a.Generation, old})
			if len(a.History) > 8 {
				a.History = a.History[1:]
			}
		}
		s.Sequence++
		a.Generation = s.Sequence
		old.Replicas = next.Replicas
		if old != next {
			a.Revision = s.Sequence
		}
		for _, r := range a.Replicas {
			spec := r.Spec
			spec.Replicas = next.Replicas
			if spec == next && r.Phase != "Stopping" {
				r.Revision = a.Revision
			}
		}
		a.Spec = next
		a.Phase = "Pending"
		a.Changed = now()
		a.DurationMS = 0
		a.Failures = 0
		a.RetryAt = 0
		a.Reason = ""
		total := Resources{}
		count := 0
		for _, w := range s.Apps {
			for range w.Spec.Replicas {
				count++
				total = total.Add(w.Spec.Limit)
			}
		}
		if count > 24 || !total.Fits(Resources{3500, 1792}) {
			return errQuota
		}
		s.event(a, c.Action)
		return nil
	})
}
