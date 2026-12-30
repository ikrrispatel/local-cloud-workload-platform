# Measured behavior · 2026-12-30

[Predefined protocol](protocol.md) · [host](dependencies.md) · [tests](tests.txt) · [coverage](coverage.txt) · [review](review.md)

## Two real HTTP replicas on Docker Desktop

The [race-instrumented trial](docker.txt) used a local Linux ARM64 scratch image identified by immutable ID. No pull was timed. TestDocker measured 23.58 ms for create plus inspect, 53.17 ms to start and a further 5.66 ms to observed readiness, 82.41 ms total. It checked a 250 mCPU cap, 64 MiB memory with equal swap ceiling, 32 PIDs, UID 65532, no added capabilities, read-only root, startup records and ownership refusal. The fixture reported 4,689,920 bytes and 9,765 µs CPU at that sample. A separate worker profile passed readiness and refused service traffic. These checks demonstrate selected controls only.

Run | Initial ms | Rolling ms · failures | Recreate ms · failures | Kill detected / start / ready ms · failures | Rollback ms · failures
---|---:|---:|---:|---:|---:
Poll | 1137 | 2070 · 0/80 | 1833 · 59/82 | 322 / 1319 / 1540 · 0/56 | 156 · 0/6
Event assisted | 471 | 1024 · 0/40 | 729 · 16/31 | 116 / 709 / 731 · 0/25 | 166 · 0/6

Two of two terminations recovered with one replacement each. One deliberately unhealthy revision per run crossed the failure threshold after 1705 and 1533 ms with 0/66 and 0/58 failed requests. Original IDs survived rollback. Zero owned containers left after deletion. Rolling reserved up to three slots and served 120/120 requests. Recreate peaked at two and served 38/113. A [coverage-instrumented repeat](docker-repeat.txt) preserved this direction and recorded another two successful replacements. Neither trial establishes zero downtime.

The comparison uses a 200 ms wait after each pass, with or without event wakeups. Production uses a one-second ticker. The event arm consumed 20 hints. Kill clocks include injection. Closed-loop probes wait 20 ms after each response and invoke the actual selector and HTTP backend in-process. Mean rolling route time including identity, probe and request was 4.90 and 4.76 ms. No external ingress or client authentication time included. Engine means across mixed operations including probes were 6.79 and 6.99 ms. Rolling includes reopening the store. Short, ordered trials and host warmup preclude causal or statistical performance claims.

## Synthetic placement replay

Run make measure to regenerate [600 rows](placement.csv) and [600 paired repeats](repeat.csv). The [summary](summary.txt) uses seeds 19–23, ten traces, 100, 1000 and 10000 arrivals each, four policies with rotated order. That is 555,000 distinct trace positions per policy per pass. Each trace reuses eight heterogeneous logical bins and expires allocations in arrival units. Synthetic sizes include deliberately infeasible and below-live-minimum requests. The quota variant caps live allocations at eight. Burst synchronizes expirations. Pinning restricts a subset to the first four bins. No Docker calls.

Policy | Admitted out of 500,000 at 10k | CPU / memory % | Skew | Median arrivals/s | p50 / p95 / p99 ns
---|---:|---:|---:|---:|---:
First | 224,906 | 64.99 / 63.81 | .2361 | 12,731,212 | 0 / 42 / 42
Round | 225,612 | 65.09 / 64.10 | .2483 | 12,685,417 | 0 / 42 / 42
Tight | 225,304 | 66.18 / 65.22 | .2351 | 11,719,891 | 41 / 42 / 84
Balance | 225,689 | 65.83 / 65.00 | .2203 | 11,893,867 | 41 / 83 / 84

Balance had 43,231 quota refusals and 231,080 no-fit decisions, 49.41% placed among quota-eligible arrivals. No capacity violations in either pass. The mean absolute difference between normalized CPU and memory utilization is a skew proxy, not wasted capacity. Jain scores near .9998 compare even and odd arrival groups only. This is weak evidence about tenants. Utilization is the mean across bins and arrivals, without weighting larger workers more heavily.

Balance beat round by 77 admissions across 500,000 arrivals. On paired traces it won 23, tied 17 and lost 10, median change zero, range −94 to +65 jobs. On burst it lost 25.82% to 26.42%. Tight fit is a zero-skew-weight ablation and led average utilization. Whole replay timings include expiry, placement, accounting, timing and invariant checks, excluding trace generation and sorting. Per-call clocks quantize near 42 ns and zero means below resolution. Tight and balance switched throughput order in the repeat. No robust speed lead.

## Control-plane profile

Three runs with 16 simulated workloads and 17 replicas. Each run included 200 unchanged edits, 200 steady reconciliations and 3,000 authenticated in-process GETs. After skipping byte-identical snapshot writes, median steady throughput changed from 111.0 to 5,821.6 passes/s and median p95 from 10,972 to 185 µs. The initial no-op median p50 was 9019 µs. Compare [before](before.txt) and [after](after.txt). Reproduce the earlier baseline from 03a44c3 with the benchmark harness from 9e48a65. Real changing cgroup fields still require a write. Later review changes also affect the final timing.

Final median API throughput 25,445.5 handlers/s, median p50/p95/p99 37/43/69 µs. No TCP or browser. Snapshots 24,855–24,857 bytes. [Separate time -l process sample](process.txt) on the compiled TestProfile binary used 0.20 user and 0.01 system seconds over 0.54 wall seconds, about 39% of one core, peak RSS 20,316,160 bytes. This includes the Go test harness and excludes Docker. No physical scalability extrapolation.
