package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

const address = "127.0.0.1:8787"

func main() {
	if e := run(os.Args[1:]); e != nil {
		log.Fatal(e)
	}
}
func run(args []string) error {
	home := os.Getenv("KS_HOME")
	if home == "" {
		home = ".ks"
	}
	image := os.Getenv("KS_IMAGE")
	if image == "" {
		image = simID
	}
	if len(args) == 0 {
		return errors.New("init | serve | validate FILE | deploy FILE GENERATION | scale NAME GENERATION COUNT | rollback/delete NAME GENERATION | inspect | logs NAME | metrics | request NAME")
	}
	path := filepath.Join(home, "token")
	cmd := args[0]
	if cmd == "init" {
		if e := privateDir(home); e != nil {
			return e
		}
		f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			return e
		}
		defer f.Close()
		var b [32]byte
		rand.Read(b[:])
		_, e = f.WriteString(hex.EncodeToString(b[:]))
		return e
	}
	var spec Spec
	if cmd == "validate" || cmd == "deploy" {
		if len(args) < 2 {
			return errInvalid
		}
		f, e := os.Open(args[1])
		if e != nil {
			return e
		}
		defer f.Close()
		b, e := io.ReadAll(io.LimitReader(f, 8193))
		if e != nil {
			return e
		}
		if e = strict(b, &spec); e != nil {
			return e
		}
		if spec.Image == "" {
			spec.Image = image
		}
		if e = spec.validate(image); e != nil {
			return e
		}
		if cmd == "validate" {
			return json.NewEncoder(os.Stdout).Encode(spec)
		}
	}
	if e := privateDir(home); e != nil {
		return e
	}
	raw, e := privateRead(path)
	if e != nil {
		return e
	}
	token := string(raw)
	if !runtimeID.MatchString(token) {
		return errInvalid
	}
	method, endpoint := "GET", "v1"
	var body io.Reader
	switch cmd {
	case "serve":
		return serve(home, image, token)
	case "inspect":
	case "metrics":
		endpoint = cmd
	case "logs", "request":
		if len(args) != 2 || !identity.MatchString(args[1]) {
			return errInvalid
		}
		if cmd == "request" {
			cmd = "service"
		}
		endpoint = cmd + "/" + args[1]
	case "deploy", "scale", "rollback", "delete":
		if len(args) != 3 && cmd != "scale" || cmd == "scale" && len(args) != 4 {
			return errInvalid
		}
		g, e := strconv.Atoi(args[2])
		if e != nil {
			return errInvalid
		}
		change := Change{Action: cmd, Generation: g, Name: args[1]}
		if cmd == "deploy" {
			change.Action = "apply"
			change.Name = ""
			change.Spec = spec
		} else if !identity.MatchString(args[1]) {
			return errInvalid
		}
		if cmd == "scale" {
			v, e := strconv.Atoi(args[3])
			if e != nil {
				return errInvalid
			}
			change.Count = &v
		}
		method = "POST"
		b, _ := json.Marshal(change)
		body = bytes.NewReader(b)
	default:
		return errInvalid
	}
	req, e := http.NewRequest(method, "http://"+address+"/"+endpoint, body)
	if e != nil {
		return e
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Transport: &http.Transport{}, Timeout: 8 * time.Second, CheckRedirect: noRedirect}
	res, e := client.Do(req)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return errors.New(res.Status)
	}
	_, e = io.Copy(os.Stdout, io.LimitReader(res.Body, 1<<20))
	return e
}
func serve(home, image, token string) error {
	db, e := openStore(home, image)
	if e != nil {
		return e
	}
	defer db.close()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	var rt Runtime = simulate()
	if image == simID {
		if e = db.resetSim(); e != nil {
			return e
		}
	}
	if image != simID {
		socket := os.Getenv("KS_SOCKET")
		if !filepath.IsAbs(socket) {
			return errors.New("set KS_SOCKET to a local absolute Docker socket path")
		}
		rt = engine(socket, db.load())
		if e = rt.Verify(ctx); e != nil {
			return e
		}
	}
	c := &Controller{db: db, rt: rt}
	wake := make(chan struct{}, 1)
	go rt.Events(ctx, wake)
	srv := http.Server{Addr: address, Handler: api(c, token, wake), ReadTimeout: 3 * time.Second, WriteTimeout: 8 * time.Second, IdleTimeout: 15 * time.Second, MaxHeaderBytes: 8192}
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	log.Printf("http://%s simulator=%v", address, image == simID)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case e := <-done:
			return e
		case <-ctx.Done():
			stop, end := context.WithTimeout(context.Background(), 8*time.Second)
			defer end()
			return srv.Shutdown(stop)
		case <-tick.C:
		case <-wake:
		}
		if e = c.step(ctx); e != nil {
			srv.Close()
			return e
		}
	}
}
