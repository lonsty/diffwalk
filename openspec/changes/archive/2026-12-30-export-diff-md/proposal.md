# Proposal: comment export 支持 --format diff-patch / --include-patch（带代码片段的审阅清单）

## Why

`diffwalk comment export` 导出评论清单给外部审阅者/agent 时只包含评论正文与引用的单行 `quote`，没有文件 diff 上下文：审阅者拿到的是一堆片段，需要在本地重新 `git diff` 才能理解。成熟工具（GitHub PR review summary、Gerrit patchset export、`git range-diff`）导出审阅材料时带 patch 或 hunk。新增 `--include-patch` 开关即可让同一导出带有 hunk 上下文（unified diff），而默认输出保持逐字节不变。

## What Changes

- `diffwalk comment export` 新增 `--include-patch`（布尔）：在每条评论的锚点处追加该文件的 diff hunk 作为 fenced code block（```diff ... ```），紧跟在引用行/评论正文之后：
  - 数据来源：当前派生范围的文件 diff（`repo.FileDiffOpts(mode, base, head, path, oldPath, false, ignoreWS)`，与 TUI 同源），按评论所在文件只取一次并缓存；找不到文件 diff 或文件不在变更列表时跳过片段（不影响其余导出）；`--scope` 显式范围无法推导 diff 时在 stderr 警告并跳过片段。
  - 片段截断：每个 hunk 原样输出，最多 3 个 hunk（超过时追加 `... (N more hunks)`），每个片段行数上限 60 行（超过时追加 `... (truncated)`）。
  - 与 `--json` 组合：每条评论对象增加可选 `patch` 字段（string，同上内容）；未加 `--include-patch` 时 JSON 字段完全不变（`omitempty`）。
  - `--include-patch` 与 `--out` 可同用；`--include-patch` 对 Markdown 文本（给 Claude 的 export）与 `--json` 都生效；`send` 子命令不改变（保持原有发送格式）。
- README：`## Comment CLI` 增加 `--include-patch` 说明与用法行；`commentUsage` 增加该 flag。
- 测试：`cmd/diffwalk/comment_patch_test.go`：默认输出不含 patch/字节不变、`--include-patch` Markdown 含 ```diff 片段与 hunk 头、截断上限、`--json` patch 字段、缺失文件跳过、`--scope` 警告、`--out` 写文件、只读。

## Assumptions

- 片段内容来自 unified diff 文本，按评论锚点所在 hunk 选取：`@@` 头 + 该 hunk 的行；不实现按行号精确切片（hunk 粒度即可满足上下文需要）。
- 默认导出文本与 JSON 逐字节不变（`--include-patch` 只在显式开启时生效）。
- `--include-patch` 与 `--include-resolved` 正交；resolved 评论仍按既有规则不出现在正文（与 TUI 一致），但 `--json` 中按 selected 集合给出。
