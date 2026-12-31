# Design: comment add --dry-run 预览

## 决策

- 与 `move --dry-run` 一致：`dryRun` 时用 `openRepoDBReadOnly()`，校验路径（`anchorToken`/`requireActor`/`rejectExplicitScope`/`resolveLineTarget`/`anchorConflict`）完全复用真实写入路径。
- 单条文本：`would add (<path> <loc>, open)`，`loc` 用 `comment.LocationShort` 对目标锚点（old/new）渲染；真实输出保持 `added <id> (<path> <loc>, open)`，预览无 id。
- `--json` 预览：构造 `comment.Comment{Path, Old, New, Quote, Messages:[{Seq:1, Author:actor.Name, Body:body}]}` 传给 `toCLIComment(cm, spec.key, false, false)`；不填 ID，`outdated=false`/`outdatedUnknown=false`（该评论尚未持久化）。
- 批量：逐行 `resolveBatchLineTarget` + `anchorConflict`，全部通过后不再调用 `CreateComment`；文本按输入顺序输出 `would add (...)`, JSON 输出数组。
- 校验失败（unknown/missing path、line、conflict、duplicate anchor）沿用真实路径的退出码与错误文案。

## 取舍

- 不在预览中派生 `outdatedMap`：新评论无持久化状态，`false/false` 与 `add --json` 对新建评论的语义一致。
