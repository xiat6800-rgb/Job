# Environment and Naming Conventions

Decided in W00 so that W10 (kustomize overlays), W15–W16 (Terraform and the cloud cluster) and W17 (CI/CD) all reuse the same names.

## Environments

| Env | Where it runs | Purpose |
|-----|---------------|---------|
| `dev` | local **kind** cluster | day-to-day development, W10–W14 exercises |
| `prod` | Azure AKS (primary) / AWS EKS (alternative) | MUST-6 evidence, reachable via LB |

## Names

| Thing | dev | prod |
|-------|-----|------|
| Cluster | kind cluster `gflatt-dev` (kubectl context `kind-gflatt-dev`) | AKS/EKS cluster `gflatt-prod` (context `gflatt-prod`) |
| Namespace | `app` | `app` |
| App / label | `secure-service` | `secure-service` |
| Container image | `secure-service:dev` | `secure-service:<semver>` in ACR/ECR |
| ConfigMap / Secret | `secure-service-config` / `secure-service-secret` | same |
| kustomize overlay | `deploy/overlays/dev` | `deploy/overlays/prod` |
| Terraform env | `infra/envs/dev` | `infra/envs/prod` |
| Cloud resource prefix | `gflatt-dev-` | `gflatt-prod-` |
| Region | — | Azure `japaneast` (AWS `ap-northeast-1`) |

## Rules

- Cloud resource names are lowercase, hyphen-separated, prefixed with `gflatt-<env>-` (e.g. `gflatt-dev-vpc`, `gflatt-prod-eks`).
- Every Kubernetes object carries the labels `app: secure-service` and `env: dev` or `env: prod`.
- Image tags: `dev` for local builds; `vX.Y.Z` or a git SHA for prod.
- Terraform state is kept per environment (separate state file/key); dev and prod never share state.
- Never deploy into the `default` namespace.

## Reuse map

| Week | Uses |
|------|------|
| W10 | `kind create cluster --name gflatt-dev`, kustomize `base` + `overlays/dev` + `overlays/prod` |
| W12–W14 | Istio installed into namespace `app` on `gflatt-dev` |
| W15 | Terraform module + `infra/envs/dev`, `infra/envs/prod` |
| W16 | `gflatt-prod` cluster, ACR/ECR image `secure-service`, LB |
| W17 | Pipeline builds `secure-service`, deploys to `gflatt-dev` first |
