# Design

## Context

`diffPage.Tail` 在 `m.searchMode || m.searchQuery != ""` 时追加 ` /<query>  i/n`；无匹配时 `matchDisplay` 返回 0，显示 `0/0`。

## Goals / Non-Goals

- 目标：无匹配时给出人类可读的提示，且不覆盖页脚键位提示。
- 非目标：不改搜索匹配逻辑与高亮。

## Decisions

- 在 `diffPage.Tail` 中：查询非空且 `len(m.searchHits)==0` 时输出 ` /<query> no match `，否则维持 `/<query> i/n`。输入态与保留态都走同一分支。
- 状态栏不上临时提示。

## Risks / Trade-offs

- 现有测试断言 `0/0`（`TestSearchNoMatch` 等）需更新为新文案。
