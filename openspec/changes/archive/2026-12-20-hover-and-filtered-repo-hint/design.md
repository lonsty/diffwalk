# Design

## Context

`handleReattachMouse`（`internal/ui/comment_outdated.go:637`）在函数最前调用 `m.rereadComments()`，之后才分支 `msg.Action == tea.MouseActionMotion`。`rereadComments` 经 `store.LoadComments` 读取 SQLite 并在有外部变更时替换 `m.comments`。

仓库选择页 `repoPickerPage.Hint`（`internal/ui/pagespec.go:513`）仅在 `rps.filterMode`（输入中）与空闲态之间切换；`rps.filtering()` 定义为 `strings.TrimSpace(p.filter) != ""`，过滤保留态不满足 `filterMode` 因而落到空闲提示。

## Goals / Non-Goals

- 目标：鼠标悬停只改高亮；过滤保留态页脚给出实际可用键位。
- 非目标：不改变 `repoFold`/`repoOpen` 在过滤态的行为（过滤视图固定展开，避免改变已验收的过滤语义）；不改变 outdated 模式的点击/滚轮逻辑。

## Decisions

- `handleReattachMouse`：把 `if msg.Action == tea.MouseActionMotion { ... }` 块整体移到 `rereadComments` 之前；motion 分支内仅使用 `m.pendingConfirm` 与 hoverRow，不依赖重读后的评论 map。
- `repoPickerPage.Hint`：在 `filterMode` 检查后增加 `if m.rps.filtering()` 分支，返回 `hintGroup(m.hintFor("repo-move"), m.hintFor("repo-open"), m.hintFor("repo-filter"), m.hintFor("filter-clear"), m.hintFor("repo-quit"))`。`filter-clear` 已有键帽 `esc clear`，与 `Esc` 清除保留过滤一致。
- 测试：outdated 模式下发送 motion 事件断言不调用 store（可用 `m.store` 置 nil 或不改变内存评论/调用计数方式——现有测试可用 store 注入困难；改为断言 motion 后 `m.comments` 未被替换，或使用一个记录调用次数的 store 包装？查看 `ReviewStore` 是否可注入。备选：直接用测试把 `m.comments` 设为与 store 不同的内存评论并断言 motion 不变。更直接：测试用 `m.store = nil` 时 motion 仍正常更新 hoverRow，且通过 `repo` 的 `OnCommand` 计数为 0 验证无 git 访问。`rereadComments` 使用 store not git，仍然可以验证 hoverRow 正常且 `loadedIDs` 等不变。简单测试：在 outdated 模式构造模型，设置 `m.store` 为可用 store 并写入一条不同的评论，随后发 motion，断言 `m.comments` 未吸收 store 的变更（即未调用 rereadComments）；按下事件则吸收。
- 仓库页 hint 测试：构造 filtered 保留态（`m.rps.filter = "proj1"`, `filterMode=false`, scanned）断言 `Hint` 含 `edit filter`/`clear`，不含 `fold`。

## Risks / Trade-offs

- 无显著风险；motion 分支移到前面不改变按下/滚轮路径的 `rereadComments` 调用。
