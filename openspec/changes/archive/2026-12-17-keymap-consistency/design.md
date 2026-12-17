# Design

## Context

`pageSpec` 框架（`internal/ui/pagespec.go`）按页声明 Title/Right/Quick/Hint/Tail/Status/View/Keys/Hover/Mouse，`model.handleKey`（`internal/ui/model.go`）统一处理 ctrl+c、帮助、header 输入态与临时状态，再分发到当前页 `Keys`。当前与键位一致性相关的实现：

- `diff.go updateDiff`：`case "n", "J"` 在有 `searchQuery` 且有 `searchHits` 时调 `jumpMatch(1)`，否则调 `gotoAdjacentFile(1)`；`case "N", "K"` 同理反向。`n/N` 因此同时承担搜索匹配与文件切换。
- `diff.go updateDiff` `case "d"` 直接 `deleteCommentAtCursor()` 并提示 `comment deleted`。
- `tree.go updateTree` `case "i"` 直接 `generateIgnoreConfig()`。
- `model.handleKey` 在 `m.hdr != headerIdle` 时走 `handleHeaderKey`；`resetTransient()` 仅清理 header 模式，并在打开帮助、切换页面、打开编辑器等路径调用。
- 文案在多处重复：`help.go helpLines()`、`cmd/diffwalk/main.go` keys 段、`README.md` Keys 表、`tree.go` 空树提示。

## Goals / Non-Goals

**Goals:**
- `n/N` 在 diff 页只做搜索匹配前后跳转（无搜索/无匹配时 no-op），文件切换由 `J/K` 唯一承担。
- `d`（删除评论）与 `i`（生成忽略配置）在真正执行前需要第二次按键确认；取消显示反馈；无目标时（`d` 所在行无评论）不进入确认态。
- 帮助、`--help`、README、页脚提示与实际键位一致；框架高度、header/footer 结构不变。

**Non-Goals:**
- 不改 `y`/`Y`、不改 ref picker/repo/claude/help 键位。
- 不引入弹窗、菜单、命令面板或新的布局行。
- 不改变已有配置文件不覆盖、错误提示语义。

## Decisions

### D1：`n/N` 语义收紧

- `updateDiff` 中 `case "n"`：仅当 `len(m.searchQuery) > 0 && len(m.searchHits) > 0` 时 `jumpMatch(1)`；否则 `return m, nil`。`case "N"` 同理 `jumpMatch(-1)`。
- `case "J"` / `case "K"`：恒调用 `gotoAdjacentFile(±1)`（去掉原先与搜索的耦合）。
- 搜索模式中输入 `n` 仍被 `Keys` 开头的 printable 分支吞掉进入 `searchQuery`（不变）。
- 匹配场景：`UI 测试 TestSearchNavigationAndExit` 已存在，补充无搜索时 `n/N` 不改变 `diffPath`、`J/K` 仍切文件的断言。

### D2：统一确认态

- model 增加字段：`pendingConfirm confirmKind`（`confirmNone` = 0，`confirmDeleteComment`，`confirmIgnoreConfig`）。确认态是单个待确认动作，不叠加，任何新的确认请求替换旧的。
- `handleKey` 在 `setNotice("")` 与 ctrl+c 之后、帮助/header 输入态之前检查确认态：
  ```go
  if m.pendingConfirm != confirmNone {
      armed := m.pendingConfirm
      m.pendingConfirm = confirmNone
      if k == "ctrl+c" {
          return m, tea.Quit
      }
      if k != armed.confirmKey() {
          m.setNotice(armed.cancelNotice()) // "delete cancelled" / "ignore generation cancelled"
          return m, nil                     // the cancel key is consumed
      }
      switch armed {
      case confirmDeleteComment:
          // deleteCommentAtCursor + rebuild + notice "comment deleted"
      case confirmIgnoreConfig:
          m.generateIgnoreConfig()
      }
      return m, nil
  }
  ```
  - 页面处理函数只负责“进入确认态”（`diff.go case "d"` 在无评论时仍提示 `no comment on this line`，有评论时只设 `pendingConfirm`；`tree.go case "i"` 只设 `pendingConfirm`），真正的执行统一在 `handleKey` 的确认分支，避免两份实现。
  - `?` 在确认态下也走取消分支（提示取消、不打开帮助）。页面切换、header 输入态、编辑器打开与鼠标按下等调用 `resetTransient()` 的地方同时把 `pendingConfirm` 清零。
  - 确认态的取消键（除 `ctrl+c` 外的任意非确认键）被消费，只清确认态并提示取消，不再按普通键位继续分发；这样一次按键只做一件事，不会同时取消并触发导航/退出等意外动作。
    - 例外：`ctrl+c` 仍在最前退出程序。
  - 批量多字符按键（快按重复合并或粘贴）：`dispatchKey` 重放 rune 时，一旦某个 rune 进入了确认态就停止重放剩余字符，保证“确认”必须来自独立的一次按键（`dd`/`ii` 一次事件不能直接确认）。
  - `statusBarText()` 优先级：确认提示 → 页面 Status（错误/加载）→ notice → hint；确认提示置顶，页面有持久错误（如 ignore config 不可读）时也不遮住确认提示。
