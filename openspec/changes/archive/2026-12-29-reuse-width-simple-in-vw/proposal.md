# Proposal: statOf 用单个预分配 Builder 构造

## Why

`statOf` 每次为文件树行构造 `+N -M` 彩色统计文本时，先创建 `parts []string`，再为每段调用 `fg`（两次字符串拼接分配一个临时段串），最后 `strings.Join` 再拼接一次；`BenchmarkTreeView` 分配 profile 中 `statOf` 占 ~9% 分配字节、~30% 分配对象，且 `fg` 的最大调用来源之一就是 `statOf`。用单个预分配 `strings.Builder` 直接写出 SGR 前缀、文本与 reset，可消除切片和中间拼接。

## What Changes

- `statOf` 保留 `statKindOf` 分类与 `fg` 语义（颜色为空时 `sgrFgOpen` 返回空串则不加转义），改用 `strings.Builder`（`Grow(40)`）直接写入各段，返回 `(coloured, plainWidth)` 不变。
- `statOfPlain` 与 `statKind` 不变；`BenchmarkTreeView` 分配预计从 329 allocs/op 降到 ~222，耗时略降。

## Assumptions

- 颜色值覆盖内置主题、mono、空颜色、256 色与 #rrggbb；全部输出字节与原实现一致。
