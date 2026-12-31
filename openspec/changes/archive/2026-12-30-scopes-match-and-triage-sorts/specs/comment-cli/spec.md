# Spec Delta

## ADDED Requirements

### Requirement: comment review --sort 新增 low/reviewed/unreviewed/comments

`diffwalk comment review --sort KEY` SHALL 额外接受 `low`（low-attention 文件在前）、`reviewed`（已审阅文件在前）、`unreviewed`（未审阅文件在前）与 `comments`（open+resolved+outdated 评论数降序）；所有键平手按路径升序，`--reverse` 翻转最终顺序（含平手），并 MUST 同时作用于文本文件行、`--json` 的 `files` 数组、`--jsonl` 文件行与 `--markdown` 的 `## Files` 清单。未知 `--sort` 值 MUST 以退出码 2 失败并列出全部可用键。

#### Scenario: 按评论数与审阅状态排序
- **WHEN** 当前范围有已审阅且评论多的文件与未审阅无评论文件，用户分别运行 `diffwalk comment review --sort comments` 与 `--sort unreviewed`
- **THEN** 前者把评论最多的文件排第一（并列按路径），后者把未审阅文件排第一；`--json` 与文本顺序一致

#### Scenario: 按 low 排序
- **WHEN** 当前范围含 low-attention 文件，用户运行 `diffwalk comment review --sort low`
- **THEN** low-attention 文件排在前面，并列按路径；`--reverse` 后顺序完全反转

#### Scenario: 未知排序值列出新键
- **WHEN** 用户运行 `diffwalk comment review --sort bogus`
- **THEN** 退出码 2，stderr 列出 path, size, added, deleted, status, low, reviewed, unreviewed, comments

### Requirement: comment list --sort replies

`diffwalk comment list --sort replies` SHALL 按线程消息数（根消息加全部回复）降序排序，并列回退默认 path/line/created/id 顺序；排序 MUST 同时作用于文本、`--json`、`--jsonl` 与 `--count` 的既有输出语义（`--count` 仍只输出数量）；`--reverse` 翻转最终顺序；未知 `--sort` 值 MUST 以退出码 2 失败并列出含 replies 的可用键。

#### Scenario: 按消息数降序
- **WHEN** 当前范围一条线程有 3 条消息、另一条有 1 条消息，用户运行 `diffwalk comment list --sort replies`
- **THEN** 3 条消息的线程排第一，`--json` 顺序相同；加 `--reverse` 后单消息线程排第一

#### Scenario: 未知排序值包含 replies
- **WHEN** 用户运行 `diffwalk comment list --sort bogus`
- **THEN** 退出码 2，stderr 可用值列表含 replies

### Requirement: comment sessions 含空白目录的引号输出

`diffwalk comment sessions` 文本模式在会话工作目录（经 `~` 缩写后）含空格或制表符时 MUST 以双引号包裹该目录字段（`strconv.Quote` 语义），其余字段与 `(not sendable)` 标注不变；`--json` 输出 MUST 不变（`cwd` 仍为原始路径）。

#### Scenario: 含空格目录加引号
- **WHEN** 运行中会话的工作目录为 `/work/my repo`，用户运行 `diffwalk comment sessions`
- **THEN** 文本行中的目录字段输出为 `"/work/my repo"` 形式，`--json` 的 `cwd` 仍为 `/work/my repo`
