# Control plane and failure model

~~~mermaid
flowchart LR
  Client[CLI or console] --> API[Authenticated loopback API]
  API --> CAS[Generation and quota check]
  CAS --> Store[(Synced intent snapshot)]
  Store --> Plan[Observe and plan]
  Plan --> Bins[Logical worker reservations]
  Bins --> Store
  Plan --> Runtime[Docker Engine or simulator]
  Runtime -->|Events plus periodic inspection| Plan
  API --> Router[Healthy endpoint selector]
  Router -->|Fixed GET| Pod[Owned service]
  Runtime --> Pod
~~~

## Consistency

A local advisory file lock excludes another writer to this directory. A mutex serializes mutation and reconciliation. Readers load an immutable snapshot. Changes are staged on a deep copy, written to a private temporary file, synced, renamed and the directory synced. Unchanged snapshots skip durable writes. A process interruption may leave an ignored temporary file. The final file is validated at startup. This model pays O(state size) per transaction and needs a filesystem with working local locks and atomic rename. A directory sync error after rename has ambiguous durability. Inspect after restart. No live disk tampering, network filesystem or power-loss certification.

Store generation fences writes even after delete and recreate. Global serial and random project owner form the container name. Scheduled means the reservation including limits already exists on disk. On the next pass inspect by name before create. After a lost response adopt only a matching image and labels. Check the immutable runtime ID before further operations. Stop intent survives controller restart. Release capacity after disappearance or confirmed removal. A failed image check releases the reservation. An ambiguous creation retains the name through backoff. The Docker sweeper considers only untracked never-started objects with verified identity and issued serial. Never reclaim arbitrary running containers. Capsule state and Engine effects cannot commit together. No exactly-once guarantee.

## Scheduling and accounting

One project admits up to 16 workloads and 24 desired replicas, 3500 mCPU and 1792 MiB of aggregate limits. The four CPU/memory bins are (1000,512), (750,512), (1000,384), (750,384). Limits remain charged while starting, healthy, unhealthy or stopping. Surge consumes actual spare capacity. Requests are recorded separately. A worker is eligible only when both limits fit and pinning and spread permit it. The cluster-wide admission check cannot guarantee a feasible packing.

First feasible, rotating first feasible, and minimum normalized free sum are experimental baselines. The live ranker minimizes x + y + 2|x − y| for post-placement free CPU and memory fractions. Ties favor lower index. A linear scan over a short inventory avoids index maintenance. The skew term penalizes lopsided leftovers but can work against future specialized demand. Least allocated would spread service broadly and most allocated approximates tight fit. Neither guarantees fairness. There is no preemption or starvation bound. No-fit workloads stay Pending with a reason. Identical full-spread rolling updates can lack room for a replacement. Restore a compatible spec, relax the pin or explicitly choose recreate.

## Transitions and health

Apply → Pending → Deploying → Ready. Failures produce Backoff or Failed. Inspection errors produce Unknown. For a replica the persisted path is Scheduled → Starting → Healthy or Degraded → Stopping → released. Transitions derive from fresh observation and persisted intent. The API cannot set phase. Cancelled launches skip Start. Duplicate notifications only trigger another read. A one-second production tick covers lost events and disconnected subscriptions. Go context deadlines limit individual Engine calls to four seconds and each pass to five. This serial design can delay later workloads when an earlier runtime stalls.

Liveness comes from process status. HTTP readiness requires a matching name, UID, cgroup limits and positive probe. A bad sample immediately removes eligibility. Three misses after a one-second startup grace trigger replacement. A single good probe restores readiness. Four failures per generation stop automatic replacements. Retry delays start at 250 ms and double. Restart never stops after one failure. The budget resets on a new change. Simulated restart clears ephemeral reservations first. Rolling only retires an old healthy instance when the healthy total exceeds the target. Recreate accepts downtime. Rollback adopts matching live templates and discards superseded failures. Progress assumes reachable runtime, sufficient placement space, successful I/O and a stable healthy template.

## Telemetry

Structured event tail of 128 entries, current phase and reason, API, route, Engine and reconciliation counters with cumulative elapsed microseconds, latest readiness and deployment timing. Container CPU is cumulative cgroup usage_usec and memory is memory.current, reported by the trusted fixture. These are samples, not limits or host utilization. Counts reset with process restart. The simulator has no observed kernel usage. Compare measurements in [results](../reports/results.md).
