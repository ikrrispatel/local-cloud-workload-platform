package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"regexp"
	"unicode/utf8"
)

const simID = "sha256:0000000000000000000000000000000000000000000000000000000000000000"

var errInvalid = errors.New("invalid v1 input")
var identity = regexp.MustCompile("^[a-z][a-z0-9-]{0,23}$")
var digest = regexp.MustCompile("^sha256:[0-9a-f]{64}$")

type Resources struct{ CPU, Memory int }

func (r Resources) Add(s Resources) Resources { return Resources{r.CPU + s.CPU, r.Memory + s.Memory} }
func (r Resources) Sub(s Resources) Resources { return Resources{r.CPU - s.CPU, r.Memory - s.Memory} }
func (r Resources) Fits(s Resources) bool     { return r.CPU <= s.CPU && r.Memory <= s.Memory }

type Spec struct {
	Version, Name, Image, Command, Args, Region string
	Request, Limit                              Resources
	Port, Replicas                              int
	Strategy, Restart, Health                   string
	Worker                                      int
	Spread                                      bool
}

func (s *Spec) validate(image string) error {
	if s.Strategy == "" {
		s.Strategy = "rolling"
	}
	if s.Restart == "" {
		s.Restart = "always"
	}
	if s.Health == "" {
		s.Health = "http"
	}
	if s.Version != "v1" || !identity.MatchString(s.Name) || !digest.MatchString(s.Image) || s.Image != image || s.Command != "serve" && s.Command != "worker" || !identity.MatchString(s.Args) || s.Region != "" && s.Region != "west" && s.Region != "east" || s.Port != 8080 || s.Replicas < 0 || s.Replicas > 8 || s.Worker < 0 || s.Worker > 4 || s.Strategy != "rolling" && s.Strategy != "recreate" || s.Restart != "always" && s.Restart != "never" || s.Health != "http" && s.Health != "fail" || !(Resources{10, 16}).Fits(s.Request) || !s.Request.Fits(s.Limit) || !s.Limit.Fits(Resources{1000, 512}) || s.Limit.Memory < 32 {
		return errInvalid
	}
	return nil
}

// Walk the closed object schema first. encoding/json alone folds case and accepts duplicate keys.
func strict(b []byte, out any) error {
	if len(b) > 8192 || !utf8.Valid(b) {
		return errInvalid
	}
	d := json.NewDecoder(bytes.NewReader(b))
	var visit func(reflect.Type) bool
	visit = func(t reflect.Type) bool {
		v, e := d.Token()
		if e != nil || v == nil {
			return false
		}
		if t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		if t.Kind() != reflect.Struct {
			_, nested := v.(json.Delim)
			return !nested
		}
		if v != json.Delim('{') {
			return false
		}
		seen := map[string]bool{}
		for d.More() {
			k, e := d.Token()
			key, ok := k.(string)
			if e != nil || !ok || seen[key] {
				return false
			}
			seen[key] = true
			f, ok := t.FieldByName(key)
			if !ok || !visit(f.Type) {
				return false
			}
		}
		if t == reflect.TypeOf(Spec{}) && !seen["Replicas"] {
			return false
		}
		end, e := d.Token()
		return e == nil && end == json.Delim('}')
	}
	if !visit(reflect.TypeOf(out).Elem()) {
		return errInvalid
	}
	if _, e := d.Token(); e != io.EOF || json.Unmarshal(b, out) != nil {
		return errInvalid
	}
	return nil
}
