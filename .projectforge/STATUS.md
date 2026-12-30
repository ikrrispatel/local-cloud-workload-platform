# KeelSprig

Local candidate on main. Independent review and human release decision pending. Proceed through ledger in order. Superpowers test-first and ECC verification loop applied locally. No plugins or hooks installed.

## Milestone checkpoints
- M01 -> planned; evidence=none; commit=pending
- M02 -> planned; evidence=none; commit=pending
- M03 -> planned; evidence=none; commit=pending
- M04 -> planned; evidence=none; commit=pending
- M05 -> planned; evidence=none; commit=pending
- M06 -> planned; evidence=none; commit=pending
- M07 -> planned; evidence=none; commit=pending
- M08 -> planned; evidence=none; commit=pending
- M09 -> planned; evidence=none; commit=pending
- M10 -> planned; evidence=none; commit=pending
- M11 -> planned; evidence=none; commit=pending
- M12 -> planned; evidence=none; commit=pending
- M13 -> planned; evidence=none; commit=pending
- M14 -> planned; evidence=none; commit=pending
- M15 -> planned; evidence=none; commit=pending
- M16 -> planned; evidence=none; commit=pending
- M17 -> planned; evidence=none; commit=pending
- M18 -> planned; evidence=none; commit=pending
- M01 -> in_progress; evidence=none; commit=pending
- M01 -> implemented; evidence=none; commit=pending
- M01 -> validated; evidence=test "$(grep -c github.com references/REFERENCE_ANALYSIS.md)" = 15 && go mod verify && test -s webtest/package-lock.json; commit=pending
- M01 -> committed; evidence=none; commit=ca5e8de76aeba9fcf6d153bcd267190e2977f88e
- M01 -> verified; evidence=test "$(grep -c github.com references/REFERENCE_ANALYSIS.md)" = 15 && go mod verify && test -s webtest/package-lock.json; commit=ca5e8de76aeba9fcf6d153bcd267190e2977f88e
- M02 -> in_progress; evidence=none; commit=pending
- M02 -> implemented; evidence=none; commit=pending
- M02 -> validated; evidence=go test -run TestSpec; commit=pending
- M02 -> committed; evidence=none; commit=9da99a76d5f39b484e3b1ec909438220626fbb21
- M02 -> verified; evidence=go test -run TestSpec; commit=9da99a76d5f39b484e3b1ec909438220626fbb21
- M03 -> in_progress; evidence=none; commit=pending
- M03 -> implemented; evidence=none; commit=pending
- M03 -> validated; evidence=go test -run TestPlace; commit=pending
- M03 -> committed; evidence=none; commit=9a698e72565cb133a62c4f5570dfe99a9c50f24a
- M03 -> verified; evidence=go test -run TestPlace; commit=9a698e72565cb133a62c4f5570dfe99a9c50f24a
- M04 -> in_progress; evidence=none; commit=pending
- M04 -> implemented; evidence=none; commit=pending
- M04 -> validated; evidence=go test -run TestStore; commit=pending
- M04 -> committed; evidence=none; commit=0c4cd6af656340653ad9ce8444e98e2f85f4551d
- M04 -> verified; evidence=go test -run TestStore; commit=0c4cd6af656340653ad9ce8444e98e2f85f4551d
- M05 -> in_progress; evidence=none; commit=pending
- M05 -> implemented; evidence=none; commit=pending
- M05 -> validated; evidence=go test -run TestSim; commit=pending
- M05 -> committed; evidence=none; commit=e4f733e6c03c36ee743daa6e2eed9eb17c84f92b
- M05 -> verified; evidence=go test -run TestSim; commit=e4f733e6c03c36ee743daa6e2eed9eb17c84f92b
- M06 -> in_progress; evidence=none; commit=pending
- M06 -> implemented; evidence=none; commit=pending
- M06 -> validated; evidence=go test -count=1 -v -run TestDocker; commit=pending
- M06 -> committed; evidence=none; commit=431fda0e6ed77f5a1d3bb1233559ad0e17be7d73
- M06 -> verified; evidence=go test -count=1 -v -run TestDocker; commit=431fda0e6ed77f5a1d3bb1233559ad0e17be7d73
- M07 -> in_progress; evidence=none; commit=pending
- M07 -> implemented; evidence=none; commit=pending
- M07 -> validated; evidence=go test -run "TestRecover|TestTimeout"; commit=pending
- M07 -> committed; evidence=none; commit=c582928f09221495e23e18bc5026d423c7bcff13
- M07 -> verified; evidence=go test -run "TestRecover|TestTimeout"; commit=c582928f09221495e23e18bc5026d423c7bcff13
- M08 -> in_progress; evidence=none; commit=pending
- M08 -> implemented; evidence=none; commit=pending
- M08 -> validated; evidence=go test -run "TestRoll|TestSpread|TestRecover"; commit=pending
- M08 -> committed; evidence=none; commit=b3c5e66bdca3d7b729c61f6e5d06dd13ec0469cf
- M08 -> verified; evidence=go test -run "TestRoll|TestSpread|TestRecover"; commit=b3c5e66bdca3d7b729c61f6e5d06dd13ec0469cf
- M09 -> in_progress; evidence=none; commit=pending
- M09 -> implemented; evidence=none; commit=pending
- M09 -> validated; evidence=go test -run TestRoute; commit=pending
- M09 -> committed; evidence=none; commit=f95cd5e7f006a4185a8922d260ab9204a768b592
- M09 -> verified; evidence=go test -run TestRoute; commit=f95cd5e7f006a4185a8922d260ab9204a768b592
- M10 -> in_progress; evidence=none; commit=pending
- M10 -> implemented; evidence=none; commit=pending
- M10 -> validated; evidence=go test -run "TestAPI|TestSpec"; commit=pending
- M10 -> committed; evidence=none; commit=596b8345fd23523d07bdb7f9dd595b60a2fc34b0
- M10 -> verified; evidence=go test -run "TestAPI|TestSpec"; commit=596b8345fd23523d07bdb7f9dd595b60a2fc34b0
- M11 -> in_progress; evidence=none; commit=pending
- M11 -> implemented; evidence=none; commit=pending
- M11 -> validated; evidence=go test -run "TestCLI|TestAPI" && go build -o ../../.tooling/p019/keelsprig .; commit=pending
- M11 -> committed; evidence=none; commit=297249855756b72786fe89fcc0b06549d1241a13
- M11 -> verified; evidence=go test -run "TestCLI|TestAPI" && go build -o ../../.tooling/p019/keelsprig .; commit=297249855756b72786fe89fcc0b06549d1241a13
- M12 -> in_progress; evidence=none; commit=pending

