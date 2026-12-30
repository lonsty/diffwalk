# Proposal: comment CLI 支持 --text 正文过滤

## Why

评论 CLI 已能按状态（`--status`）、路径（`--path`）与根作者（`--author`）过滤，但 agent/评审者在长线程里常需要按**讨论内容**定位评论——例如“所有提到 TODO / rename / retry 的评论”（GitHub 评论搜索 `in:comments`、GitLab 讨论搜索、Gerrit 评论查询都提供按文本搜索）。目前只能拿到整份 `list` 或 `export` 自己 grep，且 `summary` 的计数、`resolve --all` 的批量目标无法按内容收窄。

补一个与既有过滤正交的 `--text SUBSTR` 过滤，沿用 `--path`/`--author` 的用法规则（可重复、每个 flag 一个完整值原样保留，因此文本里的逗号与首尾空格有意义），对评论线程的**全部消息正文**（根消息与回复）做大小写不敏感的子串匹配，任意一个 `--text` 命中即保留（与同一 flag 多次出现一致）。

## What Changes

- `list` / `export` / `summary` 新增 `--text SUBSTR`（可重复，OR 匹配；与 `--status`/`--path`/`--author` 之间为 AND）。
- `resolve --all` / `reopen --all` 同样接受 `--text` 收窄批量目标；显式 ID 模式拒绝 `--text only applies with --all`（退出码 2），与 `--path`/`--author` 一致。
- 空值（`--text=`、`--text "  "` 或全空白）退出码 2 `--text needs a value`；过滤后空结果不显示 stored-scopes 提示。
- `commentUsage` 与 README `Comment CLI` 段补充 `--text`；delta spec 在归档时同步进 `openspec/specs/comment-cli/spec.md`。
- 测试 `TestCommentCLITextFilter` 覆盖：匹配根消息与回复、大小写不敏感、多个 `--text` OR、与 `--status`/`--path`/`--author` 组合、`--count`/`--json`/`summary` 一致、`resolve --all --text` 只影响匹配评论且显式 ID 拒绝。

## Assumptions

- 匹配对象是 `Messages` 中每条消息的正文（根消息与全部回复）；作者名、quote、路径不参与 `--text`（作者用 `--author`，路径用 `--path`）。
- 子串匹配区分空值：空串不是合法过滤器（与 `--path`/`--author` 一致），不提供“匹配全部”。
