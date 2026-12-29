# Design

## Context

`fitTokens(tokens, avail)` 当前：

```go
for len(tokens) > 1 && vw(m.joinStatusTokens(tokens)) > avail {
    tokens = tokens[1:]
}
```

`joinStatusTokens` = `strings.Join(tokens, fg(theme.Faint, " · "))`。每次迭代都分配一个拼接串再 `vw` 扫描。`renderRow` 之后再次 `joinStatusTokens(tokens)` + `vw(zone)`。未裁剪时两次拼接同一内容。

## Goals / Non-Goals

**Goals:** 用令牌宽度和计算联合宽度；未裁剪时复用 `zoneFull` 与宽度；输出字节/宽度不变。

**Non-Goals:** 不改令牌内容/顺序/选择规则、不改 `joinStatusTokens` 输出格式、不改其它页面。

## Decisions

- `fitTokens`: `sepW := vw(m.joinStatusTokens(nil[:1]))`? 更简单：`sepW := vw(fg(m.theme.Faint, " · "))`（分隔符就是该字符串）。计算 `sum := 0; for _, t := range tokens { sum += vw(t) }`；`total := sum + (len(tokens)-1)*sepW`。丢弃首令牌：`total -= vw(tokens[0]) + sepW; tokens = tokens[1:]`。循环 `for len(tokens) > 1 && total > avail`。等价于 vw(join) 因为分隔符与令牌都是不含组合字符的独立视觉串；对一般性也可保留 `vw(join)` 作为最终校验？不必要。
- `renderRow`:
  ```go
  tokens := m.fileStatusZone(f)
  zoneFull := m.joinStatusTokens(tokens)
  zoneFullW := vw(zoneFull)
  ...
  avail := zoneLimit - bw - zoneFullW - 1
  ...
  kept := m.fitTokens(tokens, zoneLimit-bw-vw(name)-1)
  zone, zoneW := zoneFull, zoneFullW
  if len(kept) != len(tokens) {
      zone = m.joinStatusTokens(kept)
      zoneW = vw(zone)
  }
  tokens = kept
  ```
  之后 `if zone != "" { if avail := zoneLimit - b.displayWidth() - 1; avail > 0 { if zoneW > avail { zone = trimWidth(zone, avail) }; b.rightAlign(zone, zoneLimit) } }`。
- 注意：`zoneFull == ""` 当 tokens 为空；includeBar 不变。

## Risks / Trade-offs

- [等价性] `vw(join)` 可加性对当前令牌成立（无 combining/emoji 序列）；对照测试与既有 `TestRenderRowMatchesVwReference` 全宽度/状态组合验证。
- [裁剪后] 裁剪后仍会拼接一次（不可避免，因为要 trim/rightAlign 字符串），但不再重复 n 次。
