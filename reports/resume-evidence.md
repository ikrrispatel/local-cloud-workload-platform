# Candidate résumé lines

Use after independently reproducing and explaining the work. AI-assisted engineering, single local machine.

- Restored two of two terminated Docker replicas in 0.73–1.54 s by reconciling durable reservations against live container identities.
- Served 120 of 120 sampled rolling-update requests versus 38 of 113 with recreate by gating retirement on readiness and reserving one additional slot.
- Evaluated four schedulers across 555,000 simulated arrivals per policy with zero capacity violations by replaying seeded, expiring CPU and memory demands.
- Raised unchanged simulated reconciliation throughput from 111 to 5,822 passes/s by avoiding redundant durable snapshot writes across 16 workloads.

[Evidence and limitations](results.md). Keywords include Go, Docker Engine API, cgroups v2, orchestration, scheduling, admission control, optimistic concurrency, idempotency, reconciliation, rolling deployments, observability, fault injection, Playwright, CI and race detection.
