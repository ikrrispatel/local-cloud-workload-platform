package main

import (
	"math/rand"
	"testing"
)

func TestPlace(t *testing.T) {
	r := rand.New(rand.NewSource(19))
	for trial := 0; trial < 5000; trial++ {
		bins := inventory()
		for i := range bins {
			bins[i].Used = Resources{r.Intn(1001), r.Intn(513)}
		}
		req := Resources{1 + r.Intn(1100), 1 + r.Intn(600)}
		pin := r.Intn(5)
		for _, p := range policies {
			b, score := place(bins, req, p, pin, trial)
			exists := false
			for i, x := range bins {
				fits := x.Used.CPU+req.CPU <= x.Cap.CPU && x.Used.Memory+req.Memory <= x.Cap.Memory && (pin == 0 || pin == i+1)
				exists = exists || fits
				if i == b && !fits {
					t.Fatal(trial, p, b, score)
				}
			}
			if exists != (b >= 0) {
				t.Fatal(trial, p, b)
			}
		}
	}
}
