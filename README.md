# Software Engineer Portfolio — GMO Flatt Security

This repository is my application portfolio for the **Software Engineer** position at **GMO Flatt Security**.
It is built around one evolving Go service (the capstone) and a 21-week plan (2026-12-25 → 2027-05-20, 14h/week) in which every task is mapped to a requirement from the job posting.

The full job posting (Japanese original, Chinese translation, and week mapping) is archived in [`requirements.md`](requirements.md).

## Requirement coverage

### Must

| ID | Requirement | Evidence | Where / When |
|----|-------------|----------|--------------|
| MUST-1 | CS degree or equivalent practical experience | English README, 5-minute demo script, code walkthrough notes, requirement checklist | `README.md`, `docs/` (W21) |
| MUST-2 | Go experience | Go CLI with table-driven tests, HTTP service with graceful shutdown, concurrency-safe worker pool | `Go工程/cmd/`, `Go工程/internal/` (W01–W03) |
| MUST-3 | Deep knowledge of OS, networking, middleware, security | Diagnostic cheat sheet, network path diagram, idempotent queue, security baseline, DFD + STRIDE | `docs/` (W04–W08, W13, W16, W20) |
| MUST-4 | Kubernetes / Istio usage and operations | Multi-stage image + SBOM, kustomize overlays, troubleshooting log, STRICT mTLS, canary + rollback record | `deploy/` (W09–W14) |
| MUST-5 | IaC tools (Terraform / CloudFormation) | Terraform modules reused across two environments, drift recovery record | `infra/` (W15–W16) |
| MUST-6 | Cloud-native development on a public cloud | Service running on AKS/EKS with ACR/ECR, provisioned by Terraform, reachable via LB | `infra/` (W15–W16) |
| MUST-7 | CI/CD | GitHub Actions pipeline: test → lint → scan → build → deploy, blocking on failure | `.github/workflows/` (W17) |

### Want

| ID | Requirement | Evidence | Where / When |
|----|-------------|----------|--------------|
| WANT-1 | Driving technical projects on distributed systems | Canary/rollback record, SLO dashboard, failure drill report, 2 ADRs | `docs/`, `adr/` (W14, W18–W19) |
| WANT-2 | Cybersecurity research or related product development | Fuzzing reproducer + regression test, English security assessment report | `docs/`, `Go工程/internal/` (W20–W21) |

Persona and language requirements are tracked in [`requirements.md`](requirements.md).

## Repository layout

Folders appear as the corresponding weeks are completed.

```
.
├── requirements.md        Job posting archive (Japanese original + translation) and week mapping
├── README.md              This file — English, the entry point for reviewers
├── Go工程/                Go module (go.mod, cmd/, internal/)
├── 职业路线/               Career-path planning documents (Chinese): 21-week job-mapped route plan, Go study plan, book list, 300-word daily journal template
├── docs/                  Architecture, threat model, security assessment, SLO, reports, cheat sheets
├── adr/                   Architecture Decision Records
├── .github/               Issue templates and CI/CD workflows (from W17)
├── deploy/                Kubernetes / Istio manifests (from W10)
└── infra/                 Terraform modules (from W15)
```

## Status

- **2026-12-25** — `职业路线/` planning documents added (route plan, Go study plan, book list, journal template).
- **2026-12-25** — W01: Go module initialized under `Go工程/`.
- **2026-12-24** — W00: repository skeleton created (README, requirements archive, docs/ and adr/ placeholders, issue templates, .gitignore).

## Conventions

- All documents and commit messages are written in English unless they quote the original Japanese posting.
- No secrets, credentials, or `.env` files are committed. `.gitignore` blocks them; secret scanning runs before commit.
- Commits are small and descriptive so the history shows how the service evolved.
