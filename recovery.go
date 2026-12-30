package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
)

func privateDir(dir string) error {
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	f, e := os.Lstat(dir)
	if e != nil {
		return e
	}
	if !f.IsDir() || f.Mode().Perm()&077 != 0 || f.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) {
		return errInvalid
	}
	return nil
}
func privateOpen(path string, flags int) (*os.File, error) {
	f, e := os.OpenFile(path, flags|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0600)
	if e != nil {
		return nil, e
	}
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&077 != 0 || st.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) || st.Sys().(*syscall.Stat_t).Nlink != 1 {
		f.Close()
		return nil, errInvalid
	}
	return f, nil
}
func privateRead(path string) ([]byte, error) {
	f, e := privateOpen(path, os.O_RDONLY)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, 1<<20))
}

var ownerID = regexp.MustCompile("^[0-9a-f]{32}$")

func (s *State) valid(b []byte, image string) bool {
	canonical, e := json.Marshal(s)
	if e != nil || !bytes.Equal(b, canonical) || s.Format != 1 || s.Image != image || s.Apps == nil || len(s.Apps) > 16 || !ownerID.MatchString(s.Owner) || s.Serial < 0 || s.Sequence < 0 || len(s.Events) > 128 {
		return false
	}
	seen := map[string]bool{}
	prefix := "ks-" + s.Owner + "-"
	count := 0
	total := Resources{}
	for name, a := range s.Apps {
		validSpec := func(spec Spec) bool { v := spec; return v.Name == name && v.validate(image) == nil && v == spec }
		if a == nil || !validSpec(a.Spec) || a.Generation > s.Sequence || a.Revision < 1 || a.Revision > a.Generation || len(a.History) > 8 || len(a.Replicas) > 9 || a.Failures < 0 {
			return false
		}
		for _, h := range a.History {
			if !validSpec(h.Spec) || h.Generation < 1 || h.Generation >= a.Generation {
				return false
			}
		}
		for range a.Spec.Replicas {
			count++
			total = total.Add(a.Spec.Limit)
		}
		for _, r := range a.Replicas {
			if r == nil || !validSpec(r.Spec) || r.Worker < 1 || r.Worker > 4 || r.Revision < 1 || r.Revision > a.Generation || seen[r.Name] || !strings.HasPrefix(r.Name, prefix) || !slices.Contains([]string{"Scheduled", "Starting", "Healthy", "Unknown", "Stopping", "Degraded"}, r.Phase) {
				return false
			}
			n, e := strconv.Atoi(strings.TrimPrefix(r.Name, prefix))
			if e != nil || n < 1 || n > s.Serial || prefix+strconv.Itoa(n) != r.Name {
				return false
			}
			if r.ID != "" && image != simID && !runtimeID.MatchString(r.ID) {
				return false
			}
			seen[r.Name] = true
		}
	}
	for _, x := range s.bins("") {
		if !x.Used.Fits(x.Cap) {
			return false
		}
	}
	return count <= 24 && total.Fits(Resources{3500, 1792})
}

// Simulated objects are process-local. Reset their reservations without spending the fault budget.
func (db *Store) resetSim() error {
	return db.edit(func(s *State) error {
		if s.Image != simID {
			return errInvalid
		}
		for _, a := range s.Apps {
			a.Replicas = nil
			a.Phase = "Pending"
			s.event(a, "simulator restarted")
		}
		return nil
	})
}
