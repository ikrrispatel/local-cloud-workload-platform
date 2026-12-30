package main

func healthy(a *App) int {
	n := 0
	for _, r := range a.Replicas {
		if r.Phase == "Healthy" {
			n++
		}
	}
	return n
}

// Advance one decision per pass. Old healthy instances may retire only behind a ready replacement.
func (s *State) plan(a *App) {
	want := a.Spec.Replicas
	a.Phase = "Deploying"
	var old, victim *Replica
	for _, r := range a.Replicas {
		if r.Phase == "Stopping" {
			return
		}
		if r.Revision != a.Revision && (old == nil || r.Phase != "Healthy") {
			old = r
		}
		if victim == nil || r.Phase != "Healthy" {
			victim = r
		}
	}
	if old != nil {
		if a.Spec.Strategy == "recreate" || old.Phase != "Healthy" || healthy(a) > want {
			old.Phase = "Stopping"
			return
		}
		if len(a.Replicas) <= want {
			s.reserve(a)
		}
		return
	}
	switch {
	case len(a.Replicas) > want:
		victim.Phase = "Stopping"
	case len(a.Replicas) < want:
		s.reserve(a)
	case healthy(a) == want:
		a.Phase = "Ready"
		if a.DurationMS == 0 {
			a.DurationMS = max(1, now()-a.Changed)
			s.event(a, "converged")
		}
	}
}
