# Design

## lineInput

```go
// lineInput is the shared single-line text editor used by every page text
// input (tree filter, diff search, picker search, repo/Claude/help filters).
type lineInput struct {
    text   string
    cursor int // rune index in [0, runeLen(text)]
}

func (l lineInput) runes() []rune
func (l lineInput) set(s string) lineInput      // cursor = end
func (l *lineInput) insertRunes(rs []rune)      // insert at cursor, cursor += len(rs)
func (l *lineInput) insertString(s string)      // clean: runes only (strip control chars)
func (l *lineInput) backspace() bool            // false when no-op
func (l *lineInput) deleteForward() bool
func (l *lineInput) moveLeft/moveRight() bool
func (l *lineInput) moveHome/moveEnd()
func (l *lineInput) moveWordLeft/moveWordRight() // same word boundary rule as commentEditor.prevWordPos/nextWordPos
func (l *lineInput) deleteWordBackward() bool
func (l *lineInput) deleteToStart() bool
```
- 词边界规则复用 commentEditor 的 `prevWordPos`/`nextWordPos` 思路：跳过空白再跳过一个词（空白 = unicode.IsSpace；词 = 非空白 rune 连续段）。为保持包内单一实现，将 commentEditor 的纯计算边界逻辑抽出为包级函数 `prevWordBoundary(rs []rune, pos int) int`、`nextWordBoundary(rs []rune, pos int) int`，commentEditor 与 lineInput 共用（commentEditor 现有跨行行为不变：只调用相同平面计算时对其单行 rune 切片一致；若 commentEditor 的 prevWordPos 跨行，保留其多行包装，仅 lineInput 用新函数）。
- `textInputActive()` 增加 `cursor` 字段到各页面状态：`changeListState.cursor` 名称冲突——改用独立字段名 `filterCursor int`（tree）、`searchCursor`（searchState）、`picker.filterCursor`、`rps.filterCursor`、`claudePage.filterCursor`、`helpCursor`。
- 各 `apply*Key`：
  - 对打印 rune：插入到光标处并触发刷新。
  - `backspace`：`lineInput.backspace()` 若变化则刷新。
  - 新增编辑键表 `editLineInput(m model, k string) (model, changed bool, handled bool)` 统一处理：left/ctrl+b/right/ctrl+f/home/ctrl+a/end/ctrl+e/ctrl+left/alt+b/ctrl+right/alt+f/delete/ctrl+d/ctrl+w/alt+backspace/ctrl+u。各页 apply* 先查该表，处理且变化则调用本页刷新函数。
- 进入输入态：
  - treeStartFilter：keep existing filter，cursor 置末尾（existing behavior pressing / appends? existing code keeps filter and typing appends at end; set cursor=end）。
  - diffSearch start：query "" cursor 0。
  - pickerSearch：filter "" cursor 0。
  - repoStartFilter、claudeStartFilter、help search：cursor = end。
- 刷新函数不变：tree `m.filter = l.text; m.rebuild()`；diff `m.searchQuery = l.text; m.refreshSearch(true)`；repo `m.rps.filter = ...; m.rps.refreshRows()` 且 cursor 重新 clamp/0 现有逻辑保持；claude clamp；help off=0；picker `p.filter`, bcursor/boffset=0, loadCommits。
- 键位文档：keymap 新增说明条目 `{ID: "input-edit", HelpSec: secRepoStat? ...}`——放到 help 的 navigation section：`{ID: "input-edit", HelpSec: secNav, ReadmeSec: rmNav, Keys: "← → home end", ReadmeKeys: "`←` `→` / `Home` `End` / `Ctrl+A` `Ctrl+E`", Long: "while typing in a filter or search box: move inside the text, Backspace/Delete remove a character, Ctrl+W/Alt+Backspace delete the previous word, Ctrl+U clears to the line start, Esc clears the query, Enter keeps it", Usage: true}`。注意 TestKeymapCopyConsistent 要求 help 包含 e.Keys 字符串；Usage 条目出现在 --help，`← → home end` 宽 13 不影响 helpKeyWidth（其他行 15+）。ReadmeSec rmNav 属于 Navigation 表。
- 空状态与徽标：无变化。

## 测试

`text_input_edit_test.go`：
- 树过滤输入 "alpha/beta"，Left 3 次，插入 "X" → "alpXha/beta"，过滤仍生效；Ctrl+A 行首插入；Ctrl+E 末尾；Home/End；Ctrl+W 删除前词；Alt+Backspace 同上；Delete 删后字符；Ctrl+D；Ctrl+U 清空文本但保持输入态且 rows 恢复；Esc 退出并清空；Enter 保留。
- diff 搜索输入 "abc" 后 Home 插入 "x"，searchHits 更新；Delete 删首字符刷新 hits。
- repo 过滤、Claude 过滤各做一次行中插入与词删除。
- help 搜索输入 "undo" 后 Home 插入 "z" 查询 "zundo" 无匹配；Backspace 删行首字符后匹配恢复。
- picker 分支过滤：类型 "feat" 后 Ctrl+W 清空；Home 插入 "x" 后 loadCommits 触发（cmd 非 nil）。
- keymap：help/usage/README 含新说明行；README 经 UPDATE_README=1 再生。
