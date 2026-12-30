// Controlled scratch workload. No general command interpreter or outbound client.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

func read(name string) string {
	b, _ := os.ReadFile("/sys/fs/cgroup/" + name)
	return strings.TrimSpace(string(b))
}
func main() {
	if len(os.Args) == 2 && os.Args[1] == "probe" {
		client := http.Client{Timeout: time.Second}
		res, e := client.Get("http://127.0.0.1:8080/ready")
		if e != nil {
			os.Exit(1)
		}
		defer res.Body.Close()
		var result struct{ Ready bool }
		if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&result) != nil || !result.Ready {
			os.Exit(1)
		}
		return
	}
	if len(os.Args) != 3 {
		os.Exit(2)
	}

	name, mode, version := os.Getenv("INSTANCE"), os.Args[1], os.Args[2]
	fmt.Println("started", name, version)
	srv := http.Server{Addr: ":8080", ReadTimeout: 2 * time.Second, WriteTimeout: 2 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ready":
			var cpu uint64
			fmt.Sscanf(read("cpu.stat"), "usage_usec %d", &cpu)
			json.NewEncoder(w).Encode(map[string]any{"Name": name, "Ready": os.Getenv("PROBE") == "http", "CPU": read("cpu.max"), "Memory": read("memory.max"), "Pids": read("pids.max"), "Bytes": read("memory.current"), "CPUTime": cpu, "UID": os.Getuid()})
		case "/":
			if mode != "serve" {
				http.NotFound(w, r)
				return
			}
			fmt.Fprintln(w, name, version, os.Getenv("REGION"))
		default:
			http.NotFound(w, r)
		}
	})}
	if err := srv.ListenAndServe(); err != nil {
		panic(err)
	}
}