M12 UI verification. scripts/browser.sh passed using Chromium at 1360 and 390 px in simulator mode, including invalid login, deploy, logs, scale, rollback and removal. Go race suite passed through CLI. Next real fault trials.
- M12 -> implemented; evidence=none; commit=pending
- M12 -> validated; evidence=node --check ui/app.js && test -s reports/console-390.png && test -s reports/console-1360.png && go test ./...; commit=pending
- M12 -> committed; evidence=none; commit=5f481ca0d0332b0111cecf69f05ed54a8d2c9d28
- M12 -> verified; evidence=node --check ui/app.js && test -s reports/console-390.png && test -s reports/console-1360.png && go test ./...; commit=5f481ca0d0332b0111cecf69f05ed54a8d2c9d28
- M13 -> in_progress; evidence=none; commit=pending
- M13 -> implemented; evidence=none; commit=pending
- M13 -> validated; evidence=test "$(grep -c orphan_count=0 reports/docker.txt)" = 2 && grep -q "^PASS" reports/docker.txt; commit=pending
- M13 -> committed; evidence=none; commit=03a44c3db0fad52bb2e60fa03524c042a88a8715
- M13 -> verified; evidence=test "$(grep -c orphan_count=0 reports/docker.txt)" = 2 && grep -q "^PASS" reports/docker.txt; commit=03a44c3db0fad52bb2e60fa03524c042a88a8715
- M14 -> in_progress; evidence=none; commit=pending
- M14 -> implemented; evidence=none; commit=pending
- M14 -> validated; evidence=python3 scripts/summary.py > /dev/null && go test ./...; commit=pending
- M14 -> committed; evidence=none; commit=9e48a65f6929cd6bcf781a2e262ebf8bc53d563e
- M14 -> verified; evidence=python3 scripts/summary.py > /dev/null && go test ./...; commit=9e48a65f6929cd6bcf781a2e262ebf8bc53d563e
- M15 -> in_progress; evidence=none; commit=pending
- M15 -> implemented; evidence=none; commit=pending
- M15 -> validated; evidence=make test && test -s reports/security.md; commit=pending
- M15 -> committed; evidence=none; commit=04dc29ca75caba1d488334c170325eee290af7e1
- M15 -> verified; evidence=make test && test -s reports/security.md; commit=04dc29ca75caba1d488334c170325eee290af7e1
- M16 -> in_progress; evidence=none; commit=pending

