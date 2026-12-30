# v1 contract

Start from [demo.json](../examples/demo.json). The exact case-sensitive JSON field names below are accepted. Reject duplicate keys, unknown fields, null, invalid UTF-8, trailing values and non-integer quantities. The Go parser and spec tests are authoritative.

Field | Contract
---|---
Version, Name | v1 and a lowercase identifier starting with a letter, then digits, lowercase letters or hyphens, up to 24 characters total
Image | Full sha256 ID equal to KS_IMAGE. The CLI fills an absent value. The all-zero ID denotes simulation.
Command, Args | serve or worker and one version identifier using the name grammar. The worker profile serves health only. Never interpreted by a shell.
Region | Optional ordinary configuration exposed through REGION. Empty, west or east. No secret values, host configuration, mounts or arbitrary environment overrides.
Request, Limit | Objects each containing CPU in millicores and Memory in MiB. Minimum request 10 and 16. Limits at least requests, memory at least 32, maxima 1000 and 512.
Port, Replicas | 8080, explicit 0–8. Host ports assigned dynamically on IPv4 loopback.
Health, Restart | http and always by default. fail is a controlled unhealthy fixture. never prevents replacement after failure.
Strategy | rolling by default with one extra replica and zero planned shortfall. recreate retires old replicas first.
Worker, Spread | Optional logical worker 1–4 or 0 for any. Spread defaults to false. True forbids sharing a worker within a service including old revisions.

## API

All control requests use the exact numeric loopback host with port, no query, and Authorization with Bearer plus the random token. The static console loads without credentials. POST /v1 requires application/json. Request cap 8192 bytes. At most 16 concurrent handlers. The sole operator owns the entire project.

~~~json
{"Action":"scale","Name":"atlas","Generation":1,"Count":3}
~~~

Action apply accepts Spec and Generation, omitting Name and Count. Generation zero means create only. Actions rollback and delete take Name and Generation. A successful change returns 202 after intent persists. GET /v1 returns Apps with desired Spec, current Generation, template Revision, history, deployment duration, replica observations and reservations, plus Bins, Events, Image and Simulator. GET /logs/NAME returns recognized startup records only. GET /service/NAME rotates among healthy HTTP replicas for fixed root requests. GET /metrics serves Prometheus text. The dashboard uses these same routes.

400 means bad input, 401 bad token, 403 invalid origin or host, 409 conflict, 413 oversized body, 422 quota, 429 concurrency and 503 unavailable. After an ambiguous response inspect state before retrying. Replays with a stale generation conflict. All deployments and scale changes produce monotonically increasing global generation numbers. Rollback reapplies the preceding spec as another generation. History is bounded to eight. Deleting removes the workload and history, leaving only recent events. Local files are unencrypted. Do not edit a live snapshot.
