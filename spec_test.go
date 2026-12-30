package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func example() Spec {
	return Spec{Version: "v1", Name: "atlas", Image: simID, Command: "serve", Args: "blue", Port: 8080, Replicas: 2, Request: Resources{100, 32}, Limit: Resources{250, 64}}
}
func TestSpec(t *testing.T) {
	b, _ := json.Marshal(example())
	var s Spec
	if strict(b, &s) != nil || s.validate(simID) != nil || s.Strategy != "rolling" {
		t.Fatal(s)
	}
	for _, v := range []string{"Privileged", "Mounts", "env", "Name", "image", "Secret"} {
		if strict([]byte(`{"`+v+`":true,`+string(b[1:])), &s) == nil {
			t.Fatal(v)
		}
	}
	if strict(append(b, b...), &s) == nil {
		t.Fatal("trailing")
	}
	for _, v := range []string{"-1", "null", "0.5", "1000000000000000000000"} {
		s = Spec{}
		if strict([]byte(strings.Replace(string(b), `"CPU":100`, `"CPU":`+v, 1)), &s) == nil && s.validate(simID) == nil {
			t.Fatal(v)
		}
	}
	for _, f := range []func(*Spec){func(s *Spec) { s.Image = "tag" }, func(s *Spec) { s.Command = "sh" }, func(s *Spec) { s.Args = "$(id)" }, func(s *Spec) { s.Strategy = "swap" }, func(s *Spec) { s.Limit.Memory = 1 }} {
		s = example()
		f(&s)
		if s.validate(simID) == nil {
			t.Fatal(s)
		}
	}
}
func TestExplicitReplicaCount(t *testing.T) {
	b, _ := json.Marshal(example())
	var s Spec
	if strict([]byte(strings.Replace(string(b), `"Replicas":2,`, "", 1)), &s) == nil {
		t.Fatal("implicit scale to zero")
	}
}
