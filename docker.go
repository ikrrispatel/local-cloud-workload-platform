package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const ownerKey = "io.keelsprig.owner"

var runtimeID = regexp.MustCompile("^[a-f0-9]{64}$")

type Docker struct {
	owner, image, network string
	client                *http.Client
	Calls, Micros         atomic.Uint64
}

func noRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
func engine(socket string, s *State) *Docker {
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{Timeout: time.Second}).DialContext(ctx, "unix", socket)
	}}
	return &Docker{owner: s.Owner, image: s.Image, network: "ks-" + s.Owner, client: &http.Client{Transport: tr, CheckRedirect: noRedirect}}
}
func (d *Docker) request(ctx context.Context, method, path string, in any) (*http.Response, error) {
	var body io.Reader
	if in != nil {
		b, e := json.Marshal(in)
		if e != nil {
			return nil, e
		}
		body = bytes.NewReader(b)
	}
	req, e := http.NewRequestWithContext(ctx, method, "http://docker/v1.45/"+path, body)
	if e != nil {
		return nil, e
	}
	req.Header.Set("Content-Type", "application/json")
	resp, e := d.client.Do(req)
	if e != nil {
		return nil, e
	}
	if resp.StatusCode >= 300 {
		resp.Body.Close()
		if resp.StatusCode == 404 {
			return nil, errMissing
		}
		return nil, fmt.Errorf("engine HTTP %d", resp.StatusCode)
	}
	return resp, nil
}
func (d *Docker) call(ctx context.Context, method, path string, in, out any) error {
	start := time.Now()
	defer func() { d.Calls.Add(1); d.Micros.Add(uint64(time.Since(start).Microseconds())) }()
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	resp, e := d.request(ctx, method, path, in)
	if e != nil {
		return e
	}
	defer resp.Body.Close()
	if out == nil {
		return nil
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out)
}

type object map[string]any
type networkInfo struct {
	Driver  string
	Options map[string]string
	ID      string
	Labels  map[string]string
}

func (d *Docker) net(ctx context.Context) (networkInfo, error) {
	var n networkInfo
	e := d.call(ctx, "GET", "networks/"+d.network, nil, &n)
	if e == nil && (n.Driver != "bridge" || n.Options["com.docker.network.bridge.enable_icc"] != "false" || n.Labels[ownerKey] != d.owner || !runtimeID.MatchString(n.ID)) {
		e = errForeign
	}
	return n, e
}
func (d *Docker) Verify(ctx context.Context) error {
	var im struct {
		ID     string
		Config struct {
			Labels  map[string]string
			Volumes map[string]any
		}
	}
	if e := d.call(ctx, "GET", "images/"+d.image+"/json", nil, &im); e != nil {
		return e
	}
	if im.ID != d.image || im.Config.Labels["io.keelsprig.fixture"] != "v1" || len(im.Config.Volumes) > 0 {
		return errForeign
	}
	_, e := d.net(ctx)
	if errors.Is(e, errMissing) {
		e = d.call(ctx, "POST", "networks/create", object{"Name": d.network, "Driver": "bridge", "Labels": object{ownerKey: d.owner}, "Options": object{"com.docker.network.bridge.enable_icc": "false"}}, nil)
	}
	return e
}
func (d *Docker) Create(ctx context.Context, r *Replica) error {
	if r.Spec.Image != d.image || r.Spec.validate(d.image) != nil || !strings.HasPrefix(r.Name, d.network+"-") {
		return errInvalid
	}
	n, e := d.net(ctx)
	if e != nil {
		return e
	}
	s := r.Spec
	host := object{"NetworkMode": n.ID, "PortBindings": object{"8080/tcp": []object{{"HostIp": "127.0.0.1", "HostPort": "0"}}}, "ReadonlyRootfs": true, "CapDrop": []string{"ALL"}, "SecurityOpt": []string{"no-new-privileges"}, "PidsLimit": 32, "NanoCpus": int64(s.Limit.CPU) * 1e6, "Memory": s.Limit.Memory << 20, "MemorySwap": s.Limit.Memory << 20, "LogConfig": object{"Type": "json-file", "Config": object{"max-size": "1m", "max-file": "1"}}}
	return d.call(ctx, "POST", "containers/create?name="+url.QueryEscape(r.Name), object{"Image": d.image, "Entrypoint": []string{"/service"}, "Cmd": []string{s.Command, s.Args}, "User": "65532:65532", "Env": []string{"INSTANCE=" + r.Name, "REGION=" + s.Region, "PROBE=" + s.Health}, "ExposedPorts": object{"8080/tcp": object{}}, "Labels": object{ownerKey: d.owner, "io.keelsprig.replica": r.Name}, "HostConfig": host}, nil)
}

