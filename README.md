# KeelSprig

**A single-host workload controller for studying the gap between durable intent and a running container.** Apply a small JSON specification, watch resource reservations converge, interrupt a deployment and measure what clients experience. Go implements scheduling, persistence, rollout, recovery, the local API and CLI. Docker runs the reviewed workload. There is no dependency on a running Kubernetes cluster.

![Local Docker service and three panels showing resource reservations, replica health and event history](reports/docker-1360.png)

## Try the simulator

Use Go 1.27.5 on macOS or Linux with a private local workspace. These commands create a mode 0600 bearer token. Keep it out of logs and shell history. In the dashboard enter the contents of the local token file using a trusted editor. The simulator models process transitions without running containers.

~~~sh
go build -o keelsprig .
./keelsprig init
./keelsprig validate examples/demo.json
./keelsprig serve
~~~

Open [the local console](http://127.0.0.1:8787/). In another terminal in this directory, run the following commands against a **fresh** state directory. Wait for Ready before requesting traffic. Use the current Generation from inspect whenever another change has already run.

~~~sh
./keelsprig deploy examples/demo.json 0
./keelsprig inspect
./keelsprig request atlas
./keelsprig logs atlas
./keelsprig scale atlas 1 3
./keelsprig rollback atlas 2
./keelsprig metrics
./keelsprig delete atlas 3
~~~

## Run real containers

Use a personal, trusted Docker installation with cgroup v2 and a local Unix socket. The controller has privileged access to the daemon. Review [the boundaries](docs/security.md) first. Use a separate home for each runtime and image. In both terminals export the **same** image ID and paths. Build once, then reuse the printed full ID. On Linux the socket is commonly /var/run/docker.sock.

~~~sh
export KS_HOME="$PWD/.ks/docker"
export KS_SOCKET="$HOME/.docker/run/docker.sock"
export KS_IMAGE="$(scripts/image.sh)"
printf '%s\n' "$KS_IMAGE"
./keelsprig init
./keelsprig serve
~~~

Repeat the CLI sequence above. Stop with Ctrl-C after deleting workloads and observing empty inventory. Stopping the controller alone leaves services and the owner bridge intact for recovery. Keep the state directory with its daemon. Never clone a live operator directory or run multiple controllers against copied state. The integration tests provision separate identities and remove their own containers and networks. A normal deployment intentionally retains the bridge for reuse.

## Reproduce the checks

~~~sh
make test
go test -race ./...
# With KS_SOCKET and KS_IMAGE set
go test -race -count=1 -v -run 'TestReal|TestDocker' .
make measure
(cd webtest && npm ci --ignore-scripts && npx playwright install chromium)
scripts/browser.sh
scripts/browser.sh --docker
~~~

The measurement and browser commands write reports, so use a disposable checkout for replication. No cloud provider needed. This version accepts the bundled HTTP and worker profiles only. All four workers share a daemon. No persistent user volumes, arbitrary image execution, encrypted secrets, tenant boundary or external cluster.

## Results and design

- [Specification, API and operational contract](docs/specification.md)
- [Architecture, scheduler and recovery invariants](docs/architecture.md)
- [Benchmarks, trade-offs and raw data](reports/results.md)
- [Independent technical review](reports/review.md) and [security findings](reports/security.md)
- [Reference matrix](references/REFERENCE_ANALYSIS.md) and [license review](references/LICENSE_REVIEW.md)
- [Interview lab](docs/interview.md) and [evidence-backed résumé material](reports/resume-evidence.md)

Developed with AI assistance. Tests and measurements are local. MIT licensed.

## When did placement improve?

Across 50 paired traces of 10,000 simulated arrivals each, the resource-aware policy admitted 77 more jobs in total than round-robin. The median difference was zero. Bursts favored round-robin. Each dot below is one paired difference computed from [the original data](reports/placement.csv). Squares show the average for each workload family.

![Admissions compared with round-robin for ten workload families](reports/placement.png)
