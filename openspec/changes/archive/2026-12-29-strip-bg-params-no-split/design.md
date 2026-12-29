# Design

## Context

`stripBgParams(params string) (kept string, reset bool)` 被 `applyBg` 对每个 SGR `m` 序列调用。当前：

```go
fields := strings.Split(params, ";")
kept := make([]string, 0, len(fields))
for i := 0; i < len(fields); i++ {
    f := fields[i]
    if f == "" { reset = true; continue }
    n, err := strconv.Atoi(f)
    if err != nil { kept = append(kept, f); continue }
    switch n {
    case 0: reset = true; kept = append(kept, "0")
    case 48: ... drop 48;2;r;g;b / 48;5;n / 48;next (checking fields[i+1]'s ':'-prefix)
    case 49: // drop
    case 38, 58: keep f and its args (2 -> i+5, 5 -> i+3, default -> i+1)
    default: kept = append(kept, f)
    }
}
if len(kept) == 0 { return "", reset }
return strings.Join(kept, ";"), reset
```

`strings.Split` allocates a slice of len n and `SplitN` more per check.

## Goals / Non-Goals

**Goals:** 单遍扫描，仅一次输出串分配（`strings.Join` 或 `strings.Builder`），无字段切片；语义逐输入一致。

**Non-Goals:** 不改 SGR 解析状态机与 `applyBg` 输出；不改其它文件。

## Decisions

- 用一个索引扫描 `params` 的 `;` 段：`nextField(params, i) (field string, next int)` 返回切片与下一个起始位置（不含分隔符）。迭代时保持原 `i` 语义：`fields` 数组的下标 i 与跳过计数 `i += 4/2/1` 转换为向前移动字段个数。用循环 `idx := 0; for idx < nf`，其中 nf 可用先扫描计数或动态：原算法依赖 `len(fields)` 判断 `i+1 < len(fields)` 与 `end > len(fields)`；单遍实现可预先用 `strings.Count(params, ";")+1` 得到字段总数（不分配），再按字段游标前进。
  - 注意 `strings.Split("", ";")` 返回 `[""]`，但函数开头已处理 `params == ""` 直接返回 `("", true)`。
- 保留段收集用 `[]string` 或直接 `strings.Builder` 按需写分隔符：用 `strings.Builder` 记录已写参数个数，避免 `kept` 切片分配；判断 `len(kept)==0` 用计数。
- 逐参数格式判断 `strings.SplitN(fields[i+1], ":", 2)[0]` 改为对 field 子串做前缀判断：`fieldBeforeColon(f)` = 取 `:` 之前部分（切片），比较 `"2"`/`"5"`；直接 `hasPrefixUpToColon(f, "2")`。
- 对照测试覆盖：`""`、`"1"`、`"0"`、`"48;5;236"`、`"48;2;1;2;3"`、`"49"`、`"38;5;75"`、`"38;2;0;0;0;1"`、`"58;2;1;2;3"`、`"1;48;5;9;22"`、含空段 `";;"`、非法参数字符、`48;next`、`1:2` 等。

## Risks / Trade-offs

- [等价性] 需严格对应原索引跳过逻辑（尤其 48/38/58 的 end/i 推进与末尾截断）；对照测试以旧参考实现逐项断言。
