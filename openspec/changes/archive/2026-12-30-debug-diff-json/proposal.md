# Proposal: --debug-diff 支持 --json 机器可读输出

## Why

`--debug-diff` 目前只有面向人的文本格式，脚本/CI/agent 想解析 refs、文件列表、scope 与评论计数只能抓文本。成熟 CLI（`gh`、`rg --json`、`git` 的 `-z`）都为诊断命令提供结构化 JSON 输出。`diffwalk comment list/show/summary/scopes` 已经全部有 `--json`，诊断入口保持一致。

## What Changes

- `cmd/diffwalk/main.go`：`runDebugDiff` 解析 `--json` 开关（放在 `parseCompareFlag` 之前从参数中剥离）。启用时 stdout 输出单个 JSON 对象（`json.Encoder` + 2 空格缩进，末尾换行），字段固定：
  - `repoRoot`（字符串；仓库外为 `null`）
  - `repos`（仅仓库外：`[{rel, branch}]`）
  - `compare`、`mergeBase`
  - `base`/`head`：`{label, rev}`（与文本行一致：`Label()` 与 `Rev()`）
  - `files`：`[{path, oldPath, status, added, deleted, lowAttention}]`（`status` 为单字符 `A/M/D/R/?`；零状态按 `M` 输出，与文本一致）
  - `scope`：`{key, kind}`（不可用时 `key=""` 且 `kind=""`）
  - `store`：`{path, available, error}`（不可用时 `available=false` 且带 `error`）
  - `comments`：`{total, open, resolved, outdated, files:[{path,total,open,resolved,outdated}]}`（store 不可用或 scope 不可用时省略该字段；评论读取失败时 `error` 字段？——简化：失败时 `comments` 为 `{"error":"..."}`；无评论时计数为 0 且 `files` 为 `[]`）
  - `ignore`：`{path, error}`。
  文本模式输出 MUST 逐字节不变。
- `cmd/diffwalk/main.go` 的 usageTail `--debug-diff` 行与 README 用法/诊断说明补充 `--json`。
- 测试 `cmd/diffwalk/main_test.go`：仓库内 JSON 字段断言、store 不可用、无评论、仓库外 repos 数组、`--json` 与位置参数 base 共存、`--json` 不影响文本模式。

## Assumptions

- 用户不可达，自行决定字段命名采用 camelCase（与 comment CLI 的 `--json` 一致）与固定 schema（不添加 schema 版本字段；字段扩展以新增键为原则）。
