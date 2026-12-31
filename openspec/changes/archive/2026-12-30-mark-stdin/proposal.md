# Proposal: mark add/remove 支持 --stdin 与 --null 从标准输入读取路径

## Why

脚本/agent 批量标记审阅时常见模式是 `git diff --name-only | diffwalk mark add ...` 或 `git diff -z --name-only | xargs -0 ...`。目前 `mark add/remove` 只接受位置参数：路径多时受命令行长度限制，含空格/换行的路径在 shell 里也要小心转义。`diffwalk ignore check` 已有 `--stdin`/`--null` 先例（第 202 轮），mark 应保持一致，形成可组合的管道接口。

## What Changes

- `diffwalk mark add PATH... [--all] [--stdin] [--null] ...` 与 `diffwalk mark remove` 新增：
  - `--stdin`：从标准输入追加路径（换行分隔；行首尾空白裁剪，空行忽略）；`--null`：标准输入改为 NUL 分隔、路径逐字保留（不裁剪，空记录忽略；与 `git diff -z --name-only` / `git ls-files -z` 一致）。`--null` 只允许与 `--stdin` 同用（否则退出 2）。
  - 位置参数与 `--stdin` 可同时使用（先位置参数后标准输入，去重保序）；`--all` 与位置参数互斥的既有规则扩展为与 `--stdin` 也互斥（退出 2）。
  - `--null` 时文本输出每条记录以 NUL 结尾而非换行（与 `ignore check --null` 一致）；`--null` 不能与 `--json`/`--dry-run` 同用？—— `--dry-run` 可同用（只是预览，不加 NUL 终止？）简化：`--null` 与 `--json` 互斥（退出 2）；`--dry-run` 与 `--null` 可同用，文本仍 NUL 终止。
  - 缺目标判定更新：无位置参数、无 `--all`、无 `--stdin` 才报缺目标（退出 2）。
  - 标准输入读失败退出 2 并说明；`--stdin` 无标签/无内容：读取 0 条路径 → 等同无目标（退出 2 说明无输入路径）。
  - 仍然只接受当前变更文件列表中的路径（退出 2 点名 offender），路径按 cwd 解析（同现有 mark）。
- README `## Mark CLI` 与 `markUsage` 更新；completion 表补 `--stdin`/`--null`（mark add/remove）。
- 测试 `cmd/diffwalk/mark_test.go` 增：换行 stdin、`--null` 逐字路径（含空格）、位置+stdin 混合去重、`--all --stdin` 互斥、`--null` 无 `--stdin` 退出 2、`--null --json` 退出 2、空 stdin 退出 2、无效路径退出 2、`--dry-run --stdin` 不写库。

## Assumptions

- `splitStdinPaths`（第 202 轮实现）复用：换行模式 TrimSpace，NUL 模式保留原样。
- 纯文本输出在 `--null` 时用 NUL 终止（与 ignore check 一致），`--json` 始终为 JSON。
