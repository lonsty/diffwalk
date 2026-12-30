# Design

- `helpRow(k, d)`：
  - 旧：`"   " + fg(Accent, fill(k, helpKeyWidth())) + fg(Body, d)`；`fill(k, w)` = `k + spaces(w - vw(k))`（当 vw(k) < w）。
  - 新：`var b lineBuilder; b.prealloc(len(k)+len(d)+48); b.add("   "); b.addColored(Accent, k); if pad := helpKeyWidth()-b.displayWidth()+3? `——注意 b.displayWidth 包含 3 个缩进；计算 key 宽度需先在 key 写入后取 `b.w - 3` 或用独立 `kw` 变量：`w, simple := widthOfSimple(k); if !simple { w = vw(k) }; if pad := keyW - w; pad > 0 { b.add(strings.Repeat(" ", pad)) }`。但旧 `fill` 用 `vw(k)`，对 simple key `widthOfSimple` 应一致（ASCII/PUA 简单宽度）；对非 simple key（如含组合字符的自定义测试 key）需用 `vw` 保持一致——直接调用 `vw(k)` 也简单，key 串短。为字节一致，使用 `kw := helpKeyWidth(); pad := kw - vw(k)` 后直接写空格（或 `strings.Repeat`）。最后 `b.addColored(Body, d)`。
  - 注意 mono 主题下 `addColored` 不写 SGR，与 `fg` 一致。
- `helpKeyWidth()` 仍是包初始化缓存。
- 测试参考实现复制旧代码；benchmark `BenchmarkHelpRow` 对照。

- 评审修正：实现改用 `lineBuilder`（`prealloc`、`add("   ")`、`addColoredPadded(Accent, k, pad)`、`addColored(Body, d)`），新增 `lineBuilder.addColoredPadded` 复用缓存 SGR 前缀并把补齐空格放在同一前景 span 内（与 `fg(Accent, fill(k, w))` 字节一致），不重复内联 reset 逻辑。`BenchmarkHelpRow` 1 alloc vs 旧 4 allocs。
