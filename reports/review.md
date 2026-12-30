# Independent review and replay · 2026-12-30

Two fresh-context read-only AI reviewers examined the working tree. The security reviewer read through 2972498 and the pending UI. The engineering reviewer examined through 9e48a65 and independently reproduced the placement summary from 600 paired rows. Neither operated Docker. This is separate from owner review and independent replication of measurements.

## Reproduced before remediation

All six initial review regressions failed on 04dc29c. A pending launch ran after cancellation, rollback remained Pending with all four spread slots occupied, a damaged snapshot reopened, a predictable temporary path followed a symlink, an ambiguous create leaked an instance, and a successful start with a lost reply was treated as failure. See review_test.go. The first Docker rollback implementation also lost 60/87 and 17/28 probes because restoring a recreate revision discarded its own healthy replicas. These obsolete results remain in commit 03a44c3 for diagnosis only.

## Corrections

- Cancel before observing a stale launch. Bound reconciliation time and queued writes. Retain a failed inspection's reservation while removing other cancelled siblings. Recover the same name after ambiguous create, recheck start, and sweep never-started late Docker completions by label, serial and immutable ID. Ignore obsolete generation failures. Assert consumed event hints.
- Retag compatible templates during rollback. Exercise four occupied spread slots and assert actual retained Docker IDs. The replacement runs lost 0/6 and 0/6 rollback probes. Cold simulator start clears its own transient observations without spending the retry budget.
- Enforce owner-only directories, no-follow file access, fresh snapshot files, exact serialization, bounded quantities, identity, history and reservation checks. Reject implicit zero replicas. Verify bridge settings, swap, capabilities, mounts and exact privilege flags. Limit CLI spec input and bound HTTP handler work. Browser disconnect clears the session. The harness isolates and cleans up its disposable operator directory.
- Preserve the trusted local account and port requirement. Shutdown cannot prevent an attacker controlling the local TCP endpoint from impersonating it. Workloads and daemon administrators are trusted. A stale created container requires another successful sweep. A permanently inaccessible runtime prevents convergence. No multi-node claims.
- Timings below clock resolution cannot resolve policy order. Compare whole replay throughput, publish both runs and include negative results. Browser checks, real fault replay, coverage, static analysis and the race detector were rerun after material fixes.

No unresolved high or critical issues identified within this scope. See tests.txt, coverage.txt, docker.txt, docker-repeat.txt and security.md.
