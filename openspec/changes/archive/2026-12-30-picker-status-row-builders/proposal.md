# Proposal: 仓库状态段、ref picker 分支/提交行拼装走单 Builder

## Why

`repoStatusSegments`/`treeStatusSegments` 每次渲染都以 `[]string` 收集染色段再 `strings.Join`；ref picker 的分支行、提交行、列头也由多层 `+`/`fg`/`fill`/`clip` 拼接。列表页滚动时每帧重绘这些行，统一改为预分配 `strings.Builder`/`lineBuilder` 写入可减少临时分配，并保持与旧实现逐字节一致。

## What Changes

- `repoStatusSegments` 与 `treeStatusSegments`：用单预分配 builder 写入 `+N`、`!N`、`?N`、`⇡N`、`⇣N` 段（颜色与顺序不变，分段间单空格）。
- `viewPicker` 左列分支行（worktree 行与普通分支行含 gutter、`branchLabel`）与右列提交行（worktree 行、commit hash/author/time/subject 行）、列头（branches/commits 标题与过滤计数、分隔符 ` │ `）改为 `strings.Builder` 预分配写入；`fill`/`clip`/`padColumn` 与列宽计算保持原顺序与语义，输出逐字节一致。
- 新增参考测试：以旧实现为参考，对状态段（含 0/非 0 组合）、分支行与提交行（当前/选中/焦点/远程分支/分离 HEAD/长名裁剪）逐字节比较；benchmark 对比 `BenchmarkRepoStatusSegments`、`BenchmarkPickerRows`。

## Assumptions

- 仅替换字符串拼装，不改变颜色、列宽、裁剪与渲染结果；现有 picker 测试与新参考测试验证。
