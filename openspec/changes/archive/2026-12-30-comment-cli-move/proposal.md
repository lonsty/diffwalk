# Proposal: comment move 子命令重新锚定评论

## Why

`diffwalk comment` 已支持新建（`add`）、回复、编辑、解决/重开与删除，但评论一旦因文件修改变成 outdated 或锚定到错误位置，CLI 无法像 TUI 的 outdated 模式（`m` → 选行 → Enter attach）那样把它重新挂载到新行；agent 只能删除后重建，丢失线程与消息历史。成熟评审工具（Gerrit `move`、GitHub review comment 的重新定位/编辑行号）都允许把既有线程移到另一行并保留 id、对话与解决状态。

TUI 的 `UpdateAnchor` 与锚点校验（同锚点至多一条 active 评论、reattach 需刷新 quote 与 blob）已存在，CLI 可直接复用同一套规则与 raw diff 行解析（`add` 引入的 `parseUnifiedDiffAnchors`）。

## What Changes

- 新增 `diffwalk comment move <id> --path PATH (--new N | --old N) --as NAME [--json] [--base REF] [--head REF] [--compare MODE]`：
  - 范围由工作树推导（`--scope` 不支持，退出码 1），`--path` 必须在变更集内，行号必须在 raw unified diff 中（与 `add` 完全相同的行匹配规则：上下文行双锚点、新增行仅 new、删除行仅 old），`Quote` 与 `Blob` 取自目标行，保留评论 id、全部消息与 resolved 状态；
  - 目标锚点（同 path 的 `AnchorKey`）已被其它评论占据时以退出码 1 拒绝并点名既有 id；用自己的锚点 move 到原处是幂等的（允许，更新 quote/blob）；
  - resolved 评论同样允许 move（TUI reattach 拒绝 resolved outdated，但 CLI 明确重定位已解决线程是有意操作——**assumption**：拒绝 resolved？不，允许，因为解决状态与位置无关；仅 active/outdated 的锚点冲突校验按 TUI 规则检查）；
  - `--as` 必填（与其它写命令一致），用于审计/更新 scope 活动时间；空值/缺参数/未知标志/位置参数错误退出码 2，缺失 id 退出码 1；
  - 文本输出 `moved <id> (<path> new N)`，`--json` 输出与 `show --json` 相同的单个评论对象（outdated=false）。
- 抽出 `resolveLineAnchor` 复用 `add`/`move` 的路径/行号/blob 逻辑；`commentUsage`、README 与 `openspec/specs/comment-cli/spec.md` 增补 `move`。
