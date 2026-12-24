# docs/

Evidence documents produced along the 21-week plan. Each file is written in English.

| File | Week | Requirement | Content |
|------|------|-------------|---------|
| `conventions.md` | W00 | — | Environment and naming conventions reused by W10–W17 |
| `diagnostics-cheatsheet.md` | W04 | MUST-3 | 30 diagnostic commands, one line each |
| `network-path.md` | W05 | MUST-3 | Client → DNS → LB → Go service diagram + TLS troubleshooting record |
| `middleware-choice.md` | W06 | MUST-3 | Cache vs queue trade-offs, idempotency design |
| `security-baseline.md` | W07 | MUST-3 | OWASP Top 10 mapping: risk → fix location → before/after behavior |
| `threat-model.md` | W08 | MUST-3 | DFD + STRIDE table, top-3 threats, mitigations, residual risk |
| `k8s-troubleshooting.md` | W11 | MUST-4 | CrashLoopBackOff / ImagePullBackOff / scheduling failures |
| `istio-traffic.md` | W12 | MUST-4 | Traffic path before/after sidecar injection, routing and circuit breaking |
| `release-record.md` | W14 | MUST-4, WANT-1 | Canary 20% → 50% → 100%, rollback decision and result |
| `iam-design.md` | W16 | MUST-6, MUST-3 | VPC–ECR–EKS architecture, least-privilege IAM with per-permission reasons |
| `pipeline.md` | W17 | MUST-7 | Each CI stage: inputs, outputs, failure behavior; vulnerability triage record |
| `slo-and-incident.md` | W18 | WANT-1 | SLI/SLO definitions, dashboard, incident analysis |
| `failure-drill.md` | W19 | WANT-1 | Latency / unavailability / duplicate request drills |
| `security-assessment.md` | W20 | WANT-2 | Findings, risk, fix, verification, residual risk |
| `requirement-checklist.md` | W21 | MUST-1 | Every requirement → repository link and file path |
| `demo-script.md` | W21 | MUST-1, P5 | 5-minute demo and code walkthrough outline |
| `interview-qa.md` | W21 | 英語, P1–P5 | English Q&A bank (Go / K8s / Istio / Terraform / distributed / security) |

Add architecture diagrams (Mermaid or SVG) here as well.
