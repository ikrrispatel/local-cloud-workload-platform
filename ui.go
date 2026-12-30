package main

import (
	"embed"
	"net/http"
)

//go:embed ui/*
var files embed.FS

func static(w http.ResponseWriter, path string) bool {
	switch path {
	case "/":
		path = "/index.html"
	case "/app.js", "/app.css":
	default:
		return false
	}
	b, e := files.ReadFile("ui" + path)
	if e != nil {
		return false
	}
	w.Header().Set("Content-Type", map[string]string{"/index.html": "text/html", "/app.css": "text/css", "/app.js": "text/javascript"}[path]+"; charset=utf-8")
	w.Write(b)
	return true
}