M16 review closure. Replayed six initial failures. Docker trials plus separate race and coverage run passed, 26 top-level tests and 78.0% control-plane statements. Both browser modes passed at 1360 and 390 with real API mutations. Metrics and security evidence under reports. Remaining gate is owner review of implementation and actual results after local candidate validation.
- M16 -> implemented; evidence=none; commit=pending
- M16 -> validated; evidence=go test -race ./... && grep -q "orphan_count=0" reports/docker.txt && test -s reports/docker-390.png; commit=pending
- M16 -> committed; evidence=none; commit=0db2ad2c8fb1cf479c09170733e5408911cd7331
- M16 -> verified; evidence=go test -race ./... && grep -q "orphan_count=0" reports/docker.txt && test -s reports/docker-390.png; commit=0db2ad2c8fb1cf479c09170733e5408911cd7331
- M17 -> in_progress; evidence=none; commit=pending
- M17 -> implemented; evidence=none; commit=pending
- M17 -> validated; evidence=test -s LICENSE && test -s docs/interview.md && go run . validate examples/demo.json && python3 scripts/summary.py > /dev/null; commit=pending
- M17 -> committed; evidence=none; commit=e8857d43626c4932a7a947bc6898c766a4eef112
- M17 -> verified; evidence=test -s LICENSE && test -s docs/interview.md && go run . validate examples/demo.json && python3 scripts/summary.py > /dev/null; commit=e8857d43626c4932a7a947bc6898c766a4eef112
- M18 -> in_progress; evidence=none; commit=pending
- M18 -> implemented; evidence=none; commit=pending
- M18 -> validated; evidence=make test && python3 ../../scripts/validate_quality_manifest.py . --stage portfolio && git diff --check; commit=pending
- M18 -> committed; evidence=none; commit=5d3f9d41e35872e45f6b037b5dedfdf9a3a146e0
- M18 -> verified; evidence=make test && python3 ../../scripts/validate_quality_manifest.py . --stage portfolio && git diff --check; commit=5d3f9d41e35872e45f6b037b5dedfdf9a3a146e0

## Handoff · 2026-12-30

M18 verified on main. Awaiting mandatory human implementation and results review. The local portfolio gate passed. The publication gate passed tests and security, then rejected the portfolio-stage manifest with pending approval. No remote, tag or hosted CI. Preserve this candidate and its private source receipt. Next action is to review this exact tree, record authorization, rerun the publication gate and only then publish and verify hosted workflows.

- make test, go test -race ./..., Staticcheck, govulncheck, npm audit, Gitleaks history and directory, Semgrep, AgentShield and Trivy image and filesystem passed. See reports/security.md for scanner scope and remediation.
- KS_IMAGE and KS_SOCKET set for race coverage with go test -race -count=1 -v -coverprofile against the root package. 26 pass, three opt-in skips run separately through scripts/measure.sh and scripts/browser.sh --docker. Browser workflow verified on both modes.
- Two placement passes, three profile runs and two actual fault matrices under reports. No physical cluster or hosted results.
- Validated all 108 ordered records with validate_milestones.py at portfolio. Corrected Markdown delimiters for command alternation using the unchanged event evidence. Each milestone links to a distinct nonempty commit. Graphify refreshed locally.

## Release authorization · 2026-12-30

The owner approved the implementation and measured results at 2a7beb4a0b4226bcc4134402aec6fe53b0dc4273 under MIT. This supersedes the pending review handoff. See release-review.md. The original 18 milestone commits and 108 lifecycle events remain unchanged. Hosted CI verifies functionality separately from the local ARM64 experiments.
