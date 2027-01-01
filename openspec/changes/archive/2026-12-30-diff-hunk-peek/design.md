# Design

- `diff.go`：
  - `jumpHunk(dir)` 在无 hunk、已在首个且向上、已在末尾且向下时设置 notice（`no hunks in this file`、`already at first hunk`、`already at last hunk`）；成功跳转清空 notice。保持 `diffCur` 定位与可见性逻辑不变。
  - 新增 `diffCurrentHunkNumber() (idx, total int, ok bool)`：复用 `diffCurrentHunkIndex()`，返回 1-based 编号与总数；无 hunk 或 cursor 在首个 hunk 之前返回 ok=false。
- `pagespec.go`：diff 页 `TitleSegs` 在文件路径段之后追加 `hunk K/N` 段（仅 `ok` 时）；为保持窄终端行为，作为普通 detail 段，可被 `fitPageTitle` 丢弃。检查 `TitleSegs` 现有顺序（diff 页面 344 行附近）后插入。
- `keymap.go`：`diff-hunk` 条目 Long 补充（`previous / next hunk (alerts at the first / last hunk; no hunks notice)`）；`README.md` keymap 块用 `UPDATE_README=1 env -u NO_COLOR go test ./internal/ui -run TestReadmeKeymapUpToDate` 重新生成；帮助页 / --help 自动同步。
- 测试：`internal/ui/diff_hunk_state_test.go`：初始光标在第一 hunk 的 `[` 提示 `already at first hunk`；末尾 `]` 提示 `already at last hunk`；无 hunk 提示 `no hunks in this file`；标题 `hunk K/N` 随光标变化；`TitleSegs` 在窄宽度下被裁掉但不溢出。现有 `diff_copy_hunk_test.go`/`diff_jump_test.go` 不回归。
- spec delta：`terminal-ui`（diff 页 hunk 状态提示与标题段）与 `diff-viewer`（如 hunk 相关要求存在则改，否则新增）。
