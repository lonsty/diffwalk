# Design

- `renderRepoRow`：
  - 目录 icon/name 行：`b.addColored(m.theme.Dir, icon); b.add(" "); b.addBoldColored(m.theme.Dir, n.Name); b.addColored(m.theme.Dim, "/")`；`n.RepoCnt > 0` 时用 `rightAlignWidth(fg(Guide, itoa(cnt)), len(cnt), width-1)`（十进制数字为 ASCII，显示宽度等于字节长度，避免重扫）。
  - 仓库行：`repoIcon` 与名称 `b.addColored(m.theme.Body, ...)`，名称后 `b.add("  "); b.add(m.repoBranchLabel(st))`（已是染色串，不能用 addColored 二次着色；用 `b.add` 测量其宽度），状态段 `b.add("  "); b.add(seg)`。
  - `withHover` 仍最后执行，`StringPadded(width)` 保持与旧行同宽。
- `renderClaudeRow`（查看实际实现后按段替换；Segments 含 fg 染色串时用 `b.add(seg)` 而不是 `addColored`，避免重复 SGR）。
- `picker.go`：先审查 `viewPicker`，只在单行不会跨 `fill`/`clip` 语义的地方引入 `lineBuilder`；若 diff 过大可把 picker 行迁移留到下轮，只保留 `renderRepoRow`/`renderClaudeRow`。
- 参考测试：`refRenderRepoRow`/`refRenderClaudeRow` 复制旧代码；`BenchmarkRenderRepoRow`/`BenchmarkRefRenderRepoRow` 等。

- 实际落地为 `renderRepoRow`（目录行与仓库行）与 `renderClaudeRow` 的段写入改为 `lineBuilder` 辅助（`addBoldColored`/`addColored`/`rightAlignWidth`），`picker.go` 的双列行因跨 `fill`/`clip` 填充与列对齐计算保持原实现（未纳入本变更）；`picker-row-builder` 规范对应的行渲染指 repo/Claude 列表行。
