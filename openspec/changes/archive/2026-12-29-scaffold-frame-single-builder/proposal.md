# Proposal: 页面框架用单个预分配 Builder 拼装整帧

## Why

pprof（`BenchmarkTreeView`）显示 `scaffoldLines` 自身占全部堆分配的约 17%（42.5% 含下游）：帧的拼装是

```go
return m.renderHeaderWithTitle(title) + "\n" +
    m.rule() + "\n" +
    strings.Join(lines, "\n") + "\n" +
    m.rule() + "\n" +
    hintLine
```

先 `strings.Join` 生成整段 body 字符串，再由多段 `+` 生成中间串并再次拷贝全部内容。终端帧的 body 长度随高度线性增长，每帧因此多出一次 body 大小的分配与拷贝。

成熟终端渲染器（bubbletea 的 View 拼装、btop/ncdu 的帧输出）把整帧写入一个预分配 buffer，不生成中间行拼接串。

## What Changes

- `scaffoldLines` 改为用一个 `strings.Builder` 预分配后逐段写入：页眉、规则线、逐行 body（行间写 `\n`，不再 `strings.Join`）、规则线、页脚；返回单次 `String()`。
- 预分配大小按实际内容累加（处理行时累计各行长度）。
- 输出字节序列与旧实现完全一致。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 页面框架用单个预分配 Builder 拼装帧，消除 body 的中间拼接字符串分配与拷贝；帧输出不变。
