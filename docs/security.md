# Threat model

One trusted owner, one private local directory, one loopback address and one Docker daemon. Docker access is privileged. A local actor controlling that socket, the operator account, browser extensions, image selection or the control-plane TCP port can defeat these controls. Use only on a trusted personal machine. No hostile tenancy, external listener, credentials in workloads, secrets backend or network policy guarantee. Treat state, launch environment, token, backups and any direct daemon logs as private. Clear the session when done. Rotate by stopping the controller and replacing only the token with a fresh 32-byte random lowercase hex value in a mode 0600 file.

| Exposure | Control and residual risk |
|---|---|
| Malformed user input | Exact closed schema, integer bounds, no shell or mount fields, one operator-approved executable image ID. Region is ordinary configuration. No secret fields, references or arbitrary env. Names, args and region are public to this operator. Never put credentials there. |
| Unauthenticated mutation | Random bearer, strict host and origin, JSON POST, 8 KiB request, 16 active handler slots, bounded event log. HTTP is local plaintext. Loopback is shared by processes. |
| Privileged runtime | Unix socket only in the host controller. Dropped caps, nonroot UID, read-only root, no-new-privileges, no binds, bounded log driver, memory, CPU and PID checks. Docker provides kernel enforcement, not the scheduler. The bridge can egress, so use reviewed fixture images only. |
| SSRF and leaks | Upstream is a fixed path on a verified loopback binding, no redirects, cookies, user-selected hosts or forwarded credentials. Only exact expected responses and recognized startup lines are returned. Dynamic ports are local and can be accessed directly. |
| Denial of service | Per-project limits and one serialized metadata writer. No protection against a malicious operator or disk exhaustion. Runtime outage may stall progress. Back off failed replacements. |
| Dependencies and supply chain | No third-party Go module at runtime. Review all tool pins and Docker versions, scan local image and source. A clean scoped scan cannot rule out unknown issues. |
