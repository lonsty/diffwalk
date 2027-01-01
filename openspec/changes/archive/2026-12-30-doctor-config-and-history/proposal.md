# Proposal: doctor 增加 config 与 history 诊断项

## 背景

`diffwalk doctor` 检查 git/delta/repo/ignore/store/claude/env（第 4 轮的诊断页），
但第 272 轮引入的 `$DIFFWALK_HOME/history.json`（查询历史持久化）与第 274 轮的全局
配置文件 `$XDG_CONFIG_HOME/diffwalk/config`（config set/unset）尚无诊断：用户排查
"为什么布局是 split"、"历史为什么丢了/读不出来" 时 doctor 不显示配置来源与历史文件
状态。成熟工具（gh doctor、brew doctor）会把可写配置与用户状态文件纳入体检。

## 目标

- `doctor` 新增两个检查项：
  - `config`：报告配置路径（`config path`）、是否存在、是否可解析；有效覆盖项以
    `key=value (file|env)` 列出（`base`/`compare`/`layout`/`theme`/`icons`/`whitespace`
    中来自配置文件或 DIFFWALK_* 环境变量的条目）；解析失败为 warn 并附错误（行号），
    与现有 `env` 检查对损坏配置的处理一致。
  - `history`：报告 history.json 路径、是否存在、条目数（各输入类型的总条数）、
    是否可读；版本不兼容（`unsupported history version`）为 warn 并说明不会被覆盖，
    JSON 损坏为 fail；缺失文件为 ok（`absent`）。
- 文本输出与 `--json`/`--jsonl` 沿用现有 doctor 结构（`checks[]` 的
  name/status/detail），所以 `--json`/`--jsonl` 自动包含新项。
- README Doctor 段、usage、cli-diagnostics spec delta；新增测试
  `cmd/diffwalk/doctor_config_history_test.go`（无配置 PASS、配置覆盖项列出、损坏配置
  FAIL、history 缺失 PASS、正常条目数、版本不兼容 WARN/FAIL）。

## 非目标

- 不改 doctor 既有检查项的输出文案；不改 config/history 的读写逻辑。
