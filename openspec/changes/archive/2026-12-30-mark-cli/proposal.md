# Proposal: 新增 diffwalk mark 子命令（list / add / remove / clear）

## Why

审阅标记（reviewed marks）目前只能靠 TUI 里逐文件按 `Space`/`V` 或打开文件时自动标记；脚本/agent 做批量评审（"把生成文件全部标为已读"、"列出未读文件"、"清空当前范围的标记"）只能逐文件打开 TUI 或用 SQL 直接改全局库。`comment` CLI 已有读写评论的完整命令组，审阅状态却缺少对应的只读/批量入口；mark 数据模型（fingerprint 双端校验、scope key、MR/range 身份）已经在 `internal/store` 与 `internal/ui` 中完备。

## What Changes

- `diffwalk mark list [--json] [--unreviewed] [--reviewed] [--low-attention] [--base REF] [--head REF] [--compare MODE] [--scope KEY]`：
  - 解析范围（与 `comment` CLI 同一 `deriveScope`/`--scope` 语义），加载当前变更文件（`repo.ListChangedOpts` 带 ignore 规则，与 TUI 一致）与当前已审阅集合（`db.LoadMarks` 按双端 fingerprint 校验，与 TUI 一致）；
  - 文本每行 `<reviewed|unreviewed>  <status-letter>  <path>  +A -D`（可选 `low` 标记），默认列出全部变更文件；`--reviewed`/`--unreviewed` 过滤；`--low-attention` 只看低关注文件；空结果文本 `no files` 退出码 0；`--json` 输出 `{scope, base, head, compare, total, reviewed, unreviewed, files:[{path, status, added, deleted, lowAttention, reviewed}]}`；
  - 只读：不修改数据库。
- `diffwalk mark add PATH... [--all] [--base REF] [--head REF] [--compare MODE] [--scope KEY] [--dry-run] [--json]` / `mark remove PATH... [--all] [--dry-run] [--json]`：
  - 需要 `--as NAME`？——审阅标记没有作者字段，与 TUI 一致；不要求 `--as`；
  - 路径必须是当前范围的变更文件（不存在于变更列表退出码 2 并点名）；`--all` 表示全部变更文件（add 标全部为已读，remove 清空全部标记）；路径与 `--all` 互斥；缺少目标退出码 2；
  - 写库走 `db.SaveMarks`：add 把选中路径写入 `reviewed`（带当前双端 fingerprint），remove 把选中路径放入 `removed`；其他路径标记不动（与 TUI 的增量语义一致）；`--dry-run` 只打印将变更的数量/路径，不写库；
  - 输出：文本每个路径一行 `<path> reviewed`/`<path> unreviewed`（dry-run 加 `would be `），`--json` 输出 `{action:"marked"|"unmarked", scope, paths, count, dryRun?}`；无匹配路径（过滤后为空）→ `no files` 退出码 0。
- `diffwalk mark clear [--base REF] [--head REF] [--compare MODE] [--scope KEY] [--dry-run] [--json]`：清空当前范围全部审阅标记（`SaveMarks` 传入全部 paths 到 removed）；与 `remove --all` 等价但语义更明确。
- `internal/ui/store.go` 的 `pathFingerprints` 逻辑下沉到 `internal/store`（`store.PathFingerprints(repo, baseCommit, head, paths)`）供 CLI 与 UI 共用，避免两处不一致；`internal/ui/store.go` 调用它。
- `cmd/diffwalk/main.go` 分派 `mark`；usageHead 补行；README 新增 `## Mark CLI` 小节。
- 测试 `cmd/diffwalk/mark_test.go`：list 文本/JSON/过滤/只读、add/remove/clear 的路径校验、`--all`、`--dry-run`、写入后 TUI 的 `LoadMarks` 等价读取（fingerprint 校验）、变更文件失效后标记自动失效（与 TUI 规则一致）、无变更/无标记空结果、参数错误。

## Assumptions

- 范围推导与 `comment` CLI 一致（`deriveScope`，`DIFFWALK_BASE`/`DIFFWALK_COMPARE` 作为默认，无 base 时用 `repo.AutoBase()`）。
- 标记的指纹采用与 TUI `pathFingerprints` 相同的 `base:head` 组合；add 时重新计算当前指纹，所以对改动过的文件重新标记会刷新指纹（与 TUI 保存时刷新被 toggle 路径指纹相同）。
- mark 命令写库不记录 actor（表结构无 author 列），也不改 scope 之外的任何范围。
