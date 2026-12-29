# Proposal: 低关注忽略规则匹配预编译并短路

## Why

`IgnoreRules.Match`（`internal/diff/ignore.go`）对每个待判定路径（`ListChanged` 回调每个文件、`rebuild` 每文件）从最后一条规则向前逐条 `rule.matches(segs)`：非锚定规则对每个路径段起点调用递归 `matchSegs`，每段每次都走 `path.Match`（带括号/星号/转义解析的通用 glob 实现），即使绝大多数规则是纯字面量或仅含 `*` 前缀/后缀（如默认规则 `*.sum`、`*_test.go`、`go.sum`）。文件数大时 O(文件数 × 规则数 × 段数 × path.Match)。成熟 gitignore 实现（如 git 自身的 wildmatch 预解析/Go 的 ignore 库 go-gitignore）在解析规则时预编译模式或对字面量做精确匹配短路。

## What Changes

- 解析规则时为每段模式识别“可静态匹配”的简单形态（纯字面量、仅前/后缀通配 `*xxx`、`xxx*`、`*xxx*`，不含 `?`/`[`/`]`/`\`），匹配时用字符串比较替代 `path.Match`；其余模式仍走 `path.Match`。
- `matchSegs` 保持递归 `**` 语义不变；`Match` 结果与旧实现完全一致。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `git-change-list`: 低关注忽略规则对常见字面量/前后缀通配模式用预编译快速匹配，匹配结果不变且减少每文件 glob 解析开销。
