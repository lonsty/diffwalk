# Design

- `repoStatusSegments`/`treeStatusSegments`：单 builder，`first` 标记决定是否写空格；颜色保持原各自主题色（repo: Accent/ Added/Modified/RepoAhead/RepoBehind；tree: Dim/Added/Modified/RepoAhead/RepoBehind）。旧实现在 `st.Empty` 返回 ""；保持。
- `viewPicker`：
  - 左分支行：worktree 行旧 `fg(Dim,"  ")+fg(Accent,"working tree")` -> builder 写两段；普通行 `" "+gutter+branchLabel(...)`，其中 gutter 为 Dim `"  "`、Accent `"* "` 或 Added `"● "`；`branchLabel` 拆成 `writeBranchLabel(b, name, current)`（`italic(fg(Faint, remote+"/"))` 保持 `\033[3m` 前缀与 `\033[23m` 结束，再 fg(nameColor, rest)）。
  - 右提交行：worktree 行三段、commit 行 `" "+gutter+fg(hashColor,short)+"  "+fg(Dim,author)+" "+fg(Faint,fill(when,13))+" "+fg(Body,clip(subject,...))`，其中 `author = fill(clip(it.author,14),14)` 仍按旧计算（可再优化为常量列宽）；builder 按原序写同样字节，之后仍走 `fill(clip(line,rightW),rightW)` 与 `withHover`。
  - 列头：`lc`/`rc` 构建与过滤计数行改 builder（`fmt.Sprintf(" %d/%d", ...)` 改为 itoa 拼接，必须与 Sprintf 输出一致：空格 + 数字 + "/" + 数字）。
  - 不改 `padColumn` 与 `pickerColumns` 宽度。
- 测试：`TestStatusSegmentsMatchReference`、`TestBranchLabelMatchesReference`（writeBranchLabel）、`TestPickerRowsMatchReference`（pickerBranchRow/pickerCommitWorktreeRow/pickerCommitRow/pickerLeftHeader/pickerRightHeader）。benchmark：`BenchmarkPickerRows`/`BenchmarkRefPickerRows`、`BenchmarkRepoStatusSegments`/`BenchmarkRefRepoStatusSegments`。
- 评审修正：`viewPicker` 每帧只解析一次 `effectiveCommit`/`currentSideBranch` 并以 `pickerCommitRowFor` 传给每行（消除旧实现每行扫描 commits 的 O(rows×commits)）；`pickerCommitWorktreeRow`/`pickerRightHeader` 接收列宽并 `prealloc(width)`；移除仅测试使用的 `branchLabel`（统一为 `writeBranchLabel`）；删去未使用的 `fmt` 导入。
