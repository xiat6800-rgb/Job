# Software Engineer Portfolio — GMO Flatt Security

[中文](#中文) · [日本語](#日本語) · [English](#english)

---

## 中文

本仓库是我应聘 **GMO Flatt Security** **软件工程师（Software Engineer）** 岗位的求职作品集。
作品集围绕一个持续演进的 Go 服务（毕业设计级综合项目，capstone）以及一份为期 21 周的计划（2026-12-25 → 2027-05-20，每周 14 小时）展开，每项任务都对应招聘启事中的一项要求。

完整招聘启事（日文原文、中文翻译及周次对应关系）归档于 [`requirements.md`](requirements.md)。

### 招聘要求覆盖情况

#### 必备条件（Must）

| ID | 要求 | 证明材料 | 位置 / 时间 |
|----|------|----------|-------------|
| MUST-1 | 计算机科学学位或同等实践经验 | 英文 README、5 分钟演示脚本、代码讲解笔记、需求核对清单 | `README.md`、`docs/`（W21） |
| MUST-2 | Go 语言经验 | 带表驱动测试的 Go CLI、支持优雅关闭的 HTTP 服务、并发安全的 Worker Pool | `Go工程/cmd/`、`Go工程/internal/`（W01–W03） |
| MUST-3 | 操作系统、网络、中间件、安全方面的深厚知识 | 诊断速查表、网络路径图、幂等队列、安全基线、DFD + STRIDE | `docs/`（W04–W08、W13、W16、W20） |
| MUST-4 | Kubernetes / Istio 的使用与运维 | 多阶段镜像构建 + SBOM、kustomize overlays、故障排查记录、STRICT mTLS、金丝雀发布与回滚记录 | `deploy/`（W09–W14） |
| MUST-5 | IaC 工具（Terraform / CloudFormation） | 在两个环境中复用的 Terraform 模块、配置漂移恢复记录 | `infra/`（W15–W16） |
| MUST-6 | 公有云上的云原生开发 | 运行于 AKS/EKS 并配合 ACR/ECR 的服务，由 Terraform 部署，可通过 LB 访问 | `infra/`（W15–W16） |
| MUST-7 | CI/CD | GitHub Actions 流水线：test → lint → scan → build → deploy，失败时阻断流程 | `.github/workflows/`（W17） |

#### 加分条件（Want）

| ID | 要求 | 证明材料 | 位置 / 时间 |
|----|------|----------|-------------|
| WANT-1 | 推动分布式系统技术项目 | 金丝雀发布/回滚记录、SLO 仪表板、故障演练报告、2 份 ADR | `docs/`、`adr/`（W14、W18–W19） |
| WANT-2 | 网络安全研究或相关产品开发 | Fuzzing 复现用例 + 回归测试、英文安全评估报告 | `docs/`、`Go工程/internal/`（W20–W21） |

人设与语言方面的要求记录在 [`requirements.md`](requirements.md) 中。

### 仓库结构

各文件夹会在对应周次完成时创建。

```
.
├── requirements.md        招聘启事归档（日文原文 + 译文）及周次对应关系
├── README.md              本文件 — 中 / 日 / 英三语说明，评审者的入口
├── Go工程/                Go 模块（go.mod、cmd/、internal/）
├── 职业路线/               职业路线规划文档（中文）：21 周招聘要求直达路线计划、Go 学习计划、书单、300 字技术记录模板
├── docs/                  架构、威胁建模、安全评估、SLO、报告、速查表
├── adr/                   架构决策记录（ADR）
├── .github/               Issue 模板与 CI/CD 工作流（自 W17 起）
├── deploy/                Kubernetes / Istio 清单（自 W10 起）
└── infra/                 Terraform 模块（自 W15 起）
```

### 当前进度

- **2026-12-25** — 在仓库根目录新增 `职业路线/` 规划文档（路线计划、Go 学习计划、书单、技术记录模板）。
- **2026-12-25** — W01：在 `Go工程/` 下初始化 Go 模块。
- **2026-12-24** — W00：创建仓库骨架（README、招聘启事归档、docs/ 与 adr/ 占位、Issue 模板、.gitignore）。

### 约定

- 除引用日文招聘原文及本三语 README 外，所有文档与提交信息均使用英文撰写。
- 不提交任何密钥、凭据或 `.env` 文件。`.gitignore` 会拦截这些文件，提交前会运行密钥扫描。
- 提交保持小而清晰，使提交历史能够体现服务的演进过程。

---

## 日本語

本リポジトリは、**GMO Flatt Security** の **ソフトウェアエンジニア（Software Engineer）** 職への応募ポートフォリオです。
一つの Go サービスを継続的に発展させるキャップストーンと、21 週間の計画（2026-12-25 → 2027-05-20、週 14 時間）を軸に構成されており、すべてのタスクが求人票の要件に紐づいています。

求人票の全文（日本語原文・中国語訳・週次マッピング）は [`requirements.md`](requirements.md) に保存しています。

### 要件カバレッジ

#### Must（必須条件）

| ID | 要件 | エビデンス | 場所 / 時期 |
|----|------|------------|-------------|
| MUST-1 | コンピュータサイエンスの学位、またはそれと同等の実務経験 | 英語 README、5 分間デモスクリプト、コードウォークスルー資料、要件チェックリスト | `README.md`、`docs/`（W21） |
| MUST-2 | Go の開発経験 | テーブル駆動テスト付き Go CLI、グレースフルシャットダウン対応 HTTP サービス、並行安全なワーカープール | `Go工程/cmd/`、`Go工程/internal/`（W01–W03） |
| MUST-3 | OS・ネットワーク・ミドルウェア・セキュリティの深い知識 | 診断チートシート、ネットワーク経路図、冪等キュー、セキュリティベースライン、DFD + STRIDE | `docs/`（W04–W08、W13、W16、W20） |
| MUST-4 | Kubernetes / Istio の利用と運用 | マルチステージビルドのイメージ + SBOM、kustomize オーバーレイ、トラブルシューティング記録、STRICT mTLS、カナリアリリースとロールバック記録 | `deploy/`（W09–W14） |
| MUST-5 | IaC ツール（Terraform / CloudFormation） | 2 つの環境で再利用する Terraform モジュール、ドリフト復旧記録 | `infra/`（W15–W16） |
| MUST-6 | パブリッククラウドでのクラウドネイティブ開発 | AKS/EKS 上で ACR/ECR と連携して動作するサービス。Terraform で構築し、LB 経由で到達可能 | `infra/`（W15–W16） |
| MUST-7 | CI/CD | GitHub Actions パイプライン：test → lint → scan → build → deploy（失敗時にブロック） | `.github/workflows/`（W17） |

#### Want（歓迎条件）

| ID | 要件 | エビデンス | 場所 / 時期 |
|----|------|------------|-------------|
| WANT-1 | 分散システムにおける技術プロジェクトの推進 | カナリアリリース/ロールバック記録、SLO ダッシュボード、障害訓練レポート、ADR 2 件 | `docs/`、`adr/`（W14、W18–W19） |
| WANT-2 | サイバーセキュリティ研究または関連プロダクト開発 | ファジング再現コード + 回帰テスト、英語のセキュリティ評価レポート | `docs/`、`Go工程/internal/`（W20–W21） |

ペルソナおよび言語に関する要件は [`requirements.md`](requirements.md) で管理しています。

### リポジトリ構成

各フォルダは、該当する週の作業が完了次第追加されます。

```
.
├── requirements.md        求人票アーカイブ（日本語原文 + 訳文）と週次マッピング
├── README.md              本ファイル — 中国語 / 日本語 / 英語の 3 言語対応。レビューアの入口
├── Go工程/                Go モジュール（go.mod、cmd/、internal/）
├── 职业路线/               キャリアパス計画ドキュメント（中国語）：求人要件対応の 21 週間ルート計画、Go 学習計画、書籍リスト、300 字日誌テンプレート
├── docs/                  アーキテクチャ、脅威モデリング、セキュリティ評価、SLO、レポート、チートシート
├── adr/                   アーキテクチャ決定記録（ADR）
├── .github/               Issue テンプレートと CI/CD ワークフロー（W17 から）
├── deploy/                Kubernetes / Istio マニフェスト（W10 から）
└── infra/                 Terraform モジュール（W15 から）
```

### 進捗状況

- **2026-12-25** — `职业路线/` の計画ドキュメントを追加（ルート計画、Go 学習計画、書籍リスト、日誌テンプレート）。
- **2026-12-25** — W01：`Go工程/` 配下に Go モジュールを初期化。
- **2026-12-24** — W00：リポジトリの骨格を作成（README、求人票アーカイブ、docs/ と adr/ のプレースホルダー、Issue テンプレート、.gitignore）。

### 運用ルール

- 日本語求人原文の引用と本 3 言語 README を除き、すべてのドキュメントとコミットメッセージは英語で記述します。
- 秘密情報・認証情報・`.env` ファイルは一切コミットしません。`.gitignore` で除外し、コミット前にシークレットスキャンを実行します。
- コミットは小さく内容の分かるものにし、履歴からサービスの変遷を追えるようにします。

---

## English

This repository is my application portfolio for the **Software Engineer** position at **GMO Flatt Security**.
It is built around one evolving Go service (the capstone) and a 21-week plan (2026-12-25 → 2027-05-20, 14h/week) in which every task is mapped to a requirement from the job posting.

The full job posting (Japanese original, Chinese translation, and week mapping) is archived in [`requirements.md`](requirements.md).

### Requirement coverage

#### Must

| ID | Requirement | Evidence | Where / When |
|----|-------------|----------|--------------|
| MUST-1 | CS degree or equivalent practical experience | English README, 5-minute demo script, code walkthrough notes, requirement checklist | `README.md`, `docs/` (W21) |
| MUST-2 | Go experience | Go CLI with table-driven tests, HTTP service with graceful shutdown, concurrency-safe worker pool | `Go工程/cmd/`, `Go工程/internal/` (W01–W03) |
| MUST-3 | Deep knowledge of OS, networking, middleware, security | Diagnostic cheat sheet, network path diagram, idempotent queue, security baseline, DFD + STRIDE | `docs/` (W04–W08, W13, W16, W20) |
| MUST-4 | Kubernetes / Istio usage and operations | Multi-stage image + SBOM, kustomize overlays, troubleshooting log, STRICT mTLS, canary + rollback record | `deploy/` (W09–W14) |
| MUST-5 | IaC tools (Terraform / CloudFormation) | Terraform modules reused across two environments, drift recovery record | `infra/` (W15–W16) |
| MUST-6 | Cloud-native development on a public cloud | Service running on AKS/EKS with ACR/ECR, provisioned by Terraform, reachable via LB | `infra/` (W15–W16) |
| MUST-7 | CI/CD | GitHub Actions pipeline: test → lint → scan → build → deploy, blocking on failure | `.github/workflows/` (W17) |

#### Want

| ID | Requirement | Evidence | Where / When |
|----|-------------|----------|--------------|
| WANT-1 | Driving technical projects on distributed systems | Canary/rollback record, SLO dashboard, failure drill report, 2 ADRs | `docs/`, `adr/` (W14, W18–W19) |
| WANT-2 | Cybersecurity research or related product development | Fuzzing reproducer + regression test, English security assessment report | `docs/`, `Go工程/internal/` (W20–W21) |

Persona and language requirements are tracked in [`requirements.md`](requirements.md).

### Repository layout

Folders appear as the corresponding weeks are completed.

```
.
├── requirements.md        Job posting archive (Japanese original + translation) and week mapping
├── README.md              This file — Chinese / Japanese / English trilingual README, the entry point for reviewers
├── Go工程/                Go module (go.mod, cmd/, internal/)
├── 职业路线/               Career-path planning documents (Chinese): 21-week job-mapped route plan, Go study plan, book list, 300-word daily journal template
├── docs/                  Architecture, threat model, security assessment, SLO, reports, cheat sheets
├── adr/                   Architecture Decision Records
├── .github/               Issue templates and CI/CD workflows (from W17)
├── deploy/                Kubernetes / Istio manifests (from W10)
└── infra/                 Terraform modules (from W15)
```

### Status

- **2026-12-25** — `职业路线/` planning documents added (route plan, Go study plan, book list, journal template).
- **2026-12-25** — W01: Go module initialized under `Go工程/`.
- **2026-12-24** — W00: repository skeleton created (README, requirements archive, docs/ and adr/ placeholders, issue templates, .gitignore).

### Conventions

- Except for quotes from the original Japanese job posting and this trilingual README, all documents and commit messages are written in English.
- No secrets, credentials, or `.env` files are committed. `.gitignore` blocks them; secret scanning runs before commit.
- Commits are small and descriptive so the history shows how the service evolved.
