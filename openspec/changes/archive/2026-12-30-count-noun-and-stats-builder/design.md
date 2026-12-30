# Design

- `countNoun(n, singular)`：旧 `if n==1 { return "1 "+singular }; return itoa(n)+" "+singular+"s"`。新实现 `var b strings.Builder; b.Grow(len(singular)+8); b.WriteString(itoa(n)); b.WriteByte(' '); b.WriteString(singular); if n != 1 { b.WriteByte('s') }; return b.String()`。输出一致（n 可为负数时旧实现同样加 s）。
- `comment.FormatCounts`：领域层用 builder 写总句与括号三类型（保持 `strconv.Itoa` 调用与顺序），`ui.formatCommentCounts` 仍委托领域函数。
- `treePage.TitleSegs`：把 `stats` 构建改为单 builder：`countNoun(files,"file")`、`" · "`、`itoa(reviewed)`、`" reviewed"`、可选 `" · "+comments`、可选 `" · "+itoa(lowAttention)+" low-attention"/" hidden"`、可选 `" · "+revFilter.label()+" only"`。`diffPage.Tail`：`statOf` 已有 builder；尾部用 builder 依次写 `stripANSI(s)+"  "`、`formatCommentCounts`+`"  "`、搜索段（`/q  no match` 或 `/q  i/n` 后两空格）、位置段 `min(off+1,len)/len `。字节与旧实现一致。
- 测试参考实现复制旧代码，覆盖多状态；benchmark 前后对比。

- `treePage.Tail` 也改为单 builder 写入 `cursor+1/len · rows start-end `，与其他被改写的统计尾部一致。
