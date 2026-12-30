# KeelSprig v0.1.0 · human release decision

On 2026-12-30 the owner reviewed the implementation at 2a7beb4a0b4226bcc4134402aec6fe53b0dc4273, architecture, actual Docker evidence, benchmark methodology, independent findings, measurements and limitations. Public distribution to ikrrispatel/local-cloud-workload-platform under MIT is approved subject to the release gates.

The published implementation and raw measurements must match this revision. Release metadata and the placement visualization document that candidate. Source only. The scratch workload, Docker software, browser binaries and third-party packages are not redistributed as images or executable attachments.

Read [results](../reports/results.md), [review and remediation](../reports/review.md), [threat model](../docs/security.md) and [license review](../references/LICENSE_REVIEW.md). The local release recheck reproduced 26 passing race-enabled tests and 78.0% statement coverage for the control-plane package. The locally rebuilt ARM64 service matched the reviewed image executable byte for byte. Hosted Linux validation is a separate functional check.
