# Proposal: diff 页 hunk 上下文与统计呈现完善

## 背景

diff 页已有 hunk 导航（`[`/`]`）、hunk/full diff 复制（`H`/`D`）与行号跳转（`:`），但审阅大改动时仍缺三处成熟 diff 工具（delta、GitHub、VS Code diff）都具备的信息与动作：

1. 页头/正文看不到当前处于第几个 hunk（GitHub 显示 `hunk 2 of 7`），`]` 到末尾时无反馈；
2. 当前文件有 hunk 时没有"只显示当前 hunk / 跳到某个 hunk"的入口（许多大文件只想重看某一段）；
3. 搜索命中数已有，但 hunk 级操作没有快捷键提示与帮助条目。

## 目标

- 新增 diff 页 keymap 条目（单一来源表，进帮助页 / `--help` / README）：
  - `diff-hunk-prev` / `diff-hunk-next` 保持 `[`/`]`，但补充到末尾/开头时的状态栏提示（`already at last hunk` / `already at first hunk`）与无 hunk 时提示（`no hunks in this file`）。**检查现状**：`jumpHunk` 当前静默不动作。
  - 新增 `g`-系? 不冲突：用 `diff-hunk-count`? 简化：新增标题段 `hunk K/N`（当前逻辑行所属 hunk；光标在第一 hunk 之前时不显示）。在 `pagespec.go` 的 diff 标题 `TitleSegs` 中追加该段（窄终端可被裁掉）。
  - 新增复制当前文件全部 hunk 失败时提示无需改。
  - 新增 `diff-hunk-jump`：`{`/`}` 已被评论导航占用，不改。
- 新增 CLI/文档说明无需改（TUI only）。

## 非目标

- 不改 diff 渲染（delta 参数、布局、配色）与搜索/评论锚点语义；
- 不改 hunk 解析（`findHunksPlain`/`parseRawDiffHunks`）；
- 不新增 CLI 子命令。

## 影响

- `internal/ui/diff.go`、`internal/ui/pagespec.go`、`internal/ui/keymap.go`、`README.md`（keymap 重新生成）、测试与 spec。
