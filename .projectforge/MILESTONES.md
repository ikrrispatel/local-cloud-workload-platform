# KeelSprig acceptance ledger

| ID | Milestone | Applicable | Dependencies | Applicability rationale | Validation command/evidence | Commit | Status | Commit rationale |
|---|---|---|---|---|---|---|---|---|
| M01 | Architecture references and dependencies | yes |  | references | test "$(grep -c github.com references/REFERENCE_ANALYSIS.md)" = 15 && go mod verify && test -s webtest/package-lock.json | `ca5e8de76aeba9fcf6d153bcd267190e2977f88e` | verified |  |
| M02 | Strict workload contract | yes | M01 | spec.go | go test -run TestSpec | `9da99a76d5f39b484e3b1ec909438220626fbb21` | verified |  |
| M03 | Placement and resource inventory | yes | M02 | schedule.go | go test -run TestPlace | `9a698e72565cb133a62c4f5570dfe99a9c50f24a` | verified |  |
| M04 | Durable admission and history | yes | M03 | store.go | go test -run TestStore | `0c4cd6af656340653ad9ce8444e98e2f85f4551d` | verified |  |
| M05 | Runtime abstraction and simulation | yes | M04 | runtime.go | go test -run TestSim | `e4f733e6c03c36ee743daa6e2eed9eb17c84f92b` | verified |  |
| M06 | Docker and constrained image | yes | M05 | docker.go | go test -count=1 -v -run TestDocker | `431fda0e6ed77f5a1d3bb1233559ad0e17be7d73` | verified |  |
| M07 | Reconciliation and backoff | yes | M06 | controller.go | go test -run "TestRecover&#124;TestTimeout" | `c582928f09221495e23e18bc5026d423c7bcff13` | verified |  |
| M08 | Rollout and rollback | yes | M07 | deploy.go | go test -run "TestRoll&#124;TestSpread&#124;TestRecover" | `b3c5e66bdca3d7b729c61f6e5d06dd13ec0469cf` | verified |  |
| M09 | Discovery and routing | yes | M08 | route.go | go test -run TestRoute | `f95cd5e7f006a4185a8922d260ab9204a768b592` | verified |  |
| M10 | Authenticated API and metrics | yes | M09 | api.go | go test -run "TestAPI&#124;TestSpec" | `596b8345fd23523d07bdb7f9dd595b60a2fc34b0` | verified |  |
| M11 | Operator CLI | yes | M10 | main.go | go test -run "TestCLI&#124;TestAPI" && go build -o ../../.tooling/p019/keelsprig . | `297249855756b72786fe89fcc0b06549d1241a13` | verified |  |
| M12 | Interactive console and accessibility | yes | M11 | ui | node --check ui/app.js && test -s reports/console-390.png && test -s reports/console-1360.png && go test ./... | `5f481ca0d0332b0111cecf69f05ed54a8d2c9d28` | verified |  |
| M13 | Fault and deployment experiments | yes | M12 | integration_test.go | test "$(grep -c orphan_count=0 reports/docker.txt)" = 2 && grep -q "^PASS" reports/docker.txt | `03a44c3db0fad52bb2e60fa03524c042a88a8715` | verified |  |
| M14 | Scheduling experiments and profiling | yes | M13 | bench_test.go | python3 scripts/summary.py > /dev/null && go test ./... | `9e48a65f6929cd6bcf781a2e262ebf8bc53d563e` | verified |  |
| M15 | CI and security controls | yes | M14 | .github | make test && test -s reports/security.md | `04dc29ca75caba1d488334c170325eee290af7e1` | verified |  |
| M16 | Independent review and remediation | yes | M15 | reports/review.md | go test -race ./... && grep -q "orphan_count=0" reports/docker.txt && test -s reports/docker-390.png | `0db2ad2c8fb1cf479c09170733e5408911cd7331` | verified |  |
| M17 | Technical documentation and evidence | yes | M16 | docs | test -s LICENSE && test -s docs/interview.md && go run . validate examples/demo.json && python3 scripts/summary.py > /dev/null | `e8857d43626c4932a7a947bc6898c766a4eef112` | verified |  |
| M18 | Release candidate | yes | M17 | reports/readiness.md | make test && python3 ../../scripts/validate_quality_manifest.py . --stage portfolio && git diff --check | `5d3f9d41e35872e45f6b037b5dedfdf9a3a146e0` | verified |  |

All template categories integrated above. Unit tests accompany each change, properties belong to M03 and M14, migrations beyond the initial format and public release execution are outside this preapproval candidate.
