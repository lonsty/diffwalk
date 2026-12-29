# Proposal: 页眉布局复用宽度并单 Builder 渲染 quick 块

## Why

`renderHeaderWithTitle` 每次渲染先调用 `computeHeader`（`computeHeaderFor`）再重新测量 `hl.rightBlock`；其中 `computeHeaderFor` 已为每一段 `sep`、`title`、`segs[i].text` 逐次 `vw`，随后又 `vw(hl.rightBlock)`（含 quick 块重复扫描），`renderQuickSegs` 还逐段 `+` 拼接（每次多段临时串）。`BenchmarkTreeView` CPU profile：`renderHeaderWithTitle`/`computeHeaderFor`/`vw` 占 ~8%，分配 profile：header 路径 ~20k 对象。可把 quick 块与分隔符宽度在布局阶段累计，渲染写入同一 builder，去掉重复测宽与临时拼接。

## What Changes

- `headerLayout` 记录 `quickW`、`sepW`、`rightW`，`computeHeaderFor` 在已有 `vw(segs[shown].text)` 循环中累计 `quickW`（不加 `quickGap`？与原 `rightBlock` 宽度一致：`shown>0` 时 `quickW + sepW + rw`），直接算 `start`，不再对 `hl.rightBlock` 重新 `vw`。
- `renderQuickSegs` 改为单 `strings.Builder`（`Grow`），一次写出各段 key/label 样式，不改变任何字节。
- 输出与布局完全不变（`headerLayout` 不导出，仅内部）。

## Assumptions

- 以现有 `footer_layout_test.go`、`chrome_test.go`、`hover_test.go` 页眉/quick 区测试与新增参考对照测试验证。
