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
