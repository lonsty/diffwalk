# Proposal: comment add 子命令从命令行新建行内评论

## Why

`diffwalk comment` 已有只读查询（list/export/scopes/summary/show）与对既有评论的写操作（reply/edit/resolve/reopen/delete），但无法**新建**评论线程。实际工作流里，agent 在自动评审或修复过程中常需要就某一行主动开新线程（例如：“这个新函数缺少错误处理”、“这里的重命名会破坏调用方”），目前只能由人在 TUI 里按 `i` 输入；这阻碍了“agent 作为评审者”的完整回路，也与成熟评审工具（GitHub CLI `gh pr review --comment` / REST review comment API、GitLab discussions API、Gerrit inline comments）提供的“按文件+行新建行内评论”能力不对齐。

TUI 的行内评论模型与锚点规则已经稳定（`Old`/`New`/`Quote`/`Blob`、`anchorKey`、outdated 推导、同锚点唯一 active 评论），因此 CLI 新建评论可以复用同一套存储与领域规则，让 agent 与人在同一份 SQLite 数据上协作。

## What Changes

- 新增 `diffwalk comment add` 子命令：
  ```
  diffwalk comment add --path PATH (--new N | --old N) --as NAME --message TEXT|- [--json] [--base REF] [--head REF] [--compare MODE]
  ```
  - 从当前工作树推导范围（与 list/export/summary/show 相同），按推导出的比较范围读取目标文件原始 unified diff，校验 `--path` 在变更集内且指定侧的行号出现在 diff 行中；
  - 从 raw diff 行提取完整行文本作为 `Quote`（与 TUI `parseRawDiffLineTexts` 的规则一致：去掉前缀与末尾 `\r`，保留 tabs 与行尾空格）；上下文行同时记录该行的 old 与 new（与 TUI 锚点一致），新增行仅 new、删除行仅 old；
  - 通过 `repo.Fingerprints` 批量获取锚定侧 blob hash 作为 `Blob`；
  - 同一锚点已有评论（active 或 outdated）时拒绝，退出码 1，并提示既有评论 id（active 提示用 `reply`，outdated 提示先处理 outdated 评论）；
  - 经 `store.CreateComment` 写入（author/source 为 `--as` 与 `claude`，与 reply/resolve 一致；`--message -` 读取 stdin；空消息退出码 2）；
  - 文本输出 `added <id> (<path> new:N, open)`（old 侧为 `old:N`）；`--json` 输出与 `show --json` 相同的单个评论对象；
  - 显式 `--scope` 无法确定 refs 与变更集，拒绝并提示去掉 `--scope` 或改用 `--base/--head`（退出码 1）；
  - 参数校验（缺 path/new/old、new 与 old 同时出现、非正整数行号、未知参数、位置参数、空消息、缺 `--as`）均退出码 2，且不修改数据库。
- `commentUsage`、README `Comment CLI` 段补充 `add` 用法与语义说明。
- `openspec/specs/comment-cli/spec.md` 新增 `comment add 子命令新建行内评论` 需求；`comment-domain` 不变（复用既有锚点/outdated 规则）。

## Assumptions

- 新建评论的行必须位于当前范围 raw unified diff 的行里（含 3 行上下文与被修改行），这样 TUI diff 页一定能显示该评论；文件不在变更集或行不在 diff 内时拒绝，避免 TUI 中“不可见但 active”的孤儿评论。
- 同一锚点至多一条评论，与 TUI 行为一致（TUI 对同一行再次评论走编辑/回复，reattach 也拒绝已有评论的锚点）。
- 不新增 edit/delete 等其它命令；已有 `reply`/`edit`/`resolve`/`delete` 覆盖后续操作。
