package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPI(t *testing.T) {
	c, _ := harness(t)
	ticks(t, c, 8)
	h := api(c, "synthetic-only", make(chan struct{}, 1))
	check := func(path, body, key string, code int) {
		t.Helper()
		method := "GET"
		if body != "" {
			method = "POST"
		}
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Host = "127.0.0.1:8787"
		r.Header.Set("Authorization", "Bearer "+key)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != code || strings.Contains(w.Body.String(), "synthetic-only") {
			t.Fatal(path, w.Code, w.Body.String())
		}
	}
	check("/v1", "", "", 401)
	check("/v1", `{}`, "bad", 401)
	check("/v1", `{"Count":null}`, "synthetic-only", 400)
	check("/v1", strings.Repeat("x", 8193), "synthetic-only", 413)
	check("/v1", "", "synthetic-only", 200)
	for _, p := range []string{"/metrics", "/service/atlas", "/logs/atlas"} {
		check(p, "", "synthetic-only", 200)
	}
	b := `{"Action":"scale","Name":"atlas","Count":0,"Generation":1}`
	check("/v1", b, "synthetic-only", http.StatusAccepted)
	check("/v1", b, "synthetic-only", 409)
}