type inspection struct {
	Mounts          []object
	ID, Image, Name string
	Config          struct {
		Labels map[string]string
		User   string
	}
	HostConfig struct {
		ReadonlyRootfs, Privileged              bool
		NanoCpus, Memory, PidsLimit, MemorySwap int64
		CapAdd                                  []string
		CapDrop, SecurityOpt                    []string
	}
	State           struct{ Status string }
	NetworkSettings struct {
		Ports map[string][]struct{ HostIP, HostPort string }
	}
}

func (d *Docker) inspect(ctx context.Context, r *Replica) (inspection, error) {
	var x inspection
	e := d.call(ctx, "GET", "containers/"+url.PathEscape(r.Name)+"/json", nil, &x)
	if e == nil && (!runtimeID.MatchString(x.ID) || r.ID != "" && x.ID != r.ID || x.Name != "/"+r.Name || x.Config.Labels[ownerKey] != d.owner || x.Config.Labels["io.keelsprig.replica"] != r.Name || x.Image != d.image) {
		e = errForeign
	}
	return x, e
}

var localHTTP = &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 4, IdleConnTimeout: 5 * time.Second}, Timeout: 500 * time.Millisecond, CheckRedirect: noRedirect}

func fetch(ctx context.Context, port int, path string) ([]byte, error) {
	if port < 1024 || port > 65535 {
		return nil, errInvalid
	}
	req, e := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("http://127.0.0.1:%d%s", port, path), nil)
	if e != nil {
		return nil, e
	}
	res, e := localHTTP.Do(req)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, errInvalid
	}
	return io.ReadAll(io.LimitReader(res.Body, 4096))
}
func (d *Docker) Inspect(ctx context.Context, r *Replica) (Observation, error) {
	x, e := d.inspect(ctx, r)
	if e != nil {
		return Observation{}, e
	}
	o := Observation{ID: x.ID, Status: x.State.Status}
	h := x.HostConfig
	l := r.Spec.Limit
	o.Drift = len(x.Mounts) != 0 || len(h.CapAdd) != 0 || h.MemorySwap != h.Memory || h.Privileged || !h.ReadonlyRootfs || h.NanoCpus != int64(l.CPU)*1e6 || h.Memory != int64(l.Memory)<<20 || h.PidsLimit != 32 || x.Config.User != "65532:65532" || strings.Join(h.CapDrop, ",") != "ALL" || strings.Join(h.SecurityOpt, ",") != "no-new-privileges"
	if o.Status != "running" || o.Drift {
		return o, nil
	}
	ports := x.NetworkSettings.Ports["8080/tcp"]
	if len(ports) != 1 || ports[0].HostIP != "127.0.0.1" {
		return o, nil
	}
	o.Port, _ = strconv.Atoi(ports[0].HostPort)
	b, e := fetch(ctx, o.Port, "/ready")
	if e != nil {
		return o, nil
	}
	var p struct {
		Name, CPU, Memory, Pids string
		Ready                   bool
		Bytes                   uint64 `json:"Bytes,string"`
		CPUTime                 uint64
		UID                     int
	}
	if json.Unmarshal(b, &p) != nil || p.Name != r.Name {
		return o, nil
	}
	o.Drift = p.UID != 65532 || p.CPU != fmt.Sprintf("%d 100000", l.CPU*100) || p.Memory != strconv.Itoa(l.Memory<<20) || p.Pids != "32"
	o.Ready = p.Ready && !o.Drift
	o.CPUTime = p.CPUTime
	o.Bytes = p.Bytes
	return o, nil
}
func (d *Docker) owned(ctx context.Context, r *Replica, method, op string) error {
	if r.ID == "" {
		return errForeign
	}
	x, e := d.inspect(ctx, r)
	if e != nil {
		return e
	}
	return d.call(ctx, method, "containers/"+x.ID+op, nil, nil)
}
func (d *Docker) Start(c context.Context, r *Replica) error  { return d.owned(c, r, "POST", "/start") }
func (d *Docker) Stop(c context.Context, r *Replica) error   { return d.owned(c, r, "POST", "/stop?t=1") }
func (d *Docker) Remove(c context.Context, r *Replica) error { return d.owned(c, r, "DELETE", "") }
func (d *Docker) Logs(ctx context.Context, r *Replica) (string, error) {
	x, e := d.inspect(ctx, r)
	if e != nil {
		return "", e
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	res, e := d.request(ctx, "GET", "containers/"+x.ID+"/logs?stdout=1&tail=8", nil)
	if e != nil {
		return "", e
	}
	defer res.Body.Close()
	b, e := io.ReadAll(io.LimitReader(res.Body, 4096))
	line := "started " + r.Name + " " + r.Spec.Args
	if bytes.Contains(b, []byte(line+"\n")) {
		return line, e
	}
	return "[redacted]", e
}
func (d *Docker) filter() string {
	v, _ := json.Marshal(map[string][]string{"label": {ownerKey + "=" + d.owner}})
	return url.QueryEscape(string(v))
}
func (d *Docker) Events(ctx context.Context, ch chan<- struct{}) {
	res, e := d.request(ctx, "GET", "events?filters="+d.filter(), nil)
	if e != nil {
		return
	}
	defer res.Body.Close()
	dec := json.NewDecoder(res.Body)
	for {
		var v struct{ Action string }
		if dec.Decode(&v) != nil {
			return
		}
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// Integration teardown only. Never delete by mutable name or prefix.
func (d *Docker) cleanup(ctx context.Context) error {
	var all []struct {
		ID     string
		Labels map[string]string
	}
	if e := d.call(ctx, "GET", "containers/json?all=1&filters="+d.filter(), nil, &all); e != nil {
		return e
	}
	for _, x := range all {
		r := &Replica{ID: x.ID, Name: x.Labels["io.keelsprig.replica"]}
		if e := d.owned(ctx, r, "DELETE", "?force=1"); e != nil {
			return e
		}
	}
	n, e := d.net(ctx)
	if errors.Is(e, errMissing) {
		return nil
	}
	if e != nil {
		return e
	}
	return d.call(ctx, "DELETE", "networks/"+n.ID, nil, nil)
}

// Only a delayed Create can leave a never-started container outside durable intent.
// Ignore running objects and any foreign or newer incarnation.
func (d *Docker) reap(ctx context.Context, s *State) error {
	var list []struct {
		ID, State string
		Labels    map[string]string
	}
	if e := d.call(ctx, "GET", "containers/json?all=1&filters="+d.filter(), nil, &list); e != nil {
		return e
	}
	known := map[string]bool{}
	for _, a := range s.Apps {
		for _, r := range a.Replicas {
			known[r.Name] = true
		}
	}
	for _, x := range list {
		name := x.Labels["io.keelsprig.replica"]
		prefix := d.network + "-"
		seq, e := strconv.Atoi(strings.TrimPrefix(name, prefix))
		if x.State != "created" || known[name] || e != nil || !strings.HasPrefix(name, prefix) || seq < 1 || seq > s.Serial {
			continue
		}
		r := &Replica{Name: name, ID: x.ID}
		info, e := d.inspect(ctx, r)
		if e != nil {
			return e
		}
		if info.State.Status == "created" {
			if e = d.Remove(ctx, r); e != nil {
				return e
			}
		}
	}
	return nil
}