- 触发：`diff.go case "d"`：若 `!m.hasCommentAtCursor()` 保持 `m.setNotice("no comment on this line")`；否则设置 `m.pendingConfirm = confirmDeleteComment` 并 `m.setNotice("delete comment? d confirm · any other key cancel")`。第二次 `d` 命中确认 → 调 `deleteCommentAtCursor()`、`rebuildDiffDisplay`、`ensureDiffCursorVisible`、`setNotice("comment deleted")`。
  - 确认键集合只有 `d`；`i` 只有 `i`。
- `tree.go case "i"`：若无 `pendingConfirm` → 置 `confirmIgnoreConfig` + 确认提示；第二次 `i` → `generateIgnoreConfig()`。结果提示沿用现有 `generateIgnoreConfig` 的 `setNotice`（written / already exist / could not write / cannot locate）。
- `resetTransient()` 增加清零 `pendingConfirm`；`showHelp`、`openPicker`、`openDiff`、`openCommentEditor`、页面切换（closeDiff、打开 claude picker）等均经该函数或在切换处清零。实现时核对所有 `resetTransient` 调用点。
- 确认态提示显示：`setNotice` 已让 status 栏优先显示 notice，因此确认提示自动在状态栏呈现并带 3 秒过期——但 3 秒过期会清掉确认提示而确认态仍在。为避免状态不一致：让确认提示不依赖 notice 计时（或在 `noticeExpiredMsg` 时若 `pendingConfirm != none` 保留提示，或简单的做法：把确认提示作为 `Status` 之外由 `pendingConfirm` 推导的 status 文本，在 `statusBarText()` 确认态优先返回提示）。**选择**：`statusBarText()` 在 `pendingConfirm != confirmNone` 时返回对应确认提示（Body/Dim），不依赖 notice；取消/完成时清 `pendingConfirm` 并 `setNotice` 结果或取消提示（取消提示作为普通 3 秒 notice）。这样确认提示不会因计时消失，也符合 "状态栏上下文提示" 的框架优先级。


### D3：文案同步

- `help.go`：`row("n N", "next / previous search match")`；`row("J K", "next / previous file")` 保留；`row("d", "delete the comment under the cursor (press twice to confirm)")`；`row("i", "generate default ignore config (press twice to confirm)")`；`tree.go` 空树提示 `i generate default ignore config` 文案可保留或加确认说明。
- `cmd/diffwalk/main.go` keys 段：`n/N  next/prev search match`，`J/K  next/previous file`，`d    delete comment (press twice)`，`i    generate default ignore config (press twice)`。
- `README.md` 键位表与相关段落同步 `n`/`N`、`d`、`i` 说明。
- `pagespec.go` diff/tree `Hint` 空闲提示不含确认键（`d`/`i` 非主按键），无需更改；`statusBarText` 承担确认提示，`Hint` 不需分支。若测试需要，确认提示文本集中在 `confirmKind` 上。

## Risks / Trade-offs

- [取消键消费按键可能让用户多按一次] → 确认提示明确写 `any other key cancel`，取消可预测；`d`/`i` 本就低频，可接受。
- [确认提示放在 statusBarText 而非 notice] → 不参与 3 秒过期，需要确保所有出口清 `pendingConfirm`（帮助、页面切换、编辑器、鼠标点击）。鼠标点击/滚轮也应清零确认态：在 `updateHover`/鼠标按键入口（`model.Update` 的 mouse 分支）先清。核对 `handleMouse` 路径统一在 `resetTransient` 覆盖不了的地方补清。
- [`n/N` 再也不能快速切文件] → `J/K` 是既有且文档化的切文件键（lazygit 风格），无功能损失。

## Migration Plan

无数据/接口迁移；按键语义变化直接生效。

## Open Questions

（无）
