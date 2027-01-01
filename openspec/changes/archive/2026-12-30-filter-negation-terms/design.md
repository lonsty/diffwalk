# Design

## 决策

- `internal/ui/filter_highlight.go`：
  - `queryTerms(q)` 保持返回全部词（含 `!x`，但用于突出/搜索时需分离）——改为新增
    `isExcludeTerm(t)`（`strings.HasPrefix(t, "!") && len(t) > 1`）与
    `splitQueryTerms(q) (include, exclude []string)`：遍历去重后的词，`isExcludeTerm`
    的入 exclude（去掉 `!` 前缀后 lower，可能重复则去重），其余入 include。
  - `matchesQueryTerms(text, terms)`：遍历 terms；排除词要求 `!strings.Contains`，
    包含词要求 `strings.Contains`。调用方传入 `queryTerms(q)` 即自动获得排除语义。
  - `queryMatchSpans(s, q)`：只对 include 词计算高亮区间（排除词不突出）。
  - diff 搜索 `diffSearchTerms(q)` → 改为返回 (include, exclude [][]rune)，`lineSearchSpans`
    与 `refreshSearch` 的循环：先检查所有 exclude 都不出现（出现则跳过该行），再按 include
    全出现算 spans；整文件回退 `updateFileSearchHits` 用 `matchesQueryTerms` 自动生效。
  - comments overview 的 `commentRowMatchesTerms(row, terms)` / `helpMatchTerms` /
    repo picker / claude picker：它们手写循环遍历 terms，需改用 `matchesQueryTerms`
    风格或处理 exclude：
    - `commentRowMatchesTerms`：拆成对每个 term 的 hit 检查；exclude 词 hit 即 false，
      include 词 !hit 即 false。
    - `helpMatchTerms(terms, fields...)`：同上。
    - repo picker `repoMatches`：同上（对 rel/name）。
    - claude picker：`matchesQueryTerms(strings.ToLower(label), terms)` 已自动支持。
  - `helpMatch` 等经 `queryTerms` 的调用自然继承。
- 注意：`queryTerms` 返回的 `!term` 保持带 `!` 以便匹配器识别；`matchesQueryTerms`
  内部按 `isExcludeTerm` 分流并剥离前缀比较。
- 测试：`internal/ui/filter_negation_test.go`（各页面 matcher 的直接单测 + tree/diff/
  comments 过滤行为、高亮不含排除词、空 `!` 当普通词、`foo!bar` 普通词）。
- 文档：README 各过滤说明处补一句 `!term excludes`；TUI help 键位描述更新需同步
  TestReadmeKeymapUpToDate（keymap.go Long 文本）。
