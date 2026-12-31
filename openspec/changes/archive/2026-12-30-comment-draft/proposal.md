# Proposal: 新增 diffwalk comment review 复核面板子命令，并增强 mark list（--stale / --scope）

## Why

`diffwalk comment` 已有完整的评论读写子命令，`diffwalk mark` 已有审阅标记读写子命令，但"复核当前工作树"仍要分别调用两个命令族：看评论状态跑 `comment summary`/`list`，看哪些文件还没读跑 `mark list`，二者过滤语法相同却各算各的，脚本很难一次拿到"每个变更文件的评论 + 已读"联合视图。此外 `mark list` 看不到已存的失效标记（文件又被改回或离开变更列表），用户无法先盘点 `mark clear` 会删掉什么；`mark list` 也拒绝 `--scope`，无法查看历史范围里存了什么标记。

## What Changes

- 新子命令 `diffwalk comment review [--json] [--status open|resolved|outdated]... [--path PATH]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME] [--base REF] [--head REF] [--compare MODE]`：
  - 从工作树推导当前范围（与 `list`/`summary`/`mark` 相同的 compare 模式、base 自动检测与忽略规则），一次输出复核面板：范围头、评论计数（total/open/resolved/outdated）、审阅计数（files/reviewed/unreviewed/lowAttention）以及每个变更文件一行（reviewed 状态、git status、路径、该文件过滤后的评论计数）；
  - 过滤参数（`--status/--path/--author/--text/--since/--until`）作用于评论计数与每文件评论计数；文件行始终列出全部变更文件；无变更文件时文本输出 `no files`；
  - `--scope` 以退出码 2 拒绝（需要从工作树推导变更文件与 outdated 状态）；
  - 文本输出：范围头 4 行（`scope   : <key> (<mr|range>)`、`base    : <label>`、`head    : <label>`、`compare : <two-dot|three-dot>`）、评论汇总行 `comments: <total> (open O, resolved R, outdated X)`、审阅汇总行 `marks   : <files> files · <reviewed> reviewed · <unreviewed> unreviewed · <low> low`，随后每个变更文件一行 `<reviewed|unreviewed>  <status>  <path>  comments: O open, R resolved, X outdated`（低关注文件行尾 `  low`），按路径升序；范围无变更文件时文件区输出 `no files`；
  - `--status` 需要 outdated 可知；`review` 均从工作树推导范围所以 outdated 恒可知，违反过滤值时退出码 2；未知 `--status` 栈退出码 2；
  - 只读：数据库不存在时视为空数据，不创建数据目录或数据库文件；不写任何行。
  - `--json` 输出一个对象：`scope/base/head/compare`、`comments`（total/open/resolved/outdated）、`marks`（files/reviewed/unreviewed/lowAttention）、`files`（每项 `path/status/reviewed/lowAttention/comments{open,resolved,outdated}`）。
- `diffwalk mark list` 增强：
  - `--stale`：列出当前范围存储中已失效的标记（fingerprint 不匹配或已不在变更列表），文本每行 `<path>  stale`，空结果 `no files`；`--json` 输出 `{scope,base,head,compare,total,stale:true,paths}`；`--stale` 与 `--reviewed/--unreviewed/--low-attention` 互斥（退出码 2）。
  - `--scope KEY`：`mark list` 接受显式范围 key，只读列出该范围已存标记的路径；文本每行 `<path>  stored`，空结果 `no files`；`--json` 输出 `{scope,stored:true,total,paths}`；`--scope` 与 `--stale`/`--reviewed/--unreviewed/--low-attention` 互斥（退出码 2）；`mark add/remove/clear` 仍拒绝 `--scope`（退出码 2）。
- README：`## Comment CLI` 增加 `review` 说明与用法行；`## Mark CLI` 更新 `--stale` / `--scope` 语义；`commentUsage` 增加 review 用法行。
- 测试：`cmd/diffwalk/comment_review_test.go`（文本/JSON/过滤/无变更/错误/只读不建库），`mark_test.go` 增 `--stale` 与 `--scope` 用例。

## Assumptions

- `review` 的审阅状态使用与 TUI/`mark` 相同的双端 fingerprint 校验；评论计数使用与 `summary` 相同的 open/resolved/outdated 三态定义。
- 所有只读路径在数据库不存在时返回空结果且不创建数据库（沿用 `store.OpenReadOnly`）。
- 显式 `--scope` 的 `mark list` 无法校验 fingerprint 与还原变更文件列表，仅列出存储的标记路径并标注 `stored`。
