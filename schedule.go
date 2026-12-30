package main

import "math"

type Bin struct {
	Cap, Used, Requested Resources
	Excluded             bool
}

func inventory() []Bin {
	return []Bin{{Cap: Resources{1000, 512}}, {Cap: Resources{750, 512}}, {Cap: Resources{1000, 384}}, {Cap: Resources{750, 384}}}
}

var policies = []string{"first", "round", "tight", "balance"}

// Minimize residual share, charging two units per unit of residual skew.
func place(bins []Bin, r Resources, policy string, pin, cursor int) (int, float64) {
	best, score := -1, math.Inf(1)
	for step := range bins {
		i := step
		if policy == "round" {
			i = (step + cursor) % len(bins)
		}
		b := bins[i]
		if b.Excluded || pin > 0 && pin != i+1 || !r.Fits(b.Cap.Sub(b.Used)) {
			continue
		}
		if policy == "first" || policy == "round" {
			return i, 0
		}
		left := b.Cap.Sub(b.Used).Sub(r)
		cpu, mem := float64(left.CPU)/float64(b.Cap.CPU), float64(left.Memory)/float64(b.Cap.Memory)
		cost := cpu + mem
		if policy == "balance" {
			cost += 2 * math.Abs(cpu-mem)
		}
		if cost < score {
			best, score = i, cost
		}
	}
	return best, score
}
