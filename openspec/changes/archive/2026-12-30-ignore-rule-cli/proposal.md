# Proposal: diffwalk ignore 增加 test 子命令并让 check 支持 --stdin/--quiet

## Why

`diffwalk ignore` 第一版只有 check/rules/path/init。常见脚本用法（同 `git check-ignore --stdin -z --quiet`、`rg --files --hidden` 管道）还需要：从标准输入读一串路径（例如 `git status -z`/`git diff --name-only` 的输出）、只要退出码不要输出（`--quiet`，`git check-ignore -q`）、以及像 `git check-ignore -v` 那样直接把“是否隐藏/命中规则”以稳定格式给机器读。`check` 目前一次调用传入大量位置参数容易撞 shell 长度限制，也不支持 NUL 分隔。

## What Changes

- `internal/diff/ignore.go`：保持现有 API；新增 `(*IgnoreRules).MatchPath` 无需（`MatchInfo` 已够）。
- `cmd/diffwalk/ignore.go`：
  - `check` 新增 `--stdin`（从标准输入逐行读路径；`--null`/`-z` 搭配时以 NUL 分隔，支持空路径跳过与 `\r\n` 去除）、`--quiet`（`-q` 等价，不输出只靠退出码）、`--null`（输出以 NUL 而非换行分隔文本/JSONL？——对 `--json` 不支持 `--null`，退出码 2）。
  - `check --jsonl`：每路径一行 JSON 对象，流式输出（与 `--json` 互斥）。
  - 位置参数与 `--stdin` 可同时使用（先位置参数后标准输入顺序）；两者都没有 → 用法错误退出码 2。
  - `--quiet` 与 `--json`/`--jsonl` 互斥（退出码 2）。
- `ignoreUsage` 与 README `## Ignore CLI` 更新。
- 测试 `cmd/diffwalk/ignore_test.go` 增加 `--stdin`（换行与 NUL）、`--quiet`、`--jsonl`、互斥错误、stdin 空行跳过、`--null` 输出。

## Assumptions

- `--quiet` 语义与 `git check-ignore -q` 一致：仅退出码 0（任一路径低关注）/1（无）/2（错误）。
- `--stdin` 读到的路径按当前目录解析（同位置参数），空行忽略。
