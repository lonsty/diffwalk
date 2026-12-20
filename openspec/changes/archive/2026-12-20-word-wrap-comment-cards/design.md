# Design

## Context

`internal/ui/comment_card.go` 的 `wrapCommentLines` 是卡片正文、引用块、preview/outdated 卡共用的换行器。编辑器已有 `wrapEditorRows`（按最后一个空格断行，长词硬断）可参考，但其返回 rune 范围供光标使用，不适合直接复用。

## Goals / Non-Goals

**Goals:**
- 卡片文本在词边界换行，不切断英文单词（除非单词本身超过整行宽度）。

**Non-Goals:**
- 不改动编辑器换行与光标逻辑；不引入新的换行库。

## Decisions

- 重写 `wrapCommentLines`：逐字扫描（rune + `isWide` 宽度），记录当前行最后一个空格位置；当加入下一字符会超出宽度且当前行非空时，若存在空格则在该空格后断行（下一行从空格后字符开始，跳过紧邻空格），否则在当前处硬断；保留原有空行与 `< width` 行为；宽度下限 4 与末尾空文本返回 `[""]` 不变。
- 不改变 `commentCardRows` 与 `commentCardBodyRows` 的行数计算（同一函数结果）。

## Risks / Trade-offs

- [断行位置变化影响若干卡片测试的字符串断言] → 运行全量 UI 测试并调整受影响断言（若有）。
