# Proposal

## Why

diffwalk 的评论只按「文件路径 + 创建时行号」存储，行号指向 worktree/目标侧文件在创建评论那一刻的位置。当 agent 根据评论修改代码后，行内容被改写、删除或行号发生偏移，旧锚点仍留在原行号上：评论要么错挂到别的代码行，要么在 diff 中消失却仍被 `y` / `Y` 全量导出、发送给下一轮 agent，形成“已修复的评论反复发送、看不见的评论继续被发送”的循环。开源工具（如 GitHub）也不判断语义上是否修复，而是保留原位置、检测当前内容是否仍匹配，不匹配就标为 outdated，由人确认或重新定位。

## What Changes

- 评论新增**稳定评论 ID**（`c1`、`c2`…）并保存评论时的**完整代码行原文**（不再依赖 delta 折行/截断后的引用文本）；评论存储改为按 ID 组织，旧评论区段不做迁移、可直接丢弃。
- 加载/刷新时按当前目标侧文件内容核对评论：锚点行内容仍与原文一致且文件仍在当前比较范围中为 **active**；内容被改写、行被删除、文件不再参与比较或目标文件缺失为 **outdated**。不做模糊匹配和自动重定位。
- outdated 评论不再作为普通卡片挂到代码行上，但仍计入文件/页脚统计：树页文件行显示 `!N` 警告（未解决 outdated 数量），diff 页页脚显示 `K outdated`，重新加载产生 outdated 时给出状态栏提示。
- diff 页新增 `m` 进入**重新挂载模式**：逐条（当前文件最早创建的未解决 outdated 评论）移动到目标可评论行按 `Enter` 重新挂载，更新锚点与原文并恢复 active；目标行已有其他评论时拒绝；`Esc` 取消且不改变状态。diff 页新增 `r` 重新加载当前文件并重新核对评论状态。
- 导出与发送只包含 **active 且未解决** 的评论；outdated 默认跳过并在提示中说明；导出文本的评论标题携带稳定 ID（如 `### [c1] new:42`），为后续 diffwalk CLI 更新/回复评论状态预留接口（本次不实现 CLI）。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `review-comments`: 评论保存稳定 ID 与完整行原文、active/outdated 状态判定、outdated 人工重新挂载流程、导出/发送只包含 active 未解决评论并在导出标题中携带评论 ID。
- `terminal-ui`: 文件树与 diff 页的 outdated 计数提示、diff 页 `m` 重新挂载模式与 `r` 刷新当前文件、帮助与键位提示更新。

## Impact

- 代码：`internal/ui/comment.go`（Comment 增加 ID/完整原文/派生状态；按 ID 存取；重新挂载；导出过滤与格式）、`internal/ui/comment_meta.go`（原始 diff 解析完整行原文）、`internal/ui/store.go`（按 ID 保存评论、持久化 nextCommentID、丢弃旧格式评论区段）、`internal/ui/diff.go`（outdated 不渲染卡片、`m` 重新挂载模式、`r` 刷新当前文件）、`internal/ui/model.go`（reload 后核对评论状态、状态提示、模式状态）、`internal/ui/claude_sessions.go`（发送只取 active 未解决）、`internal/ui/pagespec.go` / `internal/ui/tree.go`（树页 `!N`、diff 页页脚与提示）、`internal/ui/help.go`、`internal/git/git.go`（按 ref/工作区读取文件行内容）、对应测试与 `README.md`。
- 持久化：仍使用 `.git/diffwalk/state.json`，评论区段结构变化且不兼容旧数据（旧评论直接丢弃）；SQLite 存储留待后续，不在本次范围。
- 兼容性：后续 CLI 仅约定评论 ID 与导出标题格式，本次不新增命令、不改变审阅标记与范围隔离语义。
