# Design: scopes/show --jsonl

## 决策

- `scopes`：在现有 `if pf.bools["json"]` 分支后加 `if pf.bools["jsonl"]`，用 `json.NewEncoder(c.stdout)`（无缩进）逐条 Encode 同一个 `cliScope` 值；解析阶段先做互斥校验（`--jsonl` 与 `--json`、`--prune`）。`--empty`/`--sort`/`--reverse`/`--limit`/`--offset` 与列表一致。
- `show`：把现有 JSON 分支的 `out` 构造抽成共享循环，`--json` 保持 `len==1 ? out[0] : out` 的包装，`--jsonl` 恒逐条输出每个 `cliComment`；先校验全部 id 的既有逻辑不变（缺失 id 退出 1 前无输出）。
- 错误文案沿用各子命令前缀：`diffwalk comment scopes: --jsonl cannot be combined with --json`、`diffwalk comment scopes: --jsonl only applies when listing (not with --prune)`、`diffwalk comment show: --jsonl cannot be combined with --json`。
- 同步 completion `subFlags` 中 scopes/show 的列表（bash/zsh/fish 通用表派生的位置；检查 scopes 是否有特判分支）。
- README 与 usage 的 `--jsonl` 说明补充 scopes/show。
