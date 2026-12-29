# Proposal: BuildTree 单遍扫描路径

## Why

`diff.BuildTree` 为每个文件 `strings.Split(f.Path, "/")` 分配片段切片，并为每层目录 `strings.Join(parts[:idx+1], "/")` 分配完整路径串（`BenchmarkTreeView` 分配 profile：`strings.Split`/`genSplit` 6.5k 对象、`BuildTree` 共 ~20k 对象，占 ~9%）。路径拆分与目录路径拼接均可直接按 `/` 位置切片完成，无需中间分配。

## What Changes

- `BuildTree` 以 `strings.IndexByte` 单遍扫描 `/` 逐段取得 name 与目录路径（原 `Path` 的前缀切片，不分配），用现有 `cur.Children` 查找/创建目录节点，目录优先、名称升序的排序与输出树结构不变。
- 文件节点、目录节点、`Annotate`、`VisibleRows` 语义不变；不新增公开 API。

## Assumptions

- 以现有 `TestBuildTreeOrderAndNesting` 及 `BenchmarkTreeView` 对照验证树结构与顺序完全一致。
