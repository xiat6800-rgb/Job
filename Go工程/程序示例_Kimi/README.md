# Go 专项学习计划 · 每日程序示例

本目录对应 `Go_专项学习计划.html` 的 D01–D21。每一天都是独立包，既可以单独运行，也可以在根目录统一构建、测试。

所有构建、测试、Makefile 和 race 检查建议在 WSL2 中执行。当前代码使用 `go 1.26.0` 模块声明，可在本机 Go 1.26.4 与计划要求的更新版本 Go 上运行。

## 每天怎么运行

在 `程序示例_Kimi` 根目录执行：

| 天数 | 主题 | 示例运行命令 |
| --- | --- | --- |
| D01 | 工具链与三件套 | `go run ./D01_toolchain` |
| D02 | 变量、常量与字符串 | `go run ./D02_values` |
| D03 | 控制流与函数 | `go run ./D03_control_flow -n 15 -upper` |
| D04 | 切片、映射与排序 | `go run ./D04_csv_cli -file D04_csv_cli/sample.csv -n 2` |
| D05 | 结构体与值语义 | `go run ./D05_structs` |
| D06 | 方法与接收者 | `go run ./D06_methods` |
| D07 | 接口与多态 | `go run ./D07_interfaces` |
| D08 | 嵌入与组合（装饰器为选做） | `go run ./D08_composition` |
| D09 | 错误是值 | `go run ./D09_errors` |
| D10 | 表驱动测试 | `go run ./D10_table_tests -file D04_csv_cli/sample.csv` |
| D11 | 基准与静态检查（基准为选做） | `go test ./D11_benchmark_lint -bench . -benchmem` |
| D12 | 模块与包划分 | `go run ./D12_packages/cmd/taskctl -file D12_packages/tasks.csv -limit 2` |
| D13 | 配置与日志 | `TASKD_PORT=9000 go run ./D13_config_logging -port 9100 -v` |
| D14 | 可交付的仓库 | `cd D14_deliverable_repo && go run ./cmd/taskctl -file tasks.csv` |
| D15 | 路由与状态码 | `go run ./D15_http_routes` |
| D16 | 上下文与 JSON | `go run ./D16_context_json` |
| D17 | 优雅关闭 | `go run ./D17_graceful_shutdown` |
| D18 | 测试 HTTP 与文档 | `go test -cover ./D18_http_testing` |
| D19 | goroutine 与 channel | `go run ./D19_goroutines_channels` |
| D20 | 并发模式（重试为选做） | `go run ./D20_worker_pool` |
| D21 | 竞态与复盘 | `go test -race ./D21_race_retrospective` |

D15–D17 是长驻 HTTP 服务，使用 `http://localhost:8080/healthz` 等端点访问，按 Ctrl+C 停止。各服务的端点和状态码见对应测试；D18 另有英文 `api.md`。

## 统一检查

在 WSL2 中从本目录执行：

```bash
go build ./...
go test ./...
go vet ./...
go test -race ./...
```

D11 和 D14 各自提供 `.golangci.yml`：

```bash
golangci-lint run --config D11_benchmark_lint/.golangci.yml ./D11_benchmark_lint/...
cd D14_deliverable_repo && make lint
```

## 故意制造的竞态

`go test -race` 全部保持绿色。D21 把故意竞争代码放在单独 flag 后，只在你主动观察报告时运行：

```bash
go run -race ./D21_race_retrospective -demo-race
```

这条命令预期因检测到数据竞争而以非零码退出。读报告的方法见 `D21_race_retrospective/RACE_REPORT.md`。
