# comment-cli Specification

## Purpose

评论命令行（`diffwalk comment`）的只读查询与导出行为。

## Requirements

### Requirement: README 与帮助记录评论总览页键位

README 键位块 MUST 包含评论总览页小节（`C` 打开、移动/半页/首尾、`/` 过滤、`Enter` 跳转、`x` 解决/重开、`d` 删除、`y` 导出、`Y` 发送、返回键）且由 keymap 单一来源生成（`UPDATE_README=1 go test ./internal/ui -run TestReadmeKeymapUpToDate` 可重现）；帮助页 MUST 新增 `comments` 段展示同样条目；`diffwalk help keys` 键位列表 MUST 含这些条目。

#### Scenario: README 键位块同步
- **WHEN** 运行 `UPDATE_README=1 go test ./internal/ui -run TestReadmeKeymapUpToDate` 后再次运行同一测试
- **THEN** README 键位块包含评论总览页小节且测试通过

#### Scenario: 帮助页与 help keys
- **WHEN** 打开帮助页并运行 `diffwalk help keys`
- **THEN** 二者都列出评论总览页的键位说明

### Requirement: comment export 子命令导出 Markdown 清单

`diffwalk comment export` SHALL 输出与 TUI `y` 导出相同格式的紧凑 Markdown 评论清单（范围头、`list`/`reply`/`edit`/`resolve` 命令提示、按路径与行排序的评论线程及全部消息），MUST 复用 `comment.Format` 生成文本并遵循与 `list` 相同的范围推导与 `--scope`/`--base`/`--head`/`--compare` 标志语义；范围头的 base/head 标签 MUST 使用每个端点解析后的显示引用（`--scope` 从存储 key 还原分支名或短哈希，`3dot:` 前缀不算作 base 标签的一部分，工作树 head 显示为 `working tree`）。不传 `--status` 时导出 open（未 resolved 且未 outdated）评论集合（与 TUI 一致）；`--status` 可按 open/resolved/outdated 筛选，但 resolved 评论与 TUI 规则一致始终不出现在正文里（resolved 筛选结果只有范围头），未知值以退出码 2 失败；`--status` 需要 outdated 状态可知（由当前工作树推导的范围），否则退出码 1 并提示传 `--base`/`--head`。当范围以 `--scope` 显式给出且 outdated 状态未知时，默认导出在标准错误警告并跳过 outdated 过滤（只导出未 resolved 评论）。`--out FILE` SHALL 原子写入文件（自动创建父目录，临时文件 + 重命名），并在标准输出打印确认行；否则输出到标准输出；导出 MUST NOT 修改数据库。

#### Scenario: 导出与 TUI 相同文本
- **WHEN** 当前范围有 open 与 resolved 评论，用户运行 `diffwalk comment export`
- **THEN** 标准输出为与 TUI `y` 导出一致的 Markdown（含范围头与提示行、只含 open 评论），退出码 0

#### Scenario: 写入文件
- **WHEN** 用户运行 `diffwalk comment export --out nested/dir/comments.md`
- **THEN** 自动创建父目录，文件内容与导出文本一致，标准输出给出写入确认，数据库未修改

#### Scenario: 显式范围的头部与未知 outdated 状态
- **WHEN** 用户运行 `diffwalk comment export --scope master...feature`
- **THEN** 范围头显示 `base: master` 与 `head: feature`，标准错误给出 outdated 状态未知的警告，退出码 0

#### Scenario: 未知状态筛选
- **WHEN** 用户运行 `diffwalk comment export --status bogus`
- **THEN** 命令以退出码 2 失败并在标准错误说明可用状态值

#### Scenario: 未知 outdated 状态下使用 --status
- **WHEN** 用户运行 `diffwalk comment export --scope master...feature --status open`
- **THEN** 命令以退出码 1 失败并在标准错误提示 outdated 状态不可知

### Requirement: comment scopes 子命令列出已存评论范围

`diffwalk comment scopes [--json]` SHALL 列出当前仓库在全局数据库中存储的所有评论范围（按最近更新降序），供发现 `--scope KEY` 的合法取值；文本模式每行 MUST 包含范围键、种类、比较模式、基线提交短哈希、评论数与更新时间，空结果输出 `no stored scopes`；`--json` MUST 输出字段为 `key`/`mode`/`kind`/`base`/`comments`/`updatedAt` 的数组（空结果为 `[]`，时间 RFC3339 UTC）；`updatedAt` SHALL 反映范围最近活动时间（创建评论、回复、解决/重开、编辑、重新挂载、删除、标记或基线变化）；未知标志或多余位置参数以退出码 2 失败；命令 MUST NOT 修改评论、范围或标记记录（与其他读命令一样，首次使用时打开共享数据库会创建并注册仓库行）。

#### Scenario: 列出多个范围
- **WHEN** 当前仓库先后写入两个范围（如 `master...feature/x` 与 `3dot:master...feature/x`）的评论，用户运行 `diffwalk comment scopes`
- **THEN** 标准输出按最近更新顺序列出两个范围键，每行含评论数、模式/种类、基线短哈希与 RFC3339 更新时间，退出码 0

#### Scenario: JSON 输出与空结果
- **WHEN** 新仓库没有任何已存范围，用户运行 `diffwalk comment scopes --json`
- **THEN** 标准输出为 `[]`，退出码 0；文本模式输出 `no stored scopes`

#### Scenario: 参数错误
- **WHEN** 用户运行 `diffwalk comment scopes --bogus` 或带多余位置参数
- **THEN** 命令以退出码 2 失败并在标准错误说明

### Requirement: comment scopes 支持 --empty 过滤空范围

`diffwalk comment scopes --empty` SHALL 只列出评论数为 0 的已存范围（无评论但仅有 marks 或仅基线记录的范围也算空范围），文本与 `--json` 输出形状与不带 `--empty` 时一致（JSON 数组字段 `key`/`mode`/`kind`/`base`/`comments`/`updatedAt`）；无空范围时文本 MUST 输出 `no empty scopes`，`--json` MUST 输出 `[]`，退出码 0；`--empty` MUST NOT 修改数据库；未知标志或多余位置参数仍以退出码 2 失败。

#### Scenario: 只列出空范围
- **WHEN** 仓库有一个有评论范围和一个仅有标记的空范围，用户运行 `diffwalk comment scopes --empty`
- **THEN** 只输出该空范围（comments 为 0 且 shape 与默认一致），退出码 0

#### Scenario: 无空范围
- **WHEN** 所有已存范围都至少有一条评论，用户运行 `diffwalk comment scopes --empty`
- **THEN** 文本输出 `no empty scopes`，`--json` 输出 `[]`，退出码 0

### Requirement: comment scopes --prune 清理空范围

`diffwalk comment scopes --prune` SHALL 删除本仓库的空范围（评论数为 0，含其 marks、comments 与 messages 行）并必须提供 `--as NAME`；默认清理全部空范围，给出位置参数时只清理这些范围键（不存在的键忽略，但任一键对应有评论的范围 MUST 以退出码 2 拒绝整批且不删除任何数据）；`--dry-run` 只预览不修改数据库；`--json` MUST 输出字段 `action`（`pruned`）/`scope`（空串）/`scopes`（键数组）/`count`/`dryRun`（仅 dry-run 时出现）的对象；文本模式每个键一行（dry-run 为 `<key> would be pruned by <as>`，否则 `<key> pruned by <as>`）；空白位置参数 MUST 以退出码 2 拒绝；无空范围时文本输出 `no empty scopes`，JSON 输出 count 为 0 且 `scopes` 为 `[]`，退出码 0；未给 `--prune` 时使用 `--as` 或 `--dry-run` MUST 以退出码 2 失败。

#### Scenario: 预览与真实清理
- **WHEN** 仓库有空范围，用户运行 `diffwalk comment scopes --prune --as Claude --dry-run` 后运行 `diffwalk comment scopes --prune --as Claude`
- **THEN** dry-run 只打印 `<key> would be pruned by Claude` 且数据库不变；真实运行打印 `<key> pruned` 并删除该范围行及其 marks，之后 `scopes` 不再列出它

#### Scenario: 拒绝清理有评论的范围
- **WHEN** 用户运行 `diffwalk comment scopes --prune --as Claude <有评论范围键>`
- **THEN** 以退出码 2 失败并点名该键，仓库内任何范围均未删除

#### Scenario: JSON 输出与无空范围
- **WHEN** 用户运行 `diffwalk comment scopes --prune --as Claude --json` 且仓库只有有评论范围
- **THEN** 标准输出为 `{"action":"pruned","scope":"","scopes":[],"count":0}`，退出码 0

#### Scenario: 标志依赖校验
- **WHEN** 用户运行 `diffwalk comment scopes --as Claude` 或 `diffwalk comment scopes --dry-run`
- **THEN** 以退出码 2 失败并说明这些标志仅用于 `--prune`

### Requirement: comment export 支持 --jsonl 逐条输出

`diffwalk comment export` SHALL 接受 `--jsonl`：按与 `--json` 相同的过滤与选择规则，把选中的评论按导出顺序逐条输出为每行一个紧凑 JSON 对象（字段与 `--json` 的 `comments` 数组元素一致，含 `outdated`/`outdatedUnknown`，`--include-patch` 时含 patch）；无选中评论时输出 0 行并以退出码 0 结束。`--jsonl` MUST 与 `--json`、`--diff`、`--out` 互斥（退出码 2）。

#### Scenario: 逐条输出与 --json 一致

- **WHEN** 用户分别运行 `diffwalk comment export --json` 和 `diffwalk comment export --jsonl`
- **THEN** `--jsonl` 每行解析出的对象与 `--json` 的 `comments` 数组元素按顺序逐字段一致

#### Scenario: 互斥与空选择

- **WHEN** 用户运行 `diffwalk comment export --jsonl --json`、`--jsonl --diff` 或 `--jsonl --out f`
- **THEN** 以退出码 2 失败并说明互斥；无匹配评论时 `--jsonl` 无输出且退出码 0

### Requirement: comment list 空结果提示已存范围

`diffwalk comment list` 文本模式在当前范围本身没有评论（未使用 `--status` 过滤）且当前仓库数据库中存在其他有评论的已存范围键时，SHALL 在 `no comments` 行后追加一行 `stored scopes: ...` 列出最多三个范围键（含逗号或空格的范围键加引号；超出以 `, …` 省略，当前范围键不重复）并提示运行 `diffwalk comment scopes`；无其他范围或结果因 `--status` 过滤而为空时 MUST NOT 输出该提示；`--json` 输出 MUST 保持 `[]` 不变；提示不改变退出码（0）也不修改数据库。

#### Scenario: 空库仅输出 no comments
- **WHEN** 新仓库没有任何已存范围，用户运行 `diffwalk comment list`
- **THEN** 标准输出为 `no comments`，不出现 `stored scopes` 提示，退出码 0

#### Scenario: 其他范围存在时提示
- **WHEN** 仓库存在其他范围的评论，用户运行 `diffwalk comment list --scope missing...key`
- **THEN** 输出 `no comments` 及包含已存范围键与 `diffwalk comment scopes` 的提示行，退出码 0

#### Scenario: JSON 输出不变
- **WHEN** 用户运行 `diffwalk comment list --json --scope missing...key`
- **THEN** 标准输出为 `[]`，退出码 0

### Requirement: comment list 与 export 支持 --path 路径过滤

`diffwalk comment list` 与 `diffwalk comment export` SHALL 接受可重复或逗号分隔的 `--path PATH`，仅保留路径等于 PATH 或位于 PATH 目录前缀下的评论（如 `dir`、`dir/`、`dir//`、`./dir` 均匹配 `dir/b.txt`，不匹配 `dirty.txt`；仅 `/` 或空白等清空后为空的过滤值不匹配任何评论）；`--path` 与 `--status` MUST 可组合（同时满足）；`--path=` 空值 MUST 以退出码 2 失败；无匹配时 `list` 输出 `no comments`（MUST NOT 输出 stored scopes 提示）、`export` 只输出范围头（`comments: 0`）；命令 MUST NOT 修改数据库。

#### Scenario: 按文件与目录过滤
- **WHEN** 范围中 `a.txt` 与 `dir/b.txt` 各有评论，用户运行 `diffwalk comment list --path a.txt` 与 `--path dir`
- **THEN** 前者只列出 `a.txt` 评论，后者只列出 `dir/b.txt` 评论，退出码 0；`--path a.txt,dir` 列出两者

#### Scenario: 无匹配不提示范围
- **WHEN** 用户运行 `diffwalk comment list --path missing.go`
- **THEN** 输出 `no comments` 且不出现 `stored scopes` 提示，退出码 0；`export --path missing.go` 只含 `comments: 0` 范围头

#### Scenario: 空值与组合过滤
- **WHEN** 用户运行 `diffwalk comment list --path=` 或 `diffwalk comment list --path dir --status open`
- **THEN** 前者退出码 2 并提示需要值；后者只列出 `dir` 下 open 评论

### Requirement: comment resolve/reopen 多 ID 原子批量

`diffwalk comment resolve` 与 `reopen` SHALL 接受一个或多个评论 ID（多个位置参数或逗号分隔）并在单个数据库事务内全部更新；任一 ID 不存在时 MUST 回滚整批、以退出码 1 失败并在标准错误点名该 ID；显式 ID 模式下 `--scope`/`--base`/`--head`/`--compare` MUST 以退出码 2 拒绝；仍要求 `--as NAME`。

#### Scenario: 多 ID 批量解决
- **WHEN** 用户运行 `diffwalk comment resolve id1 id2 --as Claude`
- **THEN** 两个评论均 resolved by Claude，标准输出每个 id 一行，退出码 0

#### Scenario: 缺失 ID 整批回滚
- **WHEN** 用户运行 `diffwalk comment resolve id1 missing --as Claude`
- **THEN** 退出码 1，标准错误报告未找到，`id1` 保持原状态

### Requirement: comment resolve/reopen 的 --all 范围批量

`resolve --all` SHALL 解决范围内 open（未 resolved 且未 outdated）评论，`reopen --all` SHALL 重开范围内 resolved（resolved 且未 outdated）评论，outdated 评论 MUST 不参与；`--all` MUST 与显式 ID 互斥（退出码 2），与 `--scope`/`--base`/`--head`/`--compare` 组合，需要范围可推导（outdated 状态可知），显式 `--scope` 使 outdated 未知时 MUST 以退出码 1 失败；无匹配时输出 `no open comments` / `no resolved comments` 且不修改数据库（退出码 0）；`--json` SHALL 输出 `{action, scope, ids, count}`（显式 ID 模式在所有 ID 同属一个范围时给出该范围键，否则为空）。

#### Scenario: --all 批量处理 open 评论
- **WHEN** 范围内有 open 与 resolved 评论，用户运行 `diffwalk comment resolve --all --as Claude --json`
- **THEN** 仅 open 评论被解决，JSON 含 action/scope/ids/count，退出码 0；再次运行输出 `no open comments`

#### Scenario: --all 与显式 ID 互斥
- **WHEN** 用户同时传 id 与 `--all`
- **THEN** 命令以退出码 2 失败

#### Scenario: 显式范围缺少 outdated 状态
- **WHEN** 用户运行 `diffwalk comment resolve --all --scope master...other --as Claude`
- **THEN** 以退出码 1 失败并提示需要可从工作树推导的范围

### Requirement: comment resolve/reopen --all 支持 --path 过滤

`diffwalk comment resolve`/`reopen` SHALL 接受与 `list`/`export` 相同的可重复或逗号分隔 `--path PATH` 过滤（精确路径或目录前缀，归一化 `./`、重复与尾部 `/`）；`--path` MUST 仅与 `--all` 一起使用，显式 ID 模式下 MUST 以退出码 2 拒绝；`--all` 只处理路径匹配且非 outdated 的目标状态评论（resolve 的 open、reopen 的 resolved）；空值 `--path=` MUST 退出码 2；无匹配时 MUST 输出 `no open comments`/`no resolved comments` 且不修改数据库；`--json` 的 `ids`/`count` MUST 与过滤后的结果一致。

#### Scenario: 目录过滤批量解决
- **WHEN** 范围中 `a.txt` 与 `dir/b.txt` 各有 open 评论，用户运行 `diffwalk comment resolve --all --path dir --as Claude`
- **THEN** 只有 `dir/b.txt` 的评论变为 resolved，退出码 0

#### Scenario: 无匹配与空值
- **WHEN** 用户运行 `diffwalk comment resolve --all --path missing.go --as Claude` 或 `--path=`
- **THEN** 前者输出 `no open comments` 并不改数据库；后者退出码 2

#### Scenario: 显式 ID 拒绝 --path
- **WHEN** 用户运行 `diffwalk comment resolve id1 --path dir --as Claude`
- **THEN** 命令以退出码 2 失败并提示 --path 仅与 --all 一起使用

### Requirement: comment list 支持 --count 计数输出

`diffwalk comment list --count` SHALL 输出选中评论数量（`0 comments`/`1 comment`/`N comments`），遵循与 list 相同的过滤标志；与 `--json` 组合时 SHALL 改为输出状态计数对象（见下条）；`--count` 与 `--jsonl` MUST 互斥（退出码 2）；MUST NOT 输出评论行、stored scopes 提示或修改数据库。

#### Scenario: 计数输出
- **WHEN** 范围有 2 条 open 评论，用户运行 `diffwalk comment list --count` 与 `--count --path a.txt`
- **THEN** 分别输出 `2 comments` 与对应文件计数，退出码 0

#### Scenario: 互斥与过滤组合
- **WHEN** 用户运行 `diffwalk comment list --count --jsonl` 或 `--count --status open`
- **THEN** 前者退出码 2；后者输出 open 计数

### Requirement: comment export 输出结构化 JSON 字段

`diffwalk comment export --json` SHALL 输出包含 `repo`/`scope`/`base`/`head`/`compare`/`comments`/`ids`/`count`/`text` 的 JSON 对象；`comments` 为过滤后的评论列表（与 `list --status` 同一三类型分类，按 path/line/created/id 排序，含 id/path/行锚点/quote/blob/resolved/author/messages）；`ids` 与 `count` 一致且等于 `comments` 的 id 列表；`text` MUST 等于同条件 Markdown 导出文本；`--out` 原子写入 JSON；空范围 `count` 为 0 且数组为空；导出 MUST NOT 修改数据库。

#### Scenario: JSON 导出内容一致
- **WHEN** 用户运行 `diffwalk comment export --json`
- **THEN** JSON 的 `ids`/`count`/`comments` 与 `--status`/`--path` 过滤后的集合一致，`text` 等于同参数未加 `--json` 的输出

#### Scenario: resolved/outdated 状态筛选
- **WHEN** 评论已 resolved，用户运行 `diffwalk comment export --json --status resolved`
- **THEN** JSON 的 `comments`/`ids`/`count` 包含该评论（与 `list --json --status resolved` 一致），而 `text` 仍按 TUI 规则跳过其正文

#### Scenario: --out 写入 JSON
- **WHEN** 用户运行 `diffwalk comment export --json --out out.json`
- **THEN** 文件为标准 JSON 且与 stdout 的 JSON 一致，stdout 打印写入确认

### Requirement: comment edit 子命令编辑根消息

`diffwalk comment edit <id> --as NAME --message TEXT|-` SHALL 原地替换评论根消息（seq 1）正文并保留评论 id、路径与行锚点、所有回复消息、resolved 状态与原作者；`--message -` 从标准输入读取正文（与 `reply` 一致），`TrimSpace` 后为空的正文 MUST 以退出码 2 失败；缺少 `--as`、缺少 `--message` 或位置参数不是恰好一个 ID MUST 以退出码 2 失败；未知 ID MUST 以退出码 1 失败并在标准错误点名该 ID；成功时标准输出 `edited <id> (message N, open|resolved)`（N 为本次编辑的消息序号，根消息为 1）且退出码 0；不带 `--seq` 或 `--seq 1` 时只编辑根消息不改回复，并刷新范围的 `updatedAt`。

#### Scenario: 编辑保留线程与状态
- **WHEN** 评论有一条根消息和一条回复，用户运行 `diffwalk comment edit <id> --as Claude --message "clarified"`
- **THEN** 根消息正文变为 `clarified`，回复与 id/锚点/resolved 状态不变，标准输出含 `edited <id>` 与 `(message 1, open)`，退出码 0

#### Scenario: 从标准输入编辑
- **WHEN** 用户通过管道向 `diffwalk comment edit <id> --as Claude --message -` 输入多行正文
- **THEN** 根消息正文为去首尾空白的 stdin 内容，退出码 0

#### Scenario: 参数与未知 ID 错误
- **WHEN** 用户省略 `--as`/`--message`、传入空白正文或未知 ID
- **THEN** 前三者退出码 2 并说明缺失项；未知 ID 退出码 1 且标准错误含 `not found`

### Requirement: comment list 与 export 支持 --author 作者过滤

`diffwalk comment list` 与 `diffwalk comment export` SHALL 接受可重复的 `--author NAME`（每次一个完整作者名，不按逗号拆分，支持含逗号的用户名），仅保留根消息作者（`RootAuthor()`，大小写不敏感）匹配任意 NAME 的评论；`--author=` 或只含空白/逗号的值 MUST 以退出码 2 失败并说明需要值；`--author` MUST 可与 `--status`/`--path` 组合并同时满足；因 `--author` 过滤得到空结果时 `list` 输出 `no comments` 且 MUST NOT 输出 `stored scopes` 提示，`export` 只输出 `comments: 0` 范围头；`--json` 的集合与文本过滤结果一致；命令 MUST NOT 修改数据库。

#### Scenario: 按作者过滤与大小写
- **WHEN** 范围中 ann 与 Claude 各有一条评论，用户运行 `diffwalk comment list --author claude`
- **THEN** 只列出 Claude 的评论，退出码 0；`--author ann --author Claude` 列出两条，而 `--author ann,Claude` 视为一个未匹配的名字

#### Scenario: 与状态和路径组合
- **WHEN** 用户运行 `diffwalk comment list --author Claude --status open --path dir` 或 `diffwalk comment export --author Claude`
- **THEN** 只保留同时满足作者、状态与路径的评论；`export --json` 的 `comments`/`ids`/`count` 与该过滤集合一致

#### Scenario: 空值、无匹配与提示抑制
- **WHEN** 用户运行 `diffwalk comment list --author=`、`diffwalk comment list --author " , "` 或 `diffwalk comment list --author missing`
- **THEN** 前两者退出码 2 并提示需要值；后者输出 `no comments`，不出现 `stored scopes` 提示，退出码 0

### Requirement: comment resolve/reopen --all 支持 --author 过滤

`diffwalk comment resolve`/`reopen` SHALL 接受与 `list`/`export` 相同的可重复 `--author NAME` 过滤（每次一个完整作者名，根消息作者、大小写不敏感）；`--author` MUST 仅与 `--all` 一起使用，显式 ID 模式下 MUST 以退出码 2 拒绝并提示仅适用于 `--all`；`--author=` 空值 MUST 退出码 2；`--all` 只处理作者匹配且非 outdated 的目标状态评论（resolve 的 open、reopen 的 resolved）；无匹配时输出 `no open comments`/`no resolved comments` 且不修改数据库；`--json` 的 `ids`/`count` MUST 与过滤后的结果一致。

#### Scenario: 只批量处理指定作者的评论
- **WHEN** 范围内 ann 与 Claude 各有 open 评论，用户运行 `diffwalk comment resolve --all --author Claude --as Claude`
- **THEN** 只有 Claude 的评论变为 resolved，ann 的保持 open，退出码 0

#### Scenario: 显式 ID 与空值错误
- **WHEN** 用户运行 `diffwalk comment resolve id1 --author Claude --as Claude` 或 `diffwalk comment resolve --all --author= --as Claude`
- **THEN** 前者退出码 2 并提示 `--author` 仅与 `--all` 一起使用；后者退出码 2 并提示需要值

### Requirement: comment summary 输出范围计数汇总并支持过滤

`diffwalk comment summary [--json] [--status open|resolved|outdated]... [--path PATH]... [--author NAME]... [--scope KEY] [--base REF] [--head REF] [--compare MODE]` SHALL 在不修改数据库的前提下输出当前（或指定）评论范围的汇总：范围键、按三类型（open/resolved/outdated，与 `list --status` 相同定义）统计的总数与各类型计数，以及按路径排序的每路径计数；`--status`/`--path`/`--author` MUST 与 `list` 同构地缩小计数集合（多个过滤同时满足；`--status=`/`--path=`/`--author=` 空值与非法 `--status` 以退出码 2 失败；`--status` 需 outdated 可知，显式 `--scope` 无法判定 outdated 时 MUST 以退出码 1 失败并提示去掉 `--scope` 或改用 `--base`/`--head`）；无过滤时 MUST 统计范围全部评论且输出与旧行为逐字节一致；outdated 状态不可知时 MUST 将 outdated 计为 0 并在文本中标注 `outdated unknown`、JSON 中 `outdatedKnown` 为 false；`--json` SHALL 输出 `repo`/`scope`/`base`/`head`/`compare`/`outdatedKnown`/`counts`/`paths` 字段（`paths` 空为 `[]`，每项含 `path`/`total`/`open`/`resolved`/`outdated`），`counts`/`paths` MUST 与同参数 `list` 过滤结果一致；多余位置参数或未知标志 MUST 以退出码 2 失败。

#### Scenario: 文本汇总
- **WHEN** 范围中 `a.txt` 有 1 条 open 评论、`dir/b.txt` 有 1 条 resolved 评论，用户运行 `diffwalk comment summary`
- **THEN** 输出 `scope: <key>` 与总计行（total 2、open 1、resolved 1、outdated 0），随后按路径排序列出两行计数，退出码 0

#### Scenario: JSON 汇总与未知 outdated
- **WHEN** 用户运行 `diffwalk comment summary --json` 或 `diffwalk comment summary --scope master...feature --json`
- **THEN** 前者 JSON 含 `counts` 与 `paths` 且与文本计数一致；后者 `outdatedKnown` 为 false 且 `counts.outdated` 为 0

#### Scenario: 空范围与参数错误
- **WHEN** 用户运行 `diffwalk comment summary --json`（空范围）或 `diffwalk comment summary extra`
- **THEN** 前者输出 `counts` 全 0 且 `paths` 为 `[]`，退出码 0；后者退出码 2

#### Scenario: 过滤后的汇总
- **WHEN** 用户运行 `diffwalk comment summary --author Claude --path dir --status open --json` 或 `diffwalk comment summary --status=`
- **THEN** 前者 `counts`/`paths` 只统计同时满足过滤的评论，与 `list` 同条件结果一致，退出码 0；后者退出码 2 并提示 `--status needs a value`

### Requirement: comment export 支持 --include-resolved 导出已解决线程

`diffwalk comment export` SHALL 接受布尔标志 `--include-resolved`：未同时给出 `--status` 时，导出集合与 Markdown 正文默认从 open 扩展为非 outdated 的全部评论（open + resolved）；给出 `--status` 时仍按原有状态分类过滤。加该标志时 Markdown 正文 MUST 包含 resolved 线程（沿用同一排序与线程渲染格式，范围头 `comments:` 计数包含它们），`--json` 的 `comments`/`ids`/`count` MUST 与该集合一致且 `text` 等于同条件 Markdown，`--out` 写入相同内容；不加该标志时输出 MUST 与旧行为逐字节一致（默认跳过 resolved，resolved 线程不出现在正文）。TUI `y` 导出保持不变。

#### Scenario: 默认与包含已解决线程
- **WHEN** 范围中有 1 条 open 与 1 条 resolved 评论，用户分别运行 `diffwalk comment export` 与 `diffwalk comment export --include-resolved`
- **THEN** 前者正文只有 open 评论、范围头与旧输出一致；后者正文同时包含 resolved 线程且范围头 `comments: 2`，退出码均为 0

#### Scenario: JSON 与 --out 一致
- **WHEN** 用户运行 `diffwalk comment export --json --include-resolved` 或 `--include-resolved --out FILE`
- **THEN** JSON 的 `comments`/`ids`/`count` 包含 open 与 resolved 评论、`text` 等于同条件 Markdown；文件内容相同

#### Scenario: 状态筛选组合
- **WHEN** 用户运行 `diffwalk comment export --status open --include-resolved`
- **THEN** 只包含 open 评论，正文无 resolved 线程

### Requirement: export --status resolved 空正文时给出 stderr 提示

`diffwalk comment export` 未加 `--include-resolved`、且用户只筛选 resolved 类（`--status resolved`）、过滤结果非空而正文渲染条目数为 0 时，SHALL 在标准错误输出一行说明（文本模式含 `resolved threads are skipped by the Markdown export (use --json or --include-resolved to see them)`；`--json` 模式含 `the Markdown text field skips resolved threads (add --include-resolved to render them)`），标准输出内容、`--out` 文件内容与退出码 0 保持不变；判断 MUST 基于实际渲染的条目数而非扫描 Markdown 文本（评论正文含 `### [` 不得抑制提示）；加了 `--include-resolved`、未选 resolved、结果为空或正文含其它状态评论时 MUST NOT 输出该说明。

#### Scenario: resolved 筛选提示
- **WHEN** 范围中有 1 条 resolved 评论，用户运行 `diffwalk comment export --status resolved`
- **THEN** 退出码 0，标准输出只有范围头且无正文段，标准错误含跳过说明

#### Scenario: 加标志后不提示
- **WHEN** 用户运行 `diffwalk comment export --status resolved --include-resolved`
- **THEN** 标准输出包含该 resolved 线程正文，标准错误无跳过说明，退出码 0

### Requirement: comment resolve/reopen 支持 --dry-run 预览批量变更

`diffwalk comment resolve` 与 `reopen` SHALL 接受布尔标志 `--dry-run`：按正常执行相同的 ID/`--all`/`--path`/`--author`/outdated 规则计算将被处理的评论集合，但不修改数据库、不刷新范围 `updatedAt`；文本输出 MUST 使用将来时（`<id> would be resolved by <actor>` / `<id> would be reopened by <actor>`；无匹配仍输出 `no open comments`/`no resolved comments`）；显式 ID 缺失 MUST 仍以退出码 1 失败并点名该 ID；`--json` MUST 输出 `{action, scope, ids, count, dryRun: true}`（`dryRun` 仅 dry-run 时出现，正常模式 JSON 不变）；`--as NAME` 仍为必需。

#### Scenario: --all 预览
- **WHEN** 范围内有 2 条 open 与 1 条 resolved 评论，用户运行 `diffwalk comment resolve --all --dry-run --as Claude`
- **THEN** 输出 2 行 `would be resolved`，退出码 0，数据库与范围 `updatedAt` 不变；`--json` 含 `dryRun: true`、`action: "resolved"`、`count: 2` 与对应 `ids`

#### Scenario: 过滤与空匹配预览
- **WHEN** 用户运行 `diffwalk comment reopen --all --dry-run --author Claude --as Claude` 或对无 open 评论的范围运行 `resolve --all --dry-run --as Claude`
- **THEN** 前者只列出 Claude 的 resolved 评论；后者输出 `no open comments`（JSON 为 `dryRun: true, ids: [], count: 0`），均不修改数据库

#### Scenario: 显式 ID 预览与缺失 ID
- **WHEN** 用户运行 `diffwalk comment resolve id1 id2 --dry-run --as Claude`，或包含不存在的 `id`
- **THEN** 前者打印两行将来时输出且数据库未变，退出码 0；后者退出码 1，标准错误点名缺失 ID，其余 ID 未变

### Requirement: comment show 支持多个评论 ID

`diffwalk comment show <id>...` SHALL 接受一个或多个评论 ID（空格或逗号分隔，重复去重并保留首次出现顺序），至少一个，无位置参数 MUST 以退出码 2 失败并提示需要至少一个 ID；任一 ID 不存在（或属于其它仓库）MUST 以退出码 1 失败并在标准错误点名该缺失 ID，MUST NOT 输出部分结果；单个 ID 时文本输出与 `--json` 对象 MUST 与旧行为逐字节一致；多个 ID 时文本 MUST 按输入顺序逐块输出（每块同单 ID 字段，块间一个空行），`--json` MUST 输出与输入顺序一致的 `cliComment` 数组；每个条目的 `scope` MUST 为其自身所属范围键，outdated 仅在其所属范围等于评估范围时计算（否则 `outdatedUnknown` 为 true）；命令 MUST NOT 修改数据库。

#### Scenario: 多个 ID 文本与 JSON
- **WHEN** 仓库中有两个评论 id1、id2，用户运行 `diffwalk comment show id1 id2` 与 `diffwalk comment show id1,id2 --json`
- **THEN** 文本按 id1 后 id2 各输出一块、块间空一行，退出码 0；JSON 为长度 2 的数组且顺序为 id1、id2

#### Scenario: 缺失 ID 与无参数
- **WHEN** 用户运行 `diffwalk comment show id1 missing` 或 `diffwalk comment show`
- **THEN** 前者退出码 1，标准错误点名 missing，标准输出为空；后者退出码 2 并提示需要评论 ID

#### Scenario: 单 ID 兼容
- **WHEN** 用户运行 `diffwalk comment show id1` 与 `diffwalk comment show id1 --json`
- **THEN** 输出与旧单 ID 行为完全一致（文本块、JSON 对象）

### Requirement: comment CLI 显式空值带值标志以退出码 2 拒绝

`diffwalk comment` 的每个子命令对显式传入空值（`--flag=`、`--flag ""` 或仅空白）的带值标志（`--scope`、`--base`、`--head`、`--compare`、`--out`、`--as`）MUST 以退出码 2 失败并在标准错误输出 `flag --<name> needs a value`，MUST NOT 静默退回未提供该标志时的默认行为（例如推导当前工作树范围、写入默认文件或修改数据库）；`--message=` 空值 MUST 保持各命令既有的专用错误文案与退出码 2（`reply message is empty` / `comment message is empty`）；不传这些标志时行为 MUST 不变；`--status=`/`--path=`/`--author=` 保持既有空值退出码 2 行为。

#### Scenario: 空范围标志与空参数
- **WHEN** 用户运行 `diffwalk comment list --scope=`、`diffwalk comment show <id> --scope=`、`diffwalk comment export --base=`、`diffwalk comment summary --compare=`、`diffwalk comment delete <id> --as=` 或 `diffwalk comment resolve <id> --as "  " --dry-run`
- **THEN** 命令均以退出码 2 失败，标准错误含 `needs a value`，不修改数据库，标准输出为空

#### Scenario: 空输出路径与空消息
- **WHEN** 用户运行 `diffwalk comment export --out=` 或 `diffwalk comment reply <id> --as Claude --message=`
- **THEN** 前者退出码 2 并提示 `--out needs a value`（不写文件、不打印 Markdown）；后者以原有 `reply message is empty` 退出码 2 失败

### Requirement: README 记录 bulk resolve/reopen 的 --dry-run 与 summary 过滤

README `Comment CLI` 命令行块与说明 MUST 记录 `resolve`/`reopen` 的 `--dry-run`（预览同一选择集合、文本 `would be resolved`/`would be reopened`、显式缺失 ID 退出码 1、`--json` 增加 `dryRun: true`、不修改数据库与范围 `updatedAt`、正常模式 JSON 无该字段）以及 `summary` 的 `--status`/`--path`/`--author` 过滤标志。

#### Scenario: 文档与帮助一致
- **WHEN** 用户查看 `diffwalk comment --help` 与 README `Comment CLI`
- **THEN** 两者的 resolve/reopen 行含 `[--dry-run]`，说明含 dry-run 语义；summary 行含 `--status`/`--path`/`--author`

### Requirement: comment add 子命令新建行内评论

`diffwalk comment add --path PATH (--new N | --old N) --as NAME --message TEXT|- [--json] [--base REF] [--head REF] [--compare MODE]` SHALL 在当前范围新建行内评论线程。范围 MUST 由工作树推导（可传 `--base`/`--head`/`--compare`），显式 `--scope` MUST 以退出码 1 拒绝；`--path` MUST 在变更集内，`--new N` 或 `--old N` MUST 为正整数且该行 MUST 在 raw unified diff 中（含上下文行），两者互斥且必选其一。

#### Scenario: 新建评论成功
- **WHEN** 当前范围中 a.txt 第 2 行是新增行，用户运行 `diffwalk comment add --path a.txt --new 2 --as Claude --message "missing error check"`
- **THEN** 退出码 0，标准输出为 `added <id> (a.txt new 2, open)`，`comment show <id> --json` 返回 old=0、new=2、quote 为该行完整原文、非空 blob、author=Claude、source=claude，`comment list` 包含该评论

#### Scenario: 上下文行、新增行与删除行锚点
- **WHEN** 用户分别对上下文行运行 `--new 1`，对新增行运行 `--new N`，对删除行运行 `--old M`
- **THEN** 上下文行评论同时记录 old 与 new 行号，新增行评论仅记录 new，删除行评论记录 old=M、new=0，三者的 quote 均为 raw diff 行原文（修改行由 `-`/`+` 两行组成：`-` 行仅 old，`+` 行仅 new）

#### Scenario: 重复锚点与非法目标
- **WHEN** 同一锚点已有评论（active 或 outdated）时再次 add，或路径不在变更集、行号不在该文件 diff 中，或显式传入 `--scope`
- **THEN** 分别以退出码 1 失败，错误信息指出既有评论 id 或不可用的目标/范围，且不写入新评论

### Requirement: comment add 的锚点归属与输出

`comment add` MUST 从 raw unified diff 提取 `Quote`（去掉前缀与末尾 `\r`，保留 tab 与行尾空格），上下文行 MUST 同时记录 old 与 new 锚点，新增行仅 new，删除行仅 old（修改行的 `-` 行与 `+` 行分别按删除/新增处理），`Blob` MUST 为锚定侧 blob hash。写入 MUST 复用 `store.CreateComment`（author 为 `--as`，source 为 `claude`，body 去首尾空白后非空，`--message -` 读 stdin）。文本输出 MUST 为 `added <id> (<path> new:N, open)`（old 侧为 `old:N`），`--json` MUST 输出与 `show --json` 相同的单个评论对象；参数错误 MUST 以退出码 2 失败且不修改数据库。

#### Scenario: JSON 输出
- **WHEN** 用户以 `--json --message -` 从标准输入读取多行消息成功创建评论
- **THEN** 标准输出为可解析为 `show --json` 同构的评论对象，正文包含多行消息

#### Scenario: 参数错误不写库
- **WHEN** 用户缺少 `--new`/`--old`、同时给出两者、给非正整数行号、空消息、缺 `--as` 或多余位置参数
- **THEN** 各命令以退出码 2 失败，评论数量保持不变

### Requirement: comment move 子命令重新锚定评论

`diffwalk comment move <id> --path PATH (--new N | --old N) --as NAME [--json] [--base REF] [--head REF] [--compare MODE]` SHALL 把既有评论线程重新挂载到当前范围 diff 的目标行，保留评论 id、全部消息与 resolved 状态。范围 MUST 由工作树推导（显式 `--scope` 以退出码 1 拒绝），`--path` MUST 在变更集内，行号 MUST 出现在该文件 raw unified diff 中（与 `add` 相同的锚点与匹配规则），`Quote` 与 `Blob` MUST 取自目标行。

#### Scenario: 重新锚定保留线程与状态
- **WHEN** 评论已在 a.txt new:2 且有一条回复并已 resolved，用户运行 `diffwalk comment move <id> --path a.txt --new 1 --as Claude`
- **THEN** 退出码 0，标准输出 `moved <id> (a.txt new 1)`，`comment show <id> --json` 返回 new=1、old=1、quote 为目标行原文、非空 blob、resolved 仍为 true，消息与 id 未变

#### Scenario: 目标锚点冲突
- **WHEN** 目标锚点已有另一条评论，用户运行 move
- **THEN** 命令以退出码 1 失败，标准错误点名既有评论 id，原评论锚点与数据库不变

### Requirement: comment move 的输出与错误处理

`comment move` 文本输出 MUST 为 `moved <id> (<path> new N)`（old 侧为 `old M`），`--json` MUST 输出与 `show --json` 相同的单个评论对象。缺失 id MUST 以退出码 1 失败；显式 `--scope`、路径不在变更集或行号不在 diff 中 MUST 以退出码 1 失败；缺 `--path`/`--new`/`--old`、同时给出 `--new`/`--old`、非正整数行号、空值、未知标志或多余位置参数 MUST 以退出码 2 失败；所有失败 MUST NOT 修改数据库。

#### Scenario: 参数错误
- **WHEN** 用户缺少 `--new`/`--old`、同时给出两者、给非正整数行号、缺 `--as`、传 `--scope` 或目标行不在 diff 中
- **THEN** 参数错误以退出码 2 失败，范围/目标错误以退出码 1 失败，评论的锚点、消息与状态均未改变

#### Scenario: JSON 与删除行锚点
- **WHEN** 用户对删除行运行 `--old M --json` 成功 move
- **THEN** JSON 可解析为与 `show --json` 同构的评论对象，new=0、old=M，quote 为该删除行原文

### Requirement: comment list/export/summary 支持 --text 正文过滤

`diffwalk comment list`、`export` 与 `summary` SHALL 接受可重复的 `--text SUBSTR` 标志，保留线程中任意一条消息正文（根消息或回复）包含任一 SUBSTR 的评论；匹配 MUST 大小写不敏感且为子串匹配，每个 `--text` 标志为完整值原样保留（不按逗号切分、不裁剪首尾空格），多个 `--text` 之间为 OR，与 `--status`/`--path`/`--author` 之间为 AND。`--text=` 或仅空白值 MUST 以退出码 2 失败并输出 `--text needs a value`；过滤后无匹配时 `list` MUST 输出 `no comments` 且 MUST NOT 显示 stored-scopes 提示；`--count` 与 `--json` MUST 只包含匹配评论，`summary` 的 `counts`/`paths` MUST 只统计匹配评论。

#### Scenario: 匹配根消息与回复
- **WHEN** 评论 A 的根消息含 `Retry`、评论 B 的回复含 `retry later`、评论 C 无该词，用户运行 `diffwalk comment list --text retry`
- **THEN** 只列出评论 A 与 B，退出码 0

#### Scenario: 组合过滤与空结果
- **WHEN** 用户运行 `diffwalk comment list --text retry --status open --path dir` 或 `--text "a,b"`，或在无匹配时运行 `summary --text zzz`
- **THEN** 组合过滤要求全部条件同时满足（AND），`"a,b"` 作为一个完整子串匹配；无匹配的 `list` 输出 `no comments` 且不含 stored scopes 提示，`summary` 计数为 0

#### Scenario: 参数错误
- **WHEN** 用户运行 `diffwalk comment list --text=` 或 `diffwalk comment summary --text "  "`
- **THEN** 命令以退出码 2 失败，标准错误输出 `--text needs a value`

### Requirement: comment resolve/reopen --all 支持 --text 过滤

`diffwalk comment resolve --all` 与 `reopen --all` SHALL 接受 `--text SUBSTR`（规则与 list/export/summary 相同），只处理线程正文匹配任一 SUBSTR 的评论，并与 `--path`/`--author` 同时满足；显式 ID 模式传入 `--text` MUST 以退出码 2 失败并提示 `--text only applies with --all`；`--text` 空值 MUST 以退出码 2 失败。

#### Scenario: 按正文批量解决
- **WHEN** 范围中有两条 open 评论，一条正文含 `todo`，用户运行 `diffwalk comment resolve --all --text todo --as Claude`
- **THEN** 只有匹配的评论被 resolved，另一条保持 open

#### Scenario: 显式 ID 拒绝 --text
- **WHEN** 用户运行 `diffwalk comment resolve <id> --text todo --as Claude`
- **THEN** 命令以退出码 2 失败并提示 `--text only applies with --all`，评论状态不变

### Requirement: comment list 支持 --sort 与 --reverse

`diffwalk comment list` SHALL 接受 `--sort KEY`（`path` 默认、`line`、`created`、`updated`、`status`、`replies`）与 `--reverse` 标志，按指定键对过滤后的评论排序并翻转最终顺序；文本输出、`--json` 数组顺序 MUST 使用同一排序结果，`--count` MUST 只计数不排序；`path` 顺序与现状一致（路径 → 行号 → 创建时间 → ID），`status` 顺序为 open < outdated < resolved（同状态再按 path → line → created → ID），`created`/`updated` 为时间升序（同时间按 path → line → ID），`replies` 按线程消息数降序（并列回退默认 path 顺序）；未知 `--sort` 值 MUST 以退出码 2 失败并列出可用值，`--sort=` 空值 MUST 以退出码 2 失败。

#### Scenario: 各排序键与反转
- **WHEN** 范围中有不同路径、行号、状态和更新时间的评论，用户依次运行 `list --sort updated`、`list --sort status --reverse`
- **THEN** 前者按最近更新升序输出，后者按 resolved → outdated → open 逆序输出，`--json` 数组与文本行顺序一致

#### Scenario: 非法排序键
- **WHEN** 用户运行 `diffwalk comment list --sort bogus` 或 `diffwalk comment list --sort=`
- **THEN** 两者以退出码 2 失败，前者标准错误列出 path/line/created/updated/status/replies，后者提示 flag 需要值

### Requirement: comment summary 支持 --sort

`diffwalk comment summary` SHALL 接受 `--sort KEY`（`path` 默认、`total`、`open`、`resolved`、`outdated`、`updated`）：total/open/resolved/outdated MUST 按对应计数降序（同数按路径升序），`updated` MUST 按该路径评论的最近更新时间降序（同值按路径升序）；默认 `path` 保持路径升序；`--reverse` MUST 翻转最终顺序（含并列）；未知值与空值 MUST 以退出码 2 失败；`--json` 的 `paths` 数组、`--jsonl` 与文本输出顺序一致。

#### Scenario: 按总数与更新时间排序
- **WHEN** 多个路径评论数不同，用户运行 `summary --sort total` 与 `summary --sort updated`
- **THEN** 前者按总数降序、后者按最近更新时间降序输出路径行（`--json` 同序），计数不变

#### Scenario: 非法值
- **WHEN** 用户运行 `diffwalk comment summary --sort nope`
- **THEN** 退出码 2，标准错误列出 path/total/updated

### Requirement: comment delete 支持多 ID 原子批量
`diffwalk comment delete` SHALL 接受一个或多个评论 ID（空格或逗号分隔，重复 ID 去重并保持首次出现顺序），并在单个事务中原子删除全部线程及其消息；任一 ID 不存在或不属于当前仓库时 MUST 整批回滚、不修改任何评论或 scope 活动时间，并以退出码 1 失败且错误信息包含该缺失 ID。文本输出 MUST 为每行 `<id> deleted`；`--json` MUST 输出 `{action, scope, ids, count}`（`action` 为 `deleted`，`scope` 为所有 ID 共享的 scope，不共享时为空）；未给 ID 与多余参数 MUST 以退出码 2 失败。

#### Scenario: 多 ID 原子删除
- **WHEN** 用户运行 `diffwalk comment delete c1,c2 c3 --as Claude` 且三个 ID 都存在
- **THEN** 三条线程与其消息被删除，输出三行 `<id> deleted`，`--json` 返回 `count: 3` 与对应 `ids`

#### Scenario: 缺失 ID 整批回滚
- **WHEN** 用户运行 `diffwalk comment delete c1 missing --as Claude`
- **THEN** 退出码 1，标准错误指出 `missing` 且整个批次回滚，`c1` 仍存在

### Requirement: comment delete 支持 --all 过滤批量
`diffwalk comment delete --all` SHALL 删除评估范围内匹配 `--status`/`--path`/`--author`/`--text` 过滤条件的全部评论（含 resolved 与 outdated）。`--all` MUST 与显式 ID 互斥、需要可派生范围（outdated 状态未知的显式 `--scope` 以退出码 1 失败）、空值与未知 `--status` 以退出码 2 失败；无匹配时文本输出 `no comments`、`--json` 返回空 `ids` 数组。显式 ID 模式 MUST 拒绝 `--scope`/`--base`/`--head`/`--compare`/`--status`/`--path`/`--author`/`--text`（退出码 2，错误指出仅适用于 `--all`）。

#### Scenario: --all 按过滤删除
- **WHEN** 用户运行 `diffwalk comment delete --all --author Claude --path dir --as Claude`
- **THEN** 仅 `dir` 下作者为 `Claude` 的评论被删除，其他评论保留

#### Scenario: 显式 ID 模式拒绝批量标志
- **WHEN** 用户运行 `diffwalk comment delete c1 --path dir --as Claude` 或 `diffwalk comment delete c1 --status open --as Claude`
- **THEN** 退出码 2，标准错误指出该标志仅适用于 `--all`

### Requirement: comment delete 支持 --dry-run 预览
`diffwalk comment delete` SHALL 接受 `--dry-run`（显式 ID 与 `--all` 两种模式均可）：只校验 ID 存在性或过滤结果并输出将删除的评论，MUST NOT 删除任何评论或更新 scope 活动时间。文本输出 MUST 为每行 `<id> would be deleted by <actor>`；`--json` MUST 输出与正常模式相同形状的对象并附加 `"dryRun": true`（正常模式无此字段）；显式 ID 缺失时 MUST 仍以退出码 1 失败并指出该 ID。

#### Scenario: dry-run 预览
- **WHEN** 用户运行 `diffwalk comment delete c1 --dry-run --as Claude --json`
- **THEN** 输出 `dryRun: true` 与 `ids: [c1]`，数据库中 `c1` 仍存在；文本模式输出 `c1 would be deleted by Claude`

#### Scenario: dry-run 不触碰 scope 活动时间
- **WHEN** 用户对其他范围较新的评论运行 `delete --all --dry-run`
- **THEN** `scopes` 列表中各范围的更新时间保持不变

### Requirement: comment edit 支持 --seq 编辑指定回复消息
`diffwalk comment edit <id> --as NAME --message TEXT|- [--seq N]` SHALL 在给出 `--seq N`（N >= 2）时替换该评论线程中序号为 N 的回复正文，同时保留根消息、其它回复、消息作者与时间、评论 id、锚点与 resolved 状态；不传 `--seq` 或 `--seq 1` MUST 继续保持原有根消息编辑行为。`--seq` 值非正整数、缺值或显式空值 MUST 以退出码 2 失败；`--seq` 大于线程当前消息数时 MUST 以退出码 2 失败并指出该评论没有该序号的消息；评论 id 不存在仍 MUST 以退出码 1 失败并点名该 id。成功时文本输出 MUST 为 `edited <id> (message N, open|resolved)`（N 为本次编辑的消息序号）并刷新消息与范围的更新时间。

#### Scenario: 编辑回复消息
- **WHEN** 评论有一条根消息（ann）和一条回复（Claude），用户运行 `diffwalk comment edit <id> --seq 2 --as Claude --message "fixed typo"`
- **THEN** 回复正文变为 `fixed typo`，根消息、id、锚点与作者不变，退出码 0，输出含 `edited <id>` 与 `(message 2, open)`

#### Scenario: 非法或越界序号
- **WHEN** 用户运行 `diffwalk comment edit <id> --seq 0`、`--seq abc`、`--seq=` 或 `--seq 9`（线程只有 2 条消息）
- **THEN** 均以退出码 2 失败，越界时标准错误说明该评论没有该序号的消息

### Requirement: export 头部 edit 提示含 --seq 选项

`diffwalk comment export`（及 TUI `y` 复制、`comments.md` 副本、Claude 会话发送）复用的 `comment.Format` 范围头 MUST 包含 `edit with: diffwalk comment edit <id> [--seq N] --as Claude --message <text>` 提示行，表明可原地编辑根消息或指定序号的回复消息；其余提示行与正文格式保持不变。

#### Scenario: 导出头部 edit 提示带 --seq
- **WHEN** 用户运行 `diffwalk comment export` 或查看 `.git/diffwalk/comments.md`
- **THEN** 范围头含 `edit with: diffwalk comment edit <id> [--seq N] --as Claude --message <text>` 行

### Requirement: comment edit 与 reply 支持 --json 输出
`diffwalk comment edit` 与 `diffwalk comment reply` SHALL 接受 `--json`，成功时向标准输出输出与 `diffwalk comment show <id> --json` 同构的单个评论对象（包含更新后的全部消息、resolved 状态、`scope` 以及按当前工作树派生的 `outdated`/`outdatedUnknown`），退出码 0；不给 `--json` 时文本输出 MUST 保持不变；`--json` 与参数/查找错误时的退出码 MUST 与文本模式一致。

#### Scenario: edit --json 输出完整线程
- **WHEN** 用户运行 `diffwalk comment edit <id> --as Claude --message "new root" --json`
- **THEN** 输出可解析为评论对象，`id`/`path`/`new`/`old`/`messages`/`resolved`/`scope` 字段齐全，`messages[0].body` 为新正文

#### Scenario: reply --json 输出完整线程
- **WHEN** 用户运行 `diffwalk comment reply <id> --as Claude --message "ok" --resolve --json`
- **THEN** 输出可解析为评论对象，包含新回复且 `resolved` 为 true

### Requirement: comment delete 支持 --seq 删除单条回复消息

`diffwalk comment delete <id> --seq N --as NAME [--dry-run] [--json]` SHALL 删除该评论线程中序号 N（N >= 2）的回复消息，同时保留根消息、其它回复、消息作者与时间、评论 id、锚点与 resolved 状态；删除后剩余消息保持原 seq 不重排，评论与范围的更新时间刷新。成功文本输出 MUST 为 `deleted <id> message N (<K> messages)`（K 为删除后剩余消息数）；`--json` MUST 输出与 `show --json` 同构的删除后评论对象。`--seq` 模式 MUST 与 `--all`、多个 ID 及过滤标志互斥（退出码 2），且 MUST 要求 `--as`；评论 id 不存在 MUST 以退出码 1 失败并点名该 id，消息 seq 不存在 MUST 以退出码 2 失败。

#### Scenario: 删除中间回复
- **WHEN** 线程有根消息与两条回复，运行 `diffwalk comment delete <id> --seq 2 --as Claude`
- **THEN** 退出码 0，文本输出 `deleted <id> message 2 (2 messages)`，根消息与 seq 3 的回复保留，resolved 状态不变

#### Scenario: 删除最后一条回复
- **WHEN** 线程有根消息与一条回复，运行 `diffwalk comment delete <id> --seq 2 --as Claude --json`
- **THEN** 退出码 0，JSON 对象 `messages` 只剩根消息，`id`/`path`/`scope`/`resolved` 字段完整

#### Scenario: 非法与越界 seq
- **WHEN** 用户运行 `delete <id> --seq 1`、`--seq 0`、`--seq abc`、`--seq=` 或 `--seq 9`（线程只有 2 条消息）
- **THEN** 均以退出码 2 失败；`--seq 1` 提示不能删除根消息，越界时标准错误说明该评论没有该序号的消息及当前消息数

#### Scenario: seq 与批量模式互斥
- **WHEN** 用户同时给出 `--seq 2` 与 `--all`、第二个 ID 或 `--path` 过滤
- **THEN** 以退出码 2 失败并说明互斥/仅适用于 `--all`

### Requirement: export 头部含删除消息提示行
`comment.Format` 范围头 MUST 在 `edit with:` 提示后包含 `delete with: diffwalk comment delete <id> --seq N --as Claude` 提示行，表明可删除指定序号的回复消息；其余提示行与正文格式保持不变。

#### Scenario: 导出头部带 delete 提示
- **WHEN** 用户运行 `diffwalk comment export` 或查看 `.git/diffwalk/comments.md`
- **THEN** 范围头含 `delete with: diffwalk comment delete <id> --seq N --as Claude` 行

### Requirement: comment list 与 summary 支持 --jsonl 输出
`diffwalk comment list --jsonl` SHALL 按与 `--json` 相同的过滤与排序顺序（含 `--sort`/`--reverse`），为每条匹配评论向 stdout 输出一行紧凑 JSON，对象字段与 `list --json` 数组元素相同；无匹配时 MUST 输出 0 字节。`diffwalk comment summary --jsonl` SHALL 为每个路径计数输出一行紧凑 JSON（字段 `path`、`total`、`open`、`resolved`、`outdated`），顺序与 `summary --json` 的 `paths` 一致；无路径时 MUST 输出 0 字节。`--jsonl` 与 `--json` 互斥（list 还与 `--count` 互斥），同时给出时 MUST 写 stderr 并以退出码 2 结束。usage 与 README MUST 说明 `--jsonl`。

#### Scenario: list --jsonl 逐行输出与过滤排序
- **WHEN** 当前 scope 有三条评论，运行 `diffwalk comment list --jsonl --sort created`，以及带 `--path` 过滤和 `--reverse`
- **THEN** 每条评论一行紧凑 JSON，字段与 `list --json` 元素一致，顺序与 `--sort`/`--reverse` 相同；过滤结果为空时输出 0 字节

#### Scenario: summary --jsonl 与互斥校验
- **WHEN** 运行 `diffwalk comment summary --jsonl`，或运行 `diffwalk comment list --jsonl --json`、`diffwalk comment list --jsonl --count`、`diffwalk comment summary --jsonl --json`
- **THEN** summary 每个路径一行 `{path,total,open,resolved,outdated}`，顺序与 `summary --json` 的 `paths` 一致；每个互斥组合（含三 flag 同时给出）写 stderr 并退出码 2

### Requirement: comment sessions 子命令列出运行中的 Claude Code 会话

`diffwalk comment sessions [--json] [--match QUERY]` SHALL 复用 Claude Code 会话登记发现逻辑（`$CLAUDE_CONFIG_DIR/sessions`，默认 `~/.claude/sessions`）列出本机运行中的会话，跳过备用池、已退出进程、缺失套接字的记录；文本模式每行 MUST 包含显示名、会话 ID、状态与（经 `~` 缩写）工作目录，不可发送的会话 MUST 标注 `(not sendable)`，无会话时输出 `no running Claude sessions`；`--json` MUST 输出字段 `pid`/`sessionId`/`name`/`cwd`/`status`/`sendable` 的数组（空为 `[]`）；`--match QUERY` SHALL 按现有 `MatchQuery` 规则（名称、目录含 `~` 形式、会话 ID 大小写不敏感子串）过滤；`--match=` 空值与未知标志 MUST 以退出码 2 失败；命令 MUST NOT 启动任何进程或修改数据库。

#### Scenario: 列出会话与过滤
- **WHEN** 登记目录有可发送会话 `alpha` 与不可发送会话 `beta`，用户运行 `diffwalk comment sessions` 后运行 `--match alpha`
- **THEN** 前者列出两行且 `beta` 带 `(not sendable)`，后者只列出 `alpha`，退出码 0

#### Scenario: 无会话与 JSON
- **WHEN** 登记目录为空或不存在，用户运行 `diffwalk comment sessions --json`
- **THEN** 标准输出 `[]`，退出码 0；文本模式输出 `no running Claude sessions`

#### Scenario: 参数错误
- **WHEN** 用户运行 `diffwalk comment sessions --match=` 或带多余位置参数
- **THEN** 以退出码 2 失败并说明

### Requirement: comment send 目标解析与错误处理

`diffwalk comment send --to TARGET [--dry-run] [--json] [--status ...] [--path ...] [--author ...] [--text ...] [--scope KEY] [--base REF] [--head REF] [--compare MODE]` SHALL 按与 `export` 相同的范围推导、过滤与 open 评论集合生成 Markdown 文本，并把 `--to` 解析为当前运行会话：先精确匹配会话 ID，再匹配显示名（大小写不敏感）、会话 ID 前缀或 PID 字符串；`--status` 只接受 `open`（其他值退出码 2）。无匹配 MUST 以退出码 1 失败并列出现有会话；多个匹配 MUST 以退出码 1 失败并点名候选；缺少 `--to`、空值、多余位置参数 MUST 以退出码 2 失败；当前集合没有 open 评论时 MUST 以退出码 1 失败并提示 `no open comments`，且不写副本不发送。

#### Scenario: 目标解析错误
- **WHEN** 用户运行 `diffwalk comment send --to missing` 或 `--to` 同时匹配两个会话
- **THEN** 以退出码 1 失败并在标准错误分别说明无匹配（列出现有会话）或点名多个候选

#### Scenario: 无评论与参数错误
- **WHEN** 当前范围没有 open 评论，或用户省略 `--to`
- **THEN** 前者退出码 1 并提示 `no open comments`（不写副本不连接），后者退出码 2

### Requirement: comment send 投递与输出

真实发送时 `diffwalk comment send` MUST 先原子写 `.git/diffwalk/comments.md` 副本（发送失败仍保留），再经会话本地 Unix 套接字发送 auth 与 user 两帧（复用 `internal/claude` 协议与超时）；会话不可发送或已退出 MUST 以退出码 1 失败并输出原因；显式 `--scope` 使 outdated 状态未知且未传 `--status` 时 MUST 在标准错误警告并跳过 outdated 过滤（与 `export` 一致）。`--dry-run` MUST NOT 写副本或连接套接字。`--json` MUST 输出 `action`（`sent`）/`session`/`sessionId`/`pid`/`copy`/`count`（`--dry-run` 时 `copy` 为空串并附加 `dryRun: true`）；命令 MUST NOT 启动新 Claude 进程或修改评论、范围、标记记录。

#### Scenario: 成功发送并写副本
- **WHEN** 当前范围有 open 评论且运行中会话 `alpha` 的套接字可用，用户运行 `diffwalk comment send --to alpha`
- **THEN** 套接字先收到 auth 帧再收到含导出 Markdown 的 user 帧，`.git/diffwalk/comments.md` 含相同文本，标准输出提示已发送数量与会话，退出码 0

#### Scenario: dry-run 不发送
- **WHEN** 用户运行 `diffwalk comment send --to alpha --dry-run --json`
- **THEN** 输出 `action` 为 `sent`、`dryRun` 为 true、`copy` 为空串且 `count` 为 open 评论数，套接字未收到连接，仓库未生成副本

#### Scenario: 会话不可发送或已退出
- **WHEN** 目标会话缺少令牌或已退出后用户运行 `diffwalk comment send --to <name>`
- **THEN** 以退出码 1 失败并输出可读原因，副本仍保留在 `.git/diffwalk/comments.md`

### Requirement: comment list/export/summary 支持 --since 与 --until

`diffwalk comment list`、`export`、`summary` SHALL 接受带值标志 `--since TIME` 与 `--until TIME`，只保留评论线程创建时间（根评论 `CreatedAt`）位于闭区间 `[since, until]` 内的评论；两个标志可单独或同时使用并与其他过滤标志（`--status`/`--path`/`--author`/`--text`）按 AND 组合；`--count`、`--json`、`--jsonl` 输出集合 MUST 与文本过滤一致；`--since` 晚于 `--until` MUST 返回空结果（`list` 输出 `no comments` 且不输出 stored scopes 提示，`--json` 为 `[]`）而非用法错误；过滤不掉任何评论时 MUST NOT 修改数据库。

#### Scenario: 只列出窗口内的评论
- **WHEN** 范围有三条创建时间分别为 1 小时前、2 小时前、3 天前的评论，用户运行 `diffwalk comment list --since 24h`
- **THEN** 只列出两条窗口内的评论，退出码 0

#### Scenario: 日期边界
- **WHEN** 用户运行 `diffwalk comment list --since 2026-01-01 --until 2026-01-01`
- **THEN** 保留创建时间在 2026-01-01 UTC 当天内的评论，`--until` 日期形式包含当天结束时刻

#### Scenario: 反向窗口
- **WHEN** 用户运行 `diffwalk comment list --since 2027-01-01 --until 2026-01-01`
- **THEN** 输出 `no comments`（`--json` 为 `[]`）退出码 0，不出现 stored scopes 提示

### Requirement: comment 批量写命令按时间过滤且显式 ID 拒绝时间标志

`diffwalk comment resolve --all`、`reopen --all`、`delete --all` SHALL 接受 `--since TIME` 与 `--until TIME`（与 `--status`/`--path`/`--author`/`--text` 按 AND 组合，仅作用于窗口内评论）；显式 ID 模式的 `resolve`/`reopen`/`delete` 与 `delete --seq` MUST 以退出码 2 拒绝 `--since`/`--until` 并说明仅用于 `--all`；`--dry-run` 预览集合与真实执行集合一致；无匹配时沿用原有空结果输出且不修改数据库。

#### Scenario: 批量解决仅窗口内评论
- **WHEN** 范围有一条 3 天前与一条 1 小时前的评论，用户运行 `diffwalk comment resolve --all --since 24h --as Claude`
- **THEN** 只解决 1 小时前的那条，另一条保持 open，退出码 0

#### Scenario: 显式 ID 拒绝时间标志
- **WHEN** 用户运行 `diffwalk comment resolve <id> --since 24h --as Claude` 或 `diffwalk comment delete <id> --seq 1 --until 24h --as Claude`
- **THEN** 以退出码 2 失败并说明 `--since`/`--until` 仅适用于 `--all`

### Requirement: 时间标志的取值格式与错误处理

`--since`/`--until` 取值 MUST 支持：带偏移的 RFC3339（如 `2026-12-30T08:00:00Z`）、UTC 日期 `YYYY-MM-DD`（`--since` 取当天 00:00:00 UTC，`--until` 取当天 23:59:59.999999999 UTC）、相对年龄 `30m`/`2h`/`7d`/`1w`（相对当前时刻往前，1d=24h、1w=7×24h）以及 `now`；零时刻 `0001-01-01T00:00:00Z` 与溢出的相对年龄 MUST 视为非法值；空值 MUST 以退出码 2 失败并说明需要值，其他无法解析的值 MUST 以退出码 2 失败并列出可接受格式；所有命令（`list`/`export`/`summary`/批量写）对非法值 MUST 以退出码 2 失败且不修改数据库。

#### Scenario: 相对年龄与零时刻
- **WHEN** 用户运行 `diffwalk comment list --since 30m` 与 `diffwalk comment list --until 0001-01-01T00:00:00Z`
- **THEN** 前者按当前时刻减 30 分钟过滤成功，后者退出码 2 并说明非法时间

#### Scenario: 非法值与空值
- **WHEN** 用户运行 `diffwalk comment list --since= "--until bogus"`
- **THEN** 空值以退出码 2 失败并说明 `--since` 需要值，非法时间格式以退出码 2 失败并说明可接受的时间格式

### Requirement: diffwalk comment review 复核面板文本输出

`diffwalk comment review [--json] [--status open|resolved|outdated]... [--path PATH]... [--author NAME]... [--text SUBSTR]... [--since TIME] [--until TIME] [--base REF] [--head REF] [--compare MODE]` SHALL 从工作树推导当前范围（与 list/summary/mark 相同的 compare 模式、base 自动检测与忽略规则），一次输出该范围的评论与审阅标记联合视图。范围头四行为 `scope   : <key> (<mr|range>)`、`base    : <label>`、`head    : <label>`、`compare : <two-dot|three-dot>`，其后是评论汇总行与审阅汇总行，再按路径升序输出每个变更文件一行。

#### Scenario: 文本复核面板
- **WHEN** 当前范围有 a.txt（已标记已读）和 b.txt（未读），a.txt 有 1 条 open 评论，用户运行 `diffwalk comment review`
- **THEN** 输出含范围头四行、`comments: 1 (open 1, resolved 0, outdated 0)`、`marks   : 2 files · 1 reviewed · 1 unreviewed · 0 low`，文件行 `reviewed    M  a.txt  comments: 1 open, 0 resolved, 0 outdated` 与 `unreviewed  M  b.txt  comments: 0 open, 0 resolved, 0 outdated`，退出码 0

#### Scenario: 无变更文件
- **WHEN** 当前范围没有变更文件，用户运行 `diffwalk comment review`
- **THEN** 范围头与汇总行（marks 计数全 0）之后文件区输出 `no files`，退出码 0

### Requirement: diffwalk comment review 过滤与文件行语义

`diffwalk comment review` 的过滤参数 MUST 只作用于评论计数，文件行 MUST 始终列出全部变更文件且 reviewed 状态不受过滤影响。comment 汇总 MUST 只统计当前变更文件上的评论（已不在变更列表的文件上的评论不计入），使 `comments.total` 始终等于文件行计数之和。文件行格式 MUST 为 `<reviewed|unreviewed>  <status>  <path>  comments: O open, R resolved, X outdated  bookmarks: N`（低关注文件行尾附 `  low`）；审阅汇总行 MUST 为 `marks   : <files> files · <reviewed> reviewed · <unreviewed> unreviewed · <low> low`；书签汇总行 MUST 为 `bookmarks: <total> (<files> files, <stale> stale)`；评论汇总行 MUST 为 `comments: <total> (open O, resolved R, outdated X)`。

#### Scenario: 过滤只影响评论计数
- **WHEN** 当前范围 a.txt 有 1 条 resolved 评论，用户运行 `diffwalk comment review --status open`
- **THEN** 文件行中 a.txt 的 comments 计数为 `0 open, 0 resolved, 0 outdated`，但 a.txt 仍在文件列表中，reviewed 状态不变

#### Scenario: 文件离开变更列表后不计入
- **WHEN** a.txt 上有评论，随后 a.txt 被还原使 a.txt 不在当前变更列表中，用户运行 `diffwalk comment review --json`
- **THEN** `comments.total` 为 0 且等于各文件行 comments 计数之和，files 中不含 a.txt

#### Scenario: 路径过滤
- **WHEN** 当前范围有 a.txt 和 b.txt 且各有一条 open 评论，用户运行 `diffwalk comment review --path a.txt`
- **THEN** 评论汇总 total 为 1，b.txt 文件行仍在但 comments 计数全 0，a.txt 的 open 计数为 1

### Requirement: diffwalk comment review 的 JSON 输出

`diffwalk comment review --json` MUST 输出一个对象：`scope`/`base`/`head`/`compare`、`comments`（`total`/`open`/`resolved`/`outdated`）、`marks`（`files`/`reviewed`/`unreviewed`/`lowAttention`）、`bookmarks`（`total`/`files`/`stale`）、`files` 数组（每项 `path`/`status`/`added`/`deleted`/`reviewed`/`lowAttention`/`comments{open,resolved,outdated}`/`bookmarks`，按路径升序）；范围无变更文件时 `files` 为 `[]` 且 `marks.files` 为 0；审阅状态 MUST 使用与 TUI/mark 相同的双端 fingerprint 校验，文件内容变化后旧标记不再算已读；`comments.total` MUST 等于过滤后各文件计数之和。

#### Scenario: JSON 字段与计数
- **WHEN** 用户运行 `diffwalk comment review --json`
- **THEN** 输出可解析为 JSON，含 scope/base/head/compare、comments、marks、files，files 每项含 path/status/added/deleted/reviewed/lowAttention 与 comments 三个计数

#### Scenario: 指纹失效后状态变化
- **WHEN** a.txt 被标记已读后内容又被修改，用户运行 `diffwalk comment review --json`
- **THEN** a.txt 的 `reviewed` 为 false，`marks.reviewed` 减少

### Requirement: diffwalk comment review 的错误与只读边界

`diffwalk comment review` MUST 使用与 list/summary 相同的过滤值校验（未知 `--status`、空 `--status`/`--path` 值、空 `--author`/`--text` 值、无效 `--since`/`--until` 值退出码 2），意外位置参数退出码 2，`--scope` 以退出码 2 拒绝；数据库不存在时 MUST 成功输出空评论计数（评论全为 0）而非创建数据库或报错；数据库存在时只读打开，不修改任何评论、范围或标记行。

#### Scenario: 数据库不存在时不建库
- **WHEN** DIFFWALK_HOME 指向空目录，用户运行 `diffwalk comment review` 与 `--json`
- **THEN** 两者均退出 0 且输出中评论计数为 0；DIFFWALK_HOME 仍为空（未创建目录或 diffwalk.db）

#### Scenario: 用法错误
- **WHEN** 用户运行 `diffwalk comment review --scope x`、`diffwalk comment review --status bogus` 或 `diffwalk comment review extra`
- **THEN** 均以退出码 2 失败并写 stderr

### Requirement: comment review --markdown 报告头

`diffwalk comment review --markdown` SHALL 输出 Markdown 复核报告（与 `--json` 互斥，退出码 2），且 MUST 只读。首行标题 `# Review: <repo> — <scope> (<mr|range>)`，随后项目列表依次含 `- base`、`- head`、`- compare`、`- marks: <reviewed>/<files> reviewed (<pct>%)`、`- comments: <total> (open O, resolved R, outdated X)`、`- bookmarks: <total> (<files> files, <stale> stale)`。

#### Scenario: 报告头
- **WHEN** 当前范围有 a.txt（已读）与 b.txt（未读）且 a.txt 有 1 条 open 评论，用户运行 `diffwalk comment review --markdown`
- **THEN** 首行为 `# Review: <repo> — <scope> (mr)`，随后列表含 `- marks: 1/2 reviewed (50%)` 与 `- comments: 1 (open 1, resolved 0, outdated 0)`

### Requirement: comment review --markdown 文件清单小节

Markdown 报告的 `## Files` 小节 MUST 按路径升序列出全部变更文件，每行 `- [x] \`path\` (+A -D)`（A/D 为增删行数）（已读，未读为 `- [ ]`），非 M 状态在路径后附 \`STATUS\`，低关注文件附 `(low)`，该文件有过滤后评论时行尾附 ` — O open, R resolved, X outdated`，有书签时附 ` — N bookmarks`；无变更文件时该小节写 `no files`。过滤参数 MUST 只影响 Comments 小节与评论计数，Files 小节 MUST 始终列全部变更文件。

#### Scenario: Markdown 报告结构
- **WHEN** 当前范围有 a.txt（已读，1 条 open 评论）与 b.txt（未读），用户运行 `diffwalk comment review --markdown`
- **THEN** 输出以 `# Review:` 开头，`- marks: 1/2 reviewed (50%)`、`- comments: 1 (open 1, resolved 0, outdated 0)`，Files 小节 `- [x] \`a.txt\` (+1 -1) — 1 open, 0 resolved, 0 outdated` 与 `- [ ] \`b.txt\` (+1 -1)`，退出码 0

#### Scenario: 过滤不影响文件清单
- **WHEN** 当前范围 a.txt 与 b.txt 均有 open 评论，用户运行 `diffwalk comment review --markdown --path a.txt`
- **THEN** Files 小节仍列出 a.txt 与 b.txt，b.txt 行尾无评论计数，`- comments:` 汇总为 a.txt 的评论数

#### Scenario: 互斥与用法错误
- **WHEN** 用户运行 `diffwalk comment review --markdown --json` 或 `diffwalk comment review --out /tmp/a.md`
- **THEN** 均以退出码 2 失败并写 stderr

### Requirement: comment review --markdown 评论小节

`## Comments` 小节列出过滤后评论，按文件路径与行升序，每条以 `### \`path\` <new:N|old:M> — <open|resolved|outdated>` 开头（锚点带侧别，old/new 同号可分；两侧都有时以 `/` 连接），含作者、引用块消息正文与回复（回复以 `- reply by <author>: <body>` 列出，多行以 ` ↵ ` 连接；无消息行时回退显示根作者与根正文）。无过滤后评论时 MUST 省略 `## Comments` 小节。

#### Scenario: 评论小节内容
- **WHEN** 当前范围 a.txt 第 2 行有一条 open 评论及 Claude 的回复，用户运行 `diffwalk comment review --markdown`
- **THEN** 输出含 `## Comments`、`### \`a.txt\` new:2 — open`、作者名与根正文、`- reply by Claude` 回复行，退出码 0

#### Scenario: 无评论时省略
- **WHEN** 当前范围没有评论，用户运行 `diffwalk comment review --markdown`
- **THEN** 输出含 Files 小节且不含 `## Comments`，退出码 0

### Requirement: comment review --markdown --out 原子写文件

`diffwalk comment review --markdown --out FILE` MUST 将报告原子写入 FILE（自动创建父目录、临时文件+重命名），并在标准输出打印 `exported review to <path>`，退出码 0；写入失败退出码 1 并写 stderr。`--out` 只允许与 `--markdown` 同用（否则退出码 2）；带 `--out` 时不向标准输出写报告正文。

#### Scenario: 写入文件
- **WHEN** 用户运行 `diffwalk comment review --markdown --out nested/review.md`
- **THEN** nested/review.md 被创建（父目录自动创建）且内容以 `# Review:` 开头，stdout 为 `exported review to nested/review.md`，退出码 0

#### Scenario: --out 无 --markdown
- **WHEN** 用户运行 `diffwalk comment review --out nested/review.md`
- **THEN** 以退出码 2 失败，文件不创建

### Requirement: comment review --check 退出码门禁

`diffwalk comment review --check` SHALL 按审阅完成度设置退出码：未读文件数为 0 且未解决评论数（open + outdated，过滤后，含已离开变更列表文件上的评论）为 0 时退出码 0，否则退出码 1；已 resolved 的 outdated 评论仍计入 pending（需 delete 或 move 重新锚定）；输出内容与不带 `--check` 时相同（文本/`--json`/`--markdown` 不改变既有字段或行），只追加以下内容：文本模式在文件行（或 `no files` 行）之后追加一行 `check   : ok`（通过）或 `check   : pending (N unreviewed, M open, K outdated)`（未通过）；`--json` 输出对象增加 `check` 字段 `{ok, unreviewed, open, outdated}`（open/outdated 为门禁计数）。过滤参数只影响 open/outdated 计数，未读文件数 MUST 始终覆盖全部变更文件。命令 MUST 只读。

#### Scenario: 全部已读且无未解决评论通过
- **WHEN** 当前范围全部变更文件已标记已读且没有 open/outdated 评论，用户运行 `diffwalk comment review --check`
- **THEN** 退出码 0，输出末尾含 `check   : ok`；`--json` 中 `check.ok` 为 true、`unreviewed`/`open`/`outdated` 均为 0

#### Scenario: 存在未读文件或未解决评论失败
- **WHEN** 当前范围有 1 个未读文件和 1 条 open 评论，用户运行 `diffwalk comment review --check`
- **THEN** 退出码 1，输出含 `check   : pending (1 unreviewed, 1 open, 0 outdated)`；`--json` 中 `check.ok` 为 false 且计数对应

#### Scenario: outdated 评论计入未解决
- **WHEN** 当前范围全部已读但有一条 outdated 评论，用户运行 `diffwalk comment review --check --json`
- **THEN** 退出码 1，`check.open` 为 0、`check.outdated` 为 1、`check.ok` 为 false

#### Scenario: 离开变更列表的评论仍计入门禁
- **WHEN** a.txt 上有评论，随后 a.txt 被还原离开变更列表且其余文件全部已读，用户运行 `diffwalk comment review --check`
- **THEN** 退出码 1，`check` 计数含该评论（其状态为 outdated 或 open），不会通过

### Requirement: comment review --check 与模式/过滤的交互

`--check` MUST 可与 `--json` 和 `--markdown` 同用，不改变二者的报告正文（Markdown 不追加 check 行，JSON 仅追加 `check` 字段）；不带 `--check` 时文本/JSON/Markdown 输出字节不变。`--check` 为布尔标志，不接受值（`--check=...` 或后跟值仍按既有参数解析规则处理，未知标志退出码 2）。空变更范围（0 文件、0 评论）在 `--check` 下退出码 0；过滤（`--status`/`--path`/`--author`/`--text`/`--since`/`--until`）只作用于 open/outdated 计数，不影响未读文件数。`--check` 只读，数据库不存在时不创建。

#### Scenario: markdown 与 check
- **WHEN** 当前范围全部已读且无评论，用户运行 `diffwalk comment review --check --markdown`
- **THEN** 退出码 0，报告不含 `check` 行

#### Scenario: 空范围通过
- **WHEN** base 与 head 相同（无变更文件），用户运行 `diffwalk comment review --check`
- **THEN** 退出码 0，输出含 `check   : ok`

#### Scenario: 过滤不影响未读文件数
- **WHEN** 有 2 个未读文件和 1 条 open 评论（在 a.txt），用户运行 `diffwalk comment review --check --path b.txt`
- **THEN** 退出码 1，`check.open` 为 0、`check.unreviewed` 为 2

#### Scenario: 不带 --check 时输出不变
- **WHEN** 用户运行 `diffwalk comment review` 与 `diffwalk comment review --json`
- **THEN** 输出不含 `check   :` 行且 JSON 不含 `check` 字段，退出码 0（即使存在未读文件）

### Requirement: comment export --include-patch 附带 diff hunk 上下文

`diffwalk comment export --include-patch` SHALL 在每条评论的引用行与消息之后附带其锚点所在 hunk 的 unified diff 片段（fenced ```diff 代码块）；片段取自当前派生范围的 `FileDiffOpts`（与 TUI 同源）：先在全部 hunk 中找覆盖 new 锚点的 hunk，再找覆盖 old 锚点的 hunk；都找不到时取该文件前至多 3 个 hunk，若还有更多 hunk 则追加 `... (N more hunks)` 行；文件不在当前变更列表或读取 diff 失败时跳过片段。片段 MUST 截断到 60 行，超出时追加 `... (truncated)` 行（恰好 60 行不截断）；`--json` 时每条评论对象增加 `patch` 字段（同片段文本，未开启或无片段时省略）。不带 `--include-patch` 时 Markdown 与 JSON 输出 MUST 逐字节不变；显式 `--scope` 范围无法推导 diff 时 MUST 在 stderr 警告并跳过片段；命令 MUST 只读。

#### Scenario: Markdown 附带 hunk
- **WHEN** 当前范围 a.txt 第 2 行有评论，用户运行 `diffwalk comment export --include-patch`
- **THEN** 输出在该评论消息之后含 ```diff 代码块，块内含 `@@` hunk 头与 `+TWO` 行，退出码 0

#### Scenario: JSON patch 字段
- **WHEN** 用户运行 `diffwalk comment export --json --include-patch`
- **THEN** 评论对象含非空 `patch` 字段；不带 `--include-patch` 时对象无 `patch` 字段且输出与之前一致

#### Scenario: 截断与缺失跳过
- **WHEN** 文件的 diff 超过 60 行或评论所在文件已不在变更列表
- **THEN** 超出部分截断并追加 `... (truncated)`；缺失文件的评论不输出代码块且导出仍然成功

#### Scenario: 显式 scope 无法推导
- **WHEN** 用户运行 `diffwalk comment export --scope master...feature/x --include-patch`
- **THEN** stderr 含警告且输出不含 diff 代码块，退出码 0

### Requirement: comment review 支持 --sort 与 --reverse 文件排序

`diffwalk comment review` SHALL 接受 `--sort KEY` 与 `--reverse`：KEY 为 `path`（默认，路径升序）、`size`（added+deleted 降序）、`added`（added 降序）、`deleted`（deleted 降序）、`status`（状态字母按 A < D < M < R < ? 排序（未跟踪 `?` 最后），平手按路径升序）、`low`（low-attention 文件在前）、`reviewed`（已审阅在前）、`unreviewed`（未审阅在前）或 `comments`（open+resolved+outdated 评论数降序）；平手一律按路径升序，`--reverse` 翻转最终顺序。排序 MUST 作用于文本文件行、`--json` 的 `files` 数组与 `--markdown` 的 `## Files` 清单；`## Comments` 小节仍按路径与行号排序。未知 `--sort` 值 MUST 以退出码 2 失败并列出可用值；默认（不带 `--sort`/`--reverse`）输出 MUST 逐字节不变。

#### Scenario: 按改动量排序
- **WHEN** 当前范围有 a.txt（+1 -1）、b.txt（+5 -0）、pkg/x_test.go（+1 -0），用户运行 `diffwalk comment review --sort size`
- **THEN** 文件行顺序为 b.txt、a.txt、pkg/x_test.go（平手按路径），`--json` 的 `files` 顺序相同

#### Scenario: 反向与状态排序
- **WHEN** 用户运行 `diffwalk comment review --sort path --reverse` 或 `--sort status`
- **THEN** 前者路径倒序；后者按状态字母升序排序且平手按路径

#### Scenario: 未知排序值
- **WHEN** 用户运行 `diffwalk comment review --sort bogus`
- **THEN** 退出码 2，stderr 列出可用 sort 值

### Requirement: comment 只读子命令不创建数据库

`diffwalk comment` 的只读子命令（`list`、`export`、`summary`、`show`、`scopes` 的非 `--prune` 模式）与全部 `--dry-run` 预览（`resolve`/`reopen`/`delete` 含 `--all`、`scopes --prune`、`send`）MUST 以只读方式打开存储：数据库文件不存在时按空数据处理（空列表、空计数、`no comments`/`no stored scopes` 等既有空输出，退出码按既有规则 0；`show` 查不到 id 仍退出 1），MUST NOT 创建 `DIFFWALK_HOME` 目录或 `diffwalk.db`，MUST NOT 写入任何行。写命令（`add`/`reply`/`edit`/`resolve`/`reopen`/`delete` 非 dry-run、`scopes --prune` 非 dry-run）仍以可写方式打开并按需创建数据库。

#### Scenario: 全新环境只读查询不建库
- **WHEN** DIFFWALK_HOME 指向空目录，用户依次运行 `diffwalk comment list`、`comment summary`、`comment export`、`comment scopes`、`comment scopes --json`
- **THEN** 均退出 0 并输出空结果（`no comments`/`0` 计数/`no stored scopes`/`[]`），DIFFWALK_HOME 仍为空且不存在 `diffwalk.db`

#### Scenario: 全部 dry-run 预览不建库
- **WHEN** DIFFWALK_HOME 指向空目录，用户运行 `diffwalk comment resolve --all --dry-run --as Claude`、`reopen --all --dry-run`、`delete --all --dry-run`、`scopes --prune --as Claude --dry-run`、`send --to x --dry-run`
- **THEN** 均不创建 `DIFFWALK_HOME` 或 `diffwalk.db`，输出既有空结果文案

#### Scenario: 损坏的存储报错
- **WHEN** `diffwalk.db` 是损坏文件，用户运行 `diffwalk comment list`/`summary`/`export`/`scopes`
- **THEN** 均以退出码 1 报错并写 stderr，而非输出空数据

#### Scenario: show 与 dry-run 预览
- **WHEN** DIFFWALK_HOME 指向空目录，用户运行 `diffwalk comment show <id>` 或 `diffwalk comment delete <id> --as Claude --dry-run`
- **THEN** 不创建数据库（show 退出 1 并报告 id 不存在；dry-run 退出 1 报告 not found）

#### Scenario: 已有数据库时只读行为不变
- **WHEN** 数据库存在且含评论，用户运行 `diffwalk comment list --json` 与 `comment summary`
- **THEN** 输出与改动前一致（评论、计数与范围信息完整），数据库内容不被修改

#### Scenario: 写命令仍可创建数据库
- **WHEN** DIFFWALK_HOME 指向空目录，用户运行 `diffwalk comment add --path ... --as Claude --message hi`（或 reply/resolve/delete 非 dry-run）
- **THEN** 正常创建数据库并写入（与改动前一致）

### Requirement: comment 只读打开不产生 WAL 伴随文件且损坏时报错

只读打开的数据库若已 checkpoint（同目录无 `-wal` 文件）时 MUST NOT 创建 `-wal`/`-shm` 伴随文件；数据库文件存在但损坏或不可读时，只读子命令（`list`/`export`/`summary`/`show`/`scopes`）MUST 以退出码 1 报错并写 stderr，而非静默输出空数据。

#### Scenario: 无 WAL 伴随文件
- **WHEN** 数据库已 checkpoint（无 `-wal`/`-shm`），用户运行 `diffwalk comment list --json`、`summary`、`scopes --json`、`export`
- **THEN** 均成功且 `-wal`/`-shm` 文件不存在

#### Scenario: 损坏的存储报错
- **WHEN** `diffwalk.db` 是损坏文件，用户运行 `diffwalk comment list`/`summary`/`export`/`scopes`
- **THEN** 均以退出码 1 报错并写 stderr，而非输出空数据

### Requirement: comment review --jsonl 流式输出

`diffwalk comment review --jsonl` SHALL 每行输出一个紧凑 JSON 对象：首行 type 为 `header`（含 scope/base/head/compare、`comments{total,open,resolved,outdated}`、`marks{files,reviewed,unreviewed,lowAttention}`）；随后每个变更文件一行 type 为 `file`（含 path/status/added/deleted/reviewed/lowAttention 与 `comments{open,resolved,outdated}`，顺序与 `--json` 一致）。

#### Scenario: check 末行与退出码
- **WHEN** 存在未审阅文件，运行 `diffwalk comment review --jsonl --check`
- **THEN** 末行 type 为 `check`（含 ok/unreviewed/open/outdated）且 ok 为 false，退出码为 1

#### Scenario: 头行与文件行
- **WHEN** 变更含两个文件，运行 `diffwalk comment review --jsonl`
- **THEN** 共 3 行，首行 type 为 header 且 marks.files 为 2，后两行为 type=file 的文件条目，退出 0

#### Scenario: 互斥标志
- **WHEN** 运行 `diffwalk comment review --jsonl --json` 或 `--jsonl --markdown`
- **THEN** stderr 报错，退出码 2

### Requirement: comment add --stdin 批量 JSONL 导入

`diffwalk comment add --stdin` SHALL 从标准输入读取 JSONL（每行一个 `{"path","new"| "old","message"}` 对象，空行跳过），先解析并校验全部行再批量创建，任一校验、锚点冲突或写入失败时 MUST 不留下部分评论（已创建条目回滚）并以退出码 1 或 2 失败；`--message` 可在行内缺省时作为默认消息，`--message -` MUST 与 `--stdin` 互斥（退出 2），无任何有效行 MUST 以退出码 2 失败。成功时文本每行输出 `added <id> (<path> <loc>, open)`，`--json` 输出 `cliComment` 数组。

#### Scenario: 多行导入
- **WHEN** 标准输入为两行合法 JSONL，运行 `diffwalk comment add --stdin --message "-"` 之外的合法组合
- **THEN** 两条评论均被创建，文本输出两行 added，退出 0

#### Scenario: 行级错误
- **WHEN** 第二行 `new` 为 0 或 path 不在变更集
- **THEN** 以退出码 2 或 1 失败并指明错误，第一行也不写入

#### Scenario: 冲突回滚
- **WHEN** 某行锚点与已有评论冲突
- **THEN** 整批不写入，退出码 1 并报告冲突评论 id 与行号

### Requirement: comment add 支持 --dry-run 预览

`comment add` 与 `comment add --stdin` SHALL 接受 `--dry-run`：执行与真实创建相同的全部校验（actor、目标行可解析、重复锚点与 anchor 冲突），以只读方式打开存储且不创建评论。文本对每条将创建的评论输出 `would add (<path> <loc>, open)`（批量按输入顺序）；`--json` 对单条输出 `id`/时间戳为空、`resolved` 为 false 的预览评论对象、对批量输出按输入顺序的预览对象数组。

#### Scenario: 单条 dry-run 不创建

- **WHEN** 用户运行 `diffwalk comment add --path a.txt --new 1 --as Claude --message hi --dry-run`
- **THEN** 退出码 0，输出 `would add (a.txt new 1, open)` 且存储中没有新评论

#### Scenario: 批量 dry-run 与冲突校验

- **WHEN** 用户运行 `comment add --stdin --dry-run` 提交合法行或含冲突的行
- **THEN** 合法时按输入顺序输出 `would add` 行且不写入；冲突时以退出码 1 失败且不创建任何评论

#### Scenario: JSON 形态

- **WHEN** 用户运行单条或批量 `--dry-run --json`
- **THEN** 分别输出预览评论对象或按输入顺序的对象数组，anchor 与目标行一致，`id` 为空

### Requirement: comment move 支持 --dry-run 预览

`comment move <id>` 与 `comment move --stdin` SHALL 接受 `--dry-run`：完成与真实移动相同的全部校验（actor、comment 存在且属于当前 scope、目标行可解析、重复锚点与 anchor 冲突）但不修改数据库（存储以只读方式打开）。文本输出每个将移动的评论为 `would move <id> (<path> <anchor>)`（批量按输入顺序）；`--json` 对单条输出原评论对象、对批量输出按输入顺序的评论对象数组（anchor 保持旧值，outdated/outdatedUnknown 与 `show --json` 一致）。

#### Scenario: 单条 dry-run 不写入

- **WHEN** 用户运行 `diffwalk comment move <id> --path a.txt --new 2 --as Claude --dry-run`
- **THEN** 输出 `would move <id> (a.txt new 2)` 且数据库中该评论 anchor 不变

#### Scenario: 批量 dry-run 与冲突校验

- **WHEN** 用户运行 `comment move --stdin --dry-run` 提交含未知 id 或目标锚点冲突的行
- **THEN** 以退出码 1 失败且不修改任何评论；全部有效时输出按输入顺序的 `would move` 行

#### Scenario: JSON 形态

- **WHEN** 用户运行单条或批量 `--dry-run --json`
- **THEN** 分别输出原评论对象或按输入顺序的评论对象数组，anchor 为移动前值，outdated 与 `show --json` 一致

### Requirement: comment move --stdin 批量 JSONL 移动锚点

`diffwalk comment move --stdin` SHALL 从标准输入读取 JSONL（每行 `{"id","path","new"|"old"}`，空行跳过），先解析校验全部行再以单个存储事务批量移动，任一校验、scope、冲突或写入失败时 MUST 不留下部分移动并以退出码 1 或 2 失败；`--stdin` MUST 与位置 id、`--path/--new/--old/--scope` 互斥（退出 2），写入事务失败（并发删除等）MUST 整批回滚并在错误中指明输入行号，无有效行 MUST 退出 2，错误 MUST 带 `line N:` 前缀。成功时文本每行输出 `moved <id> (<path> <loc>)`，`--json` 输出 `cliComment` 数组。

#### Scenario: 批量移动成功
- **WHEN** 标准输入为两条合法 JSONL 行，运行 `diffwalk comment move --stdin --as ann`
- **THEN** 两条评论锚点均被更新，文本输出两行 moved，退出 0

#### Scenario: 行级与冲突错误整批拒绝
- **WHEN** 某行重/缺字段、id 重复、目标锚点批内重复、评论不属于当前 scope 或与其它评论锚点冲突
- **THEN** 整批不写入并以退出码 1 或 2 失败并指明行号

#### Scenario: 互斥参数与空输入
- **WHEN** `--stdin` 同时给位置 id 或 `--path/--new/--old/--scope`，或标准输入为空
- **THEN** 以退出码 2 失败

### Requirement: comment list 分页（--limit/--offset）

`diffwalk comment list` SHALL 支持 `--limit N`（最多输出 N 条，N 为正整数）与 `--offset N`（跳过前 N 条，N 为非负整数），在过滤、排序与 `--reverse` 之后对结果切片，并一致作用于文本、`--json`、`--jsonl` 与 `--count` 输出；未给出时 MUST 保持原有输出；非法值（非整数、`--limit 0`、负数）MUST 以退出码 2 失败；分页参数 MUST NOT 改变未分页时可见的排序或过滤结果。

#### Scenario: 分页切片
- **WHEN** 范围有 5 条评论，运行 `diffwalk comment list --limit 2 --offset 1 --json`
- **THEN** 返回按排序后的第 2、3 条共 2 条评论，退出 0

#### Scenario: 与 count 和越界
- **WHEN** 运行 `diffwalk comment list --limit 10 --offset 99 --count`
- **THEN** 输出 `0 comments`，退出 0

#### Scenario: 非法值
- **WHEN** 运行 `diffwalk comment list --limit 0` 或 `--offset -1` 或 `--limit abc`
- **THEN** stderr 报错并以退出码 2 失败

### Requirement: comment reply 与 edit 支持 --dry-run 预览

`comment reply <id>`、`comment reply --stdin`、`comment edit <id>` 与 `comment edit --stdin` SHALL 接受 `--dry-run`：执行与真实写入相同的全部校验（actor、评论存在、消息 seq 存在、空消息拒绝、`--resolve`/`--reopen` 互斥、重复行），以只读方式打开存储且不改动任何评论或消息。文本每条输出 `<id> would reply (message <N>, <status>)` 或 `<id> would be edited (message <N>, <status>)`（批量按输入顺序）；`--json` 输出模拟后的评论对象（单条）或按输入顺序的对象数组（批量），outdated 与 `show --json` 一致。失败 MUST 以与真实写入相同的退出码和 `line N:` 前缀报错且不做任何修改。

#### Scenario: reply dry-run 不写入

- **WHEN** 用户运行 `diffwalk comment reply <id> --as Claude --message ack --resolve --dry-run`
- **THEN** 退出码 0，输出 `<id> would reply (message <N>, resolved)`，线程消息与 resolved 状态不变

#### Scenario: edit dry-run 与校验

- **WHEN** 用户运行 `comment edit <id> --seq 2 --as Claude --message fixed --dry-run`
- **THEN** 退出码 0，输出 `<id> would be edited (message 2, open)`，消息正文不变；缺失消息 seq 时退出码 2 且不修改

#### Scenario: 批量 dry-run

- **WHEN** 用户运行 `reply --stdin --dry-run` 或 `edit --stdin --dry-run` 提交多行
- **THEN** 按输入顺序输出预览行且不写入；任一行缺失评论或 seq 时以退出码 1 失败并带 `line N:`

### Requirement: comment reply --stdin 批量 JSONL 回复

`diffwalk comment reply --stdin` SHALL 从标准输入读取 JSONL（每行 `{"id","message"}`，空行跳过；每行只能含一个 JSON 值，尾部多余内容按非法 JSON 拒绝；`id` 必填、`message` 非空；同一 id 可多行按序追加），校验全部行后以单个存储事务批量追加回复。成功时文本每行输出 `replied to <id> (message N, open|resolved)`，`--json` 输出 `cliComment` 数组（outdated 按当前 work tree 派生，无法派生时 `outdatedUnknown` 为 true）。单条 `comment reply <id> --message ...` 行为不变。

#### Scenario: 批量回复成功
- **WHEN** 标准输入为两条合法 JSONL 行（可含同一 id 重复），运行 `diffwalk comment reply --stdin --as Claude`
- **THEN** 每条评论追加回复（seq 递增），文本输出对应行，退出 0

#### Scenario: resolve 整批生效
- **WHEN** 运行 `diffwalk comment reply --stdin --resolve --as Claude`，标准输入含两条评论
- **THEN** 两条评论追加回复并全部标记 resolved，输出行状态为 resolved，退出 0

### Requirement: comment reply --stdin 校验与回滚

`--stdin` MUST 与位置 id、`--message`（含显式空值如 `--message=`）互斥（退出 2），`--resolve`/`--reopen` 仍互斥且作用于整批，缺少 `--as` 或输入为空 MUST 退出 2，输入错误 MUST 带 `line N:` 前缀退出 2；任一 id 不存在、不属于本仓库或无消息线程（缺少 seq 1 根消息）时 MUST 整批回滚、不留下部分回复，以退出码 1 失败并指明行号。`comment add --stdin` 与 `comment move --stdin` 的行解析同样 MUST 只接受单个 JSON 值并拒绝尾部多余内容，其与显式空值冲突标志（如 `--path=`）MUST 被拒绝（退出 2）。

#### Scenario: 互斥与输入错误
- **WHEN** `--stdin` 同时给位置 id 或 `--message`，或某行缺少 id/空 message、JSON 非法（含一行两个对象或尾部杂项），或标准输入为空
- **THEN** 以退出码 2 失败，输入错误带 `line N:` 前缀

#### Scenario: 缺失 id 整批回滚
- **WHEN** 某行 id 在当前仓库不存在或无消息线程
- **THEN** 不写入任何回复，以退出码 1 失败并指明行号

### Requirement: comment edit --stdin 批量 JSONL 编辑消息

`diffwalk comment edit --stdin` SHALL 从标准输入读取 JSONL（每行 `{"id","seq","message"}`，空行跳过；每行只能含一个 JSON 值，尾部多余内容按非法 JSON 拒绝；`id` 必填、`message` 非空、`seq` 省略时为 1、给出时必须为正整数且显式 `null`/非整数拒绝），校验全部行后以单个存储事务批量替换消息正文，保留评论作者、来源、时间戳与 seq。成功时文本每行输出 `edited <id> (message N, open|resolved)`，`--json` 输出 `cliComment` 数组（outdated 按当前 work tree 派生，无法派生时 `outdatedUnknown` 为 true）。单条 `comment edit <id> [--seq N] --message ...` 行为不变。

#### Scenario: 批量编辑成功
- **WHEN** 标准输入含两行合法 JSONL（一行省略 seq 编辑 root，一行带 seq 编辑回复），运行 `diffwalk comment edit --stdin --as Claude`
- **THEN** 两条消息正文被替换，文本输出对应行，退出 0

#### Scenario: 批内重复与输入错误
- **WHEN** 两行针对同一 `(id, seq)`，或某行缺少 id/空 message/非法 JSON/seq 为非正数、null 或字符串，或 `--stdin` 同时给位置 id、`--message`、`--seq`，或标准输入为空
- **THEN** 以退出码 2 失败，输入/重复错误带 `line N:` 前缀

#### Scenario: 缺失 id 或消息整批回滚
- **WHEN** 某行 id 不存在或该评论没有对应 seq 的消息
- **THEN** 不修改任何消息，以退出码 1 失败并指明行号

### Requirement: comment sessions --match 多词 AND

`diffwalk comment sessions --match QUERY` SHALL 将 QUERY 按空白切分为多个不区分大小写的词并全部匹配（每个词命中会话工作目录含 `~` 形式、显示名或会话 ID 之一）；空或仅空白查询 MUST 等价于不过滤；与 TUI Claude 会话选择页使用同一匹配规则。

#### Scenario: 多词匹配会话
- **WHEN** 会话 `alpha` 目录 `/work/repo`，运行 `diffwalk comment sessions --match "alpha work"`
- **THEN** 该会话保留；运行 `--match "alpha nowhere"` 时无会话输出

### Requirement: comment summary 排序键与 --reverse

`diffwalk comment summary` SHALL 接受 `--sort path|total|open|resolved|outdated|updated`：path（默认，路径升序）、total/open/resolved/outdated（对应计数降序，并列路径升序）、updated（最新更新时间降序，并列路径升序）；并 SHALL 接受 `--reverse` 翻转排好序的最终顺序（含并列）。排序与 `--reverse` MUST 同时作用于文本输出、`--json` 的 `paths` 数组与 `--jsonl` 的行顺序，且 MUST NOT 改变过滤、scope 或计数结果。未知 `--sort` 值或未知标志 MUST 以退出码 2 失败。

#### Scenario: 计数键排序
- **WHEN** 三个文件分别有 open 多、resolved 多、outdated 多的评论，运行 `diffwalk comment summary --sort open` / `--sort resolved` / `--sort outdated`
- **THEN** 各自把对应计数最多的路径排在第一位，并列按路径升序

#### Scenario: reverse 与多格式一致
- **WHEN** 运行 `diffwalk comment summary --sort total --reverse --json`
- **THEN** `paths` 顺序为 `--sort total` 结果的反转，文本与 `--jsonl` 输出同序

#### Scenario: 未知排序值
- **WHEN** 运行 `diffwalk comment summary --sort nope`
- **THEN** 以退出码 2 失败并列出可用值

### Requirement: comment scopes 排序 --sort 与 --reverse

`diffwalk comment scopes` SHALL 接受 `--sort updated|comments|bookmarks|key`：`updated`（默认，最近更新时间降序、并列范围键升序）、`comments`（评论数降序、并列范围键升序）、`key`（范围键升序）；并 SHALL 接受 `--reverse` 翻转排好序的最终顺序（含并列）。排序与 `--reverse` MUST 同时作用于文本输出与 `--json` 数组，且 MUST 可与 `--empty` 过滤组合而不改变过滤语义；`--sort` 或 `--reverse` 与 `--prune` 同时使用 MUST 以退出码 2 失败并说明仅用于列出；未知 `--sort` 值 MUST 以退出码 2 失败并列出可用值，`--sort=` 空值 MUST 以退出码 2 失败并提示该标志需要取值。

#### Scenario: 按评论数排序
- **WHEN** 仓库存在评论数不同的多个范围，用户运行 `diffwalk comment scopes --sort comments`
- **THEN** 文本与 `--json` 均按评论数降序输出，并列按范围键升序

#### Scenario: 按范围键排序并反转
- **WHEN** 用户运行 `diffwalk comment scopes --sort key --reverse`
- **THEN** 文本与 `--json` 均按范围键降序输出，即为 `--sort key` 结果的反转

#### Scenario: 未知排序值与 prune 冲突
- **WHEN** 用户运行 `diffwalk comment scopes --sort nope` 或 `diffwalk comment scopes --prune --as Claude --sort key`
- **THEN** 两者均以退出码 2 失败，前者列出可用值，后者说明排序仅用于列出且不删除任何数据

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

### Requirement: comment summary --by-dir --depth 目录聚合

`diffwalk comment summary --by-dir [--depth N]` SHALL 先把过滤后的评论计数按目录聚合再输出，目录键规则 MUST 与 `stats --by-dir --depth` 一致（根文件归入 `.`，默认 depth 1，取路径前 N 段，段数不足取父目录）。文本每个目录一行 `<dir>  total N · open N · resolved N · outdated N`；`--json` 附加 `byDir:true`、`depth:N` 与 `dirs` 数组（每项 `dir/total/open/resolved/outdated`）且 `paths` 为 `[]`；`--jsonl` 每行一个目录对象；顶层 `counts` 与 scope/base/head/compare 不变。不带 `--by-dir` 时输出 MUST 逐字节不变。

#### Scenario: 目录聚合与深度
- **WHEN** 评论分布在 `a.txt`、`pkg/a.go`、`pkg/sub/b.go`，用户运行 `diffwalk comment summary --by-dir` 与 `--by-dir --depth 2`
- **THEN** depth 1 输出 `.` 与 `pkg` 两行（pkg 汇总两文件计数），depth 2 输出 `pkg` 与 `pkg/sub` 两行，各目录计数之和等于顶层 total

#### Scenario: JSON 形状
- **WHEN** 用户运行 `diffwalk comment summary --by-dir --json`
- **THEN** `byDir` 为 true、`depth` 为 1、`paths` 为 `[]`、`dirs` 含目录计数，`counts` 不变

### Requirement: comment summary --by-dir 排序与参数校验

`--by-dir` 时 `--sort` 作用于目录行：`path`（默认）按目录名升序，`total`/`open`/`resolved`/`outdated` 按计数降序并列按目录名升序，`--reverse` 翻转最终顺序；`--by-dir` 与 `--sort updated` 组合 MUST 以退出码 2 拒绝。`--depth` 仅可与 `--by-dir` 同用（否则退出 2），值必须为正整数（非法值退出 2）。

#### Scenario: 按计数排序并反转
- **WHEN** 用户运行 `diffwalk comment summary --by-dir --sort total` 与 `--by-dir --sort total --reverse`
- **THEN** 前者按目录 total 降序（并列目录名升序），后者为其完全反转

#### Scenario: 参数错误
- **WHEN** 用户运行 `diffwalk comment summary --depth 2`、`--by-dir --depth 0` 或 `--by-dir --sort updated`
- **THEN** 三者均以退出码 2 失败并在 stderr 说明

### Requirement: comment delete --seq 与 --stdin 支持 --dry-run 预览

`comment delete <id> --seq N` 与 `comment delete --stdin` SHALL 接受 `--dry-run`：执行与真实删除相同的全部校验（评论存在、消息 seq 存在、root 消息拒绝、重复行），以只读方式打开存储且不删除任何评论或消息。文本每条输出 `<id> message <N> would be deleted by <actor> (<count> messages)`（整线程行 `<id> would be deleted by <actor>`，批量按输入顺序，`count` 为该线程删除后剩余消息数，同线程多行删除按输入顺序累计）；`--json` 输出当前评论对象或按输入顺序的评论对象数组（整线程预览行的 outdatedUnknown 与真实删除一致为 true）。单条 `--seq` 缺失评论 MUST 以退出码 1 失败、消息 seq 不存在 MUST 以退出码 2 失败；批量任一缺失评论或消息 MUST 以退出码 1 失败并带 `line N:` 前缀；所有失败 MUST NOT 删除任何内容。

#### Scenario: 单条 --seq dry-run 不删除

- **WHEN** 用户运行 `diffwalk comment delete <id> --seq 2 --as Claude --dry-run`
- **THEN** 退出码 0，输出 `<id> message 2 would be deleted by Claude (<count> messages)`，线程消息不变

#### Scenario: 批量 --stdin dry-run 与校验

- **WHEN** 用户运行 `comment delete --stdin --dry-run --as Claude` 提交整线程行与消息行
- **THEN** 合法时按输入顺序输出预览行且不删除；缺失评论或 seq 时退出码 1 并带 `line N:`，任何内容都未删除

### Requirement: comment delete --stdin 批量删除

`diffwalk comment delete --stdin --as NAME [--json]` SHALL 从标准输入读取 JSONL 行（空行跳过）：`{"id":"..."}` 删除整个线程，`{"id":"...","seq":N}`（N>=2）仅删除第 N 条回复消息（保留根消息、其余消息与 resolved 状态）。所有行 MUST 按输入行序在单个事务内执行，任一失败 MUST 回滚整批。文本模式按行输出 `<id> deleted` 或 `deleted <id> message <seq> (<n> messages)`；`--json` 输出每次删除后的评论对象数组（与 reply/edit 批一致）。

#### Scenario: 混合批量删除
- **WHEN** 输入两行 `{"id":"c1"}` 与 `{"id":"c2","seq":2}`，用户运行 `diffwalk comment delete --stdin --as Claude`
- **THEN** c1 整个线程被删除、c2 仅第 2 条消息被删除；文本分别输出 `c1 deleted` 与 `deleted c2 message 2 (N messages)`，退出码 0

#### Scenario: 任一行失败整批回滚
- **WHEN** 第一行删除存在的 c1，第二行 id 不存在或 seq 不存在
- **THEN** 退出码 1，stderr 点名出错行且含 `batch rolled back, nothing deleted`，c1 仍存在

### Requirement: comment delete --stdin 输入校验与标志冲突

`--stdin` 输入行 MUST 通过校验：id 必填；seq 若出现必须为 >=2 的整数（`null`、非整数、`<=1` 拒绝）；重复 `(id, seq)` 行拒绝；空输入退出 2。`--dry-run` 是与 `--stdin` 合法的组合（只读预览）；`--stdin` MUST 与位置 id、`--all`、`--seq` 及 `--status/--path/--author/--text/--scope/--base/--head/--compare/--since/--until` 互斥，缺少 `--as` 或违反互斥均以退出码 2 失败；存储错误（缺失 id、根消息删除、消息不存在）以退出码 1 失败。

#### Scenario: 非法输入
- **WHEN** 输入 `{"id":"c1","seq":1}`、`{"id":"c1","seq":null}`、重复 `{"id":"c1"}` 行或空输入
- **THEN** 均以退出码 2 失败并在 stderr 点名输入行或说明原因

#### Scenario: 冲突标志
- **WHEN** 用户运行 `diffwalk comment delete --stdin c1 --as Claude`、`--stdin --all --as Claude` 或 `--stdin --seq 2 --as Claude`
- **THEN** 均以退出码 2 失败并在 stderr 说明冲突

### Requirement: comment resolve/reopen --stdin 批量状态切换

`diffwalk comment resolve --stdin --as NAME [--dry-run] [--json]` 与 `diffwalk comment reopen --stdin --as NAME [--dry-run] [--json]` SHALL 从标准输入读取 JSONL 行（空行跳过）：`{"id":"..."}` 按子命令语义解决/重开该评论，`{"id":"...","resolve":true|false}` 由行级布尔覆盖（true=解决，false=重开）；按输入行序在单个事务内执行，任一失败 MUST 回滚整批且不修改任何状态。文本模式按行输出 `<id> resolved by <as>` 或 `<id> reopened by <as>`；`--json` 输出更新后的评论对象数组（与 reply/edit/delete 批一致）。

#### Scenario: 混合批量解决与重开
- **WHEN** 输入两行 `{"id":"c1","resolve":true}` 与 `{"id":"c2","resolve":false}`，用户运行 `diffwalk comment resolve --stdin --as Claude`
- **THEN** c1 被解决、c2 被重开；文本分别输出 `c1 resolved by Claude` 与 `c2 reopened by Claude`，退出码 0

#### Scenario: reopen --stdin 默认语义
- **WHEN** 输入 `{"id":"c1"}`，用户运行 `diffwalk comment reopen --stdin --as Claude`
- **THEN** c1 被重开；文本输出 `c1 reopened by Claude`，`--json` 对象 resolved 为 false

#### Scenario: 缺失 id 整批回滚
- **WHEN** 第一行合法、第二行 id 不存在
- **THEN** 退出码 1，stderr 点名输入行且含 `batch rolled back, nothing changed`，第一行目标状态未改变

### Requirement: comment resolve/reopen --stdin 输入校验与标志冲突

`--stdin` 输入行 MUST 通过校验：id 必填；`resolve` 字段若出现必须为布尔值（`null`、字符串、数字拒绝）；重复 id 行拒绝；未知字段拒绝；空输入退出 2。`--dry-run` 是与 `--stdin` 合法的组合（只读预览）；`--stdin` MUST 与位置 id、`--all` 及 `--path/--author/--text/--scope/--base/--head/--compare/--since/--until` 互斥；缺少 `--as` 或违反互斥均以退出码 2 失败。

#### Scenario: 非法输入
- **WHEN** 输入 `{"id":"c1","resolve":"yes"}`、`{"id":"c1","resolve":null}`、重复 `{"id":"c1"}` 行、`{"id":"c1","bogus":1}` 或空输入
- **THEN** 均以退出码 2 失败并在 stderr 点名输入行或说明原因

#### Scenario: 冲突标志
- **WHEN** 用户运行 `diffwalk comment resolve --stdin c1 --as Claude`、`--stdin --all --as Claude` 或 `--stdin --path a.txt --as Claude`
- **THEN** 均以退出码 2 失败并在 stderr 说明冲突

### Requirement: comment resolve/reopen --stdin 支持 --dry-run 预览

`comment resolve --stdin` 与 `comment reopen --stdin` SHALL 接受 `--dry-run`：逐行完成与真实写入相同的解析与校验（id、resolve 布尔、重复 id、全部 id 存在），以只读方式打开存储且不修改任何评论。文本每行输出 `<id> would be resolved|would be reopened by <actor>`（按输入顺序）；`--json` 输出按输入顺序的评论对象数组（outdated 与 `show --json` 一致）。任一 id 缺失 MUST 以退出码 1 失败并带 `line N:` 前缀且不改动任何评论。

#### Scenario: 批量 dry-run 不写入

- **WHEN** 用户运行 `diffwalk comment resolve --stdin --dry-run --as Claude` 提交两条合法行
- **THEN** 退出码 0，文本按输入顺序输出 `would be resolved` 行，评论的 resolved 状态不变

#### Scenario: 缺失 id 失败

- **WHEN** 输入的某行 id 不存在
- **THEN** 退出码 1 且错误带 `line N:`，任何评论都未被修改

### Requirement: comment CLI --status 支持 unresolved

所有接受 `--status` 的 comment 子命令（`list`、`export`、`summary`、`review`、`delete --all`）SHALL 额外接受 `unresolved`（大小写不敏感）：它匹配状态为 open 或 outdated 的评论（outdated 优先于 resolved），并可与其它状态（如 `--status unresolved --status resolved`）组合，三态全覆盖时等价于不过滤。`send` 仍只接受 `--status open`，传入 `unresolved` MUST 以退出码 2 失败并说明仅 open 可发送。未知 `--status` 值以及空值错误文案 MUST 列出 `open, resolved, outdated or unresolved`。`review --check` 的 open/outdated 拆分计数按实际状态计数，不受 `unresolved` 过滤影响。

#### Scenario: list 过滤 unresolved
- **WHEN** 当前范围有 open、resolved、outdated 各一条评论，用户运行 `diffwalk comment list --status unresolved`
- **THEN** 只输出 open 与 outdated 两条，resolved 不出现；`--json` 与文本一致

#### Scenario: 与 resolved 组合等于全量
- **WHEN** 用户运行 `diffwalk comment list --status unresolved --status resolved`
- **THEN** 输出与不带 --status 时相同的全部三条评论

#### Scenario: export/summary/review/delete 的 unresolved
- **WHEN** 用户运行 `diffwalk comment summary --status unresolved`、`comment export --status unresolved`、`comment review --status unresolved` 与 `comment delete --all --status unresolved --as Claude`
- **THEN** 均按 open + outdated 集合统计/导出/删除，resolved 不计入

#### Scenario: send 仍只允许 open 与错误文案
- **WHEN** 用户运行 `diffwalk comment send --to x --status unresolved`、`--status bogus` 或 `--status=`
- **THEN** 三者均以退出码 2 失败，前者说明仅 open 可发送，后两者错误文案列出 open, resolved, outdated or unresolved

### Requirement: comment export --diff 统一 diff 内嵌评论

`diffwalk comment export --diff` SHALL 输出当前范围的原始统一 diff 文本，并在每个被评论的行后追加注释块行 `  >> comment <id> [<status>] <author>: <body>`（多行正文以 ` ↵ ` 连接，outdated 显示 `open (outdated)` 或 `resolved (outdated)`，同一行多条评论按创建顺序逐条输出；锚点行不在任何 hunk 中的评论按创建顺序追加在该文件 diff 之后）。文件按路径升序，hunk 保持 diff 原顺序；纯上下文行按 `(old,new)`、新增行按 `(0,new)`、删除行按 `(old,0)` 锚点匹配（与 TUI 一致）。默认评论集与不带 `--diff` 的默认导出一致（open，排除 outdated），`--status`、`--include-resolved`、`--path`、`--author`、`--text`、`--since`、`--until` 过滤照常适用。

#### Scenario: 内嵌评论块
- **WHEN** a.txt 第 2 行（新增行）有 open 评论，用户运行 `diffwalk comment export --diff`
- **THEN** 输出包含 a.txt 的统一 diff，`+TWO` 行后紧跟 `  >> comment <id> [open] ann: <body>` 行，退出码 0

#### Scenario: 状态过滤与多评论
- **WHEN** 同一行有两条评论（一条 resolved）且用户运行 `--diff --include-resolved` 与 `--diff --status resolved`
- **THEN** 前者在同一行后按创建顺序输出两条注释块，后者只输出 resolved 的那条（状态仍标 resolved）

### Requirement: comment export --diff 互斥与 scope 错误

`--diff` MUST 与 `--json`、`--include-patch`、`--out` 互斥，任一组合以退出码 2 失败；显式 `--scope` 范围下 `--diff` MUST 以退出码 1 失败并在 stderr 说明需要工作树推导的变更集（drop --scope 或改用 --base/--head）。

#### Scenario: 互斥与 scope 错误
- **WHEN** 用户运行 `comment export --diff --json`、`--diff --include-patch`、`--diff --out f` 或 `--diff --scope master...feature`
- **THEN** 前三个退出码 2，最后一个退出码 1 并在 stderr 说明需要工作树推导的变更集

### Requirement: comment review --limit/--offset 文件行分页

`diffwalk comment review` SHALL 接受 `--limit N`（正整数）与 `--offset N`（非负整数），在过滤与 `--sort`/`--reverse` 之后对文件行分页，作用于文本、`--json` `files`、`--jsonl` 文件行与 `--markdown` `## Files`（`## Comments` 不截断）。`marks`/`comments` 计数与 `--check` 结果保持全量；`--json` 与 `--jsonl` header 显式回显 `limit`/`offset`（含 `0`）；越界页空、非法值退出 2。

#### Scenario: 分页不影响计数
- **WHEN** 当前范围 3 个文件，用户运行 `diffwalk comment review --limit 1 --json`
- **THEN** `files` 只有第 1 个文件且 `limit` 为 1，而 `marks.files` 仍为 3、`check` 计数不变

#### Scenario: markdown 清单分页
- **WHEN** 用户运行 `diffwalk comment review --markdown --limit 1`
- **THEN** `## Files` 只列 1 个文件，`## Comments` 仍包含全部评论

#### Scenario: 非法值
- **WHEN** 用户运行 `diffwalk comment review --limit 0` 或 `--offset -1`
- **THEN** 退出码 2 并在 stderr 说明

### Requirement: comment summary 与 comment scopes 支持 --limit/--offset 分页

`diffwalk comment summary` SHALL 接受 `--limit N`/`--offset N`，在过滤、汇总与排序后对路径行（`--by-dir` 时为目录行）分页，作用于文本、`--json` 与 `--jsonl`；计数保持全量，`--json` 显式回显 `limit`/`offset`（含 `0`）。`comment scopes` SHALL 接受两标志，在 `--empty` 与排序后分页（文本/`--json`），与 `--prune` 组合退出 2。两者非法值退出 2，越界页空且退出 0；对已有列表越界分页时文本输出 `no scopes on this page`（`--empty` 加 `empty `）。

#### Scenario: summary 分页不影响总计

- **WHEN** 当前范围有 3 个路径且有评论，用户运行 `diffwalk comment summary --json --limit 1`
- **THEN** `paths` 只有第 1 个路径且回显 `"limit": 1`，`total` 计数仍为全部评论数

#### Scenario: summary --by-dir 与 JSONL 分页

- **WHEN** 用户运行 `diffwalk comment summary --by-dir --limit 1 --jsonl` 与 `diffwalk comment summary --offset 99 --json`
- **THEN** JSONL 只输出第 1 个目录行；越界页 `--json` 的 `paths` 为 `[]`，退出码 0

#### Scenario: scopes 分页与 --prune 冲突

- **WHEN** 用户运行 `diffwalk comment scopes --sort comments --limit 2 --offset 1`、`diffwalk comment scopes --prune --limit 1` 或 `diffwalk comment scopes --offset 99`
- **THEN** 前者返回排序后的第 2、3 个范围；`--prune` 组合退出码 2 并在 stderr 说明；越界页文本输出 `no scopes on this page` 且退出码 0

### Requirement: comment summary --by-author 按作者汇总

`comment summary --by-author` SHALL 按根消息作者（空作者归 `unknown`）聚合 `total`/`open`/`resolved`/`outdated`。文本行为 `<author>  total N · open O · resolved R · outdated X`；`--json` 设 `byAuthor: true` 并输出 `authors`（`paths` 为 `[]`，无 `dirs`）；`--jsonl` 每行一个作者对象。作者行 MUST 遵循过滤、`--sort`/`--reverse` 与 `--limit`/`--offset`（`--json` 回显，含 `0`）；`--by-author` 与 `--by-dir` 互斥，`--sort updated` 与 `--depth` 不适用于它（均退出 2）。

#### Scenario: 按作者聚合计数

- **WHEN** 当前范围有 ann 的 2 条 open、bob 的 1 条 open 和 1 条 resolved、claude 的 1 条 outdated，用户运行 `diffwalk comment summary --by-author`
- **THEN** 每行按作者列出 `total`/`open`/`resolved`/`outdated`，头部 `total:` 仍为 5

#### Scenario: JSON 与 JSONL 形态及分页

- **WHEN** 用户运行 `diffwalk comment summary --by-author --sort open --limit 1 --json` 与 `--by-author --jsonl`
- **THEN** JSON 的 `authors` 只含 open 计数最高的作者并回显 `"limit": 1`，`paths` 为 `[]` 且无 `dirs`；JSONL 每行输出一个作者对象

#### Scenario: 冲突与非法值

- **WHEN** 用户运行 `diffwalk comment summary --by-author --by-dir`、`--by-author --sort updated`、`--by-author --depth 2` 或 `--by-author --limit 0`
- **THEN** 均以退出码 2 失败并在 stderr 说明

### Requirement: comment list --count --json 状态计数

`diffwalk comment list --count --json` SHALL 输出一个 JSON 对象 `{total, open, resolved, outdated, outdatedKnown}`，统计当前过滤与 `--limit`/`--offset` 分页后的条目集合，并与无 `--json` 的 `--count` 总数一致；outdated 状态无法推导（显式 `--scope`，未从工作树推导）时 `outdated` 为 0 且 `outdatedKnown` 为 false（否则 true）。无 `--json` 的 `--count` 文本输出 MUST 保持不变；`--jsonl` 与 `--count` 组合 MUST 仍以退出码 2 拒绝。

#### Scenario: 状态细分计数

- **WHEN** 过滤后有 2 条 open、1 条 resolved、1 条 outdated 评论，用户运行 `diffwalk comment list --count --json`
- **THEN** 输出 `{"total":4,"open":2,"resolved":1,"outdated":1,"outdatedKnown":true}`

#### Scenario: 过滤与分页后的计数

- **WHEN** 用户运行 `diffwalk comment list --count --json --status open` 或 `--count --json --limit 1`
- **THEN** 计数只统计过滤/分页后的条目，且 `total` 等于同参数下文本 `--count` 的数字

#### Scenario: outdated 状态未知与互斥

- **WHEN** 范围不能推导 outdated 状态（显式 `--scope`，任意 key）时运行 `--count --json`，或运行 `--count --jsonl`
- **THEN** 前者 `outdatedKnown` 为 false 且 `outdated` 为 0；后者退出码 2 并在 stderr 说明

### Requirement: comment scopes 与 show 支持 --jsonl 逐条输出

`diffwalk comment scopes --jsonl` SHALL 按排序/过滤/分页后的顺序逐条输出紧凑 JSON 对象（字段与 `--json` 数组元素一致，空结果输出 0 行）；`diffwalk comment show <id>... --jsonl` SHALL 按输入顺序逐条输出 `cliComment` 对象（与 `show --json` 的对象逐字段一致，含 outdated/outdatedUnknown；单个 id 也输出一行对象）。`--jsonl` MUST 与 `--json` 互斥；`scopes --jsonl` 与 `--prune` 互斥（退出码 2）。`show --jsonl` 在任一 id 缺失时 MUST 以退出码 1 失败且不输出部分行。

#### Scenario: scopes 与 show 的 JSONL 一致

- **WHEN** 用户运行 `diffwalk comment scopes --json` 与 `--jsonl`，以及 `diffwalk comment show <id> --json` 与 `--jsonl`
- **THEN** `scopes --jsonl` 每行对象与 `--json` 数组元素按顺序逐字段一致；`show --jsonl` 每行对象与 `show --json` 的对象逐字段一致

#### Scenario: 互斥与失败

- **WHEN** 用户运行 `comment scopes --jsonl --json`、`comment scopes --prune --jsonl --as Claude` 或 `comment show <id> --jsonl --json`
- **THEN** 以退出码 2 失败并说明互斥；`show` 含缺失 id 时以退出码 1 失败且无输出

### Requirement: comment list --sort 支持 unresolved/open/outdated

`diffwalk comment list --sort` SHALL 接受 `unresolved`、`open`、`outdated`：`unresolved` 把未解决（open 与 outdated）排在 resolved 前，`open` 把 open 排最前，`outdated` 把 outdated 排最前，同类按默认 path 顺序（path → line → created → id）作为 tie-break，`--reverse` 反转最终顺序。`open` 与 `outdated` 需要可推导的 outdated 状态，无法推导（如显式 `--scope`）时 MUST 以退出码 1 失败；未知 `--sort` 值 MUST 以退出码 2 失败并列出全部键。

#### Scenario: 未解决优先排序

- **WHEN** 当前范围有 open、outdated、resolved 各一条评论，用户运行 `diffwalk comment list --sort unresolved`
- **THEN** open 与 outdated 排在 resolved 前，open/outdated 之间与 resolved 之后按路径顺序排列

#### Scenario: open/outdated 优先与 --reverse

- **WHEN** 用户运行 `diffwalk comment list --sort open`、`--sort outdated` 或加 `--reverse`
- **THEN** 对应状态的行排在最前，`--reverse` 反转结果；显式 `--scope` 下 `--sort open`/`--sort outdated` 以退出码 1 失败

### Requirement: comment review 与 summary 的未解决优先排序键

`diffwalk comment review --sort` SHALL 额外接受 `open`（文件 open 评论数降序）、`outdated`（文件 outdated 评论数降序）与 `unresolved`（文件 open+outdated 评论数降序），平手按路径升序，`--reverse` 翻转最终顺序，并 MUST 作用于文本、`--json` `files`、`--jsonl` 文件行与 `--markdown` `## Files` 清单；`diffwalk comment summary --sort` SHALL 额外接受 `unresolved`（open+outdated 计数降序，平手路径升序），作用于文本、`--json` `paths` 与 `--jsonl`；`comment review` 无法推导 outdated 状态时，`--sort open`/`outdated`/`unresolved` MUST 以退出码 1 失败（与 `comment list` 一致）；`diffwalk mark list --sort` MUST 以退出码 2 拒绝 `open`/`outdated`/`unresolved` 并说明仅 `comment review` 支持；未知值 MUST 以退出码 2 失败并列出全部可用键。

#### Scenario: review 按未解决评论数排序

- **WHEN** 当前范围有 a.txt（open 1）、b.txt（outdated 2）与 c.txt（无评论），用户运行 `diffwalk comment review --sort open`、`--sort outdated` 与 `--sort unresolved`
- **THEN** `open` 先 a.txt，`outdated` 先 b.txt，`unresolved` 以 open+outdated 总数降序排 b.txt、a.txt、c.txt；`--reverse` 反转，`--json`/`--jsonl`/`--markdown` 同序

#### Scenario: summary 按未解决计数排序

- **WHEN** 两个路径的 open+outdated 计数不同，用户运行 `diffwalk comment summary --sort unresolved`
- **THEN** 未解决计数高的路径排前，平手按路径升序；文本、`--json` 与 `--jsonl` 同序，`--reverse` 反转

#### Scenario: mark list 拒绝评论排序键

- **WHEN** 用户运行 `diffwalk mark list --sort unresolved` 或 `--sort open`
- **THEN** 以退出码 2 失败，stderr 说明仅 `comment review` 支持

### Requirement: comment sessions 支持 --jsonl 逐条输出

`diffwalk comment sessions --jsonl` SHALL 每行输出一个与 `--json` 数组元素逐字段一致的 `cliSession` 紧凑 JSON 对象，顺序与 `--json` 相同（`--match` 过滤同样生效）；无会话时输出为空（不打印 `no running Claude sessions`），退出 0；`--jsonl` 与 `--json` 同时使用 MUST 以退出码 2 失败并说明互斥。

#### Scenario: sessions 逐行输出
- **WHEN** 存在两个匹配会话，用户运行 `diffwalk comment sessions --jsonl` 与 `diffwalk comment sessions --match X --jsonl`
- **THEN** 每行一个可解析的 `cliSession` 对象，`--match` 只输出匹配行；无会话时输出为空

#### Scenario: sessions jsonl 与 json 互斥
- **WHEN** 用户运行 `diffwalk comment sessions --json --jsonl`
- **THEN** 退出码 2，stderr 说明互斥

### Requirement: comment list 与 summary 支持 --sort author

`diffwalk comment list --sort author` SHALL 按根消息作者名（trim 后不区分大小写升序，空白作者视为 `unknown`）排序，并列按默认 path/line/created/id 顺序，`--reverse` 翻转最终顺序，并 MUST 同时作用于文本、`--json`、`--jsonl`；`diffwalk comment summary --sort author` SHALL 按行内根作者（多作者取最小排序键，空白为 `unknown`）升序排序，并列路径升序（`--by-author` 下即按作者名），作用于文本、`--json` `paths` 与 `--jsonl`；未知 `--sort` 值 MUST 以退出码 2 失败并列出全部可用键。

#### Scenario: list 按作者排序
- **WHEN** 当前范围有 ann 与 bob 的评论（bob 多一条且含空白作者评论），用户运行 `diffwalk comment list --sort author`
- **THEN** 按作者名排序（ann、bob、unknown），并列按路径顺序；`--reverse` 完全反转；`--json`/`--jsonl` 同序

#### Scenario: summary 按作者排序
- **WHEN** 两个路径分别有 ann 与 bob 评论，用户运行 `diffwalk comment summary --sort author`
- **THEN** ann 的路径排前，`--by-author` 下按作者名排序，文本与 JSON/JSONL 同序

#### Scenario: 未知排序值
- **WHEN** 用户运行 `diffwalk comment list --sort bogus` 或 `diffwalk comment summary --sort bogus`
- **THEN** 以退出码 2 失败并列出包含 author 的可用键

### Requirement: comment review 支持忽略空白视图

`diffwalk comment review` SHALL 支持 `--ignore-whitespace` 与 `--no-ignore-whitespace`（互斥，同时给出退出码 2），未显式给标志时按 `DIFFWALK_WHITESPACE` 默认；开启时文件行 MUST 只用 `git diff -w` 可见的文件（计数、排序、分页、文本、JSON/JSONL 与 Markdown 清单都基于可见文件），`--json`/`--jsonl` 头行仅生效时带 `ignoreWhitespace: true`。

#### Scenario: review 隐藏仅空白文件
- **WHEN** 当前范围含仅空白改动文件 a.txt 与实质改动文件 b.txt，用户运行 `diffwalk comment review --ignore-whitespace --json`
- **THEN** `files` 只含 b.txt，`marks.files` 为 1，JSON 含 `ignoreWhitespace: true`

#### Scenario: 隐藏文件评论不因忽略空白变 outdated
- **WHEN** 隐藏的仅空白文件 a.txt 上有一条停在原引用行的 open 评论，用户运行 `diffwalk comment review --ignore-whitespace --json`
- **THEN** 文件行不含 a.txt，活动评论计数不把它算作 outdated

#### Scenario: 互斥标志与环境变量默认
- **WHEN** 用户运行 `diffwalk comment review --ignore-whitespace --no-ignore-whitespace`；或 `DIFFWALK_WHITESPACE=1` 运行 `diffwalk comment review --jsonl`
- **THEN** 前者以退出码 2 失败；后者头行带 `ignoreWhitespace: true` 且文件行只含可见文件

### Requirement: comment review --check 计入隐藏文件未解决评论

开启忽略空白视图时，`diffwalk comment review --check` MUST 仍把隐藏的仅空白文件上未解决的 open/outdated 评论算作 pending 并以退出码 1 失败（resolved 不算），与文件已离开变更列表的评论一致；`--markdown` 报告遵循同一退出码。

#### Scenario: check 仍拦截隐藏文件未解决评论
- **WHEN** 隐藏的仅空白文件 a.txt 上有一条 open 评论，用户运行 `diffwalk comment review --ignore-whitespace --check`
- **THEN** 以退出码 1 失败且 `check` 的 open 计数含该评论

### Requirement: 评论概览过滤键位文档与回复过滤一致

keymap 表 MUST 存在 `comments-reload`（`r`，评论概览上下文，提示 `r`/`reload`），`comments-filter` 的说明 MUST 指出过滤覆盖路径、正文（含回复）与作者；README 的 Comments overview 段落与生成过的 keymap 块 MUST 同步（`UPDATE_README=1` 刷新）。

#### Scenario: 键位表与 README 一致
- **WHEN** 运行 `go test ./internal/ui -run TestReadmeKeymapUpToDate` 并查看帮助页评论概览小节
- **THEN** README keymap 块最新且包含 `r` 重载行，`comments-filter` 说明提到回复

#### Scenario: 概览过滤与 CLI 文本过滤语义一致
- **WHEN** 同一范围内线程的回复含关键词，用户分别在概览输入 `/ 关键词` 与运行 `diffwalk comment list --text 关键词`
- **THEN** 两者都把该线程视为命中

### Requirement: comment review 与 mark list 暴露审阅基线

`diffwalk comment review` SHALL 在 `--json` 与 `--jsonl` header 中加入 `baseline` 字段（当前 scope 已记录的审阅基线 commit 的前 8 位，未记录时省略该字段），并在文本输出 `marks` 行之后输出 `baseline: <short>`（未记录时 `baseline: (none)`）；`--markdown` 报告头部在 `- compare:` 行后输出 `- baseline: \`<short>\`` 或 `- baseline: (none)`。`diffwalk mark list --json`（常规列表）SHALL 同样加入 `baseline` 字段（未记录时省略）。文本行布局除此之外 MUST 保持不变。

#### Scenario: 有记录基线时输出短哈希
- **WHEN** 当前 scope 已记录基线 commit `0123456789ab...`，运行 `diffwalk comment review --json`
- **THEN** 输出对象含 `"baseline":"01234567"`，文本输出含 `baseline: 01234567` 行，markdown 头部含 `- baseline: \`01234567\``

#### Scenario: 无记录基线时省略
- **WHEN** 当前 scope 尚未记录基线，运行 `diffwalk comment review --json` 或 `diffwalk mark list --json`
- **THEN** JSON 中不出现 `baseline` 字段；review 文本输出 `baseline: (none)`

### Requirement: comment summary --stale 仅统计 outdated 评论
`diffwalk comment summary --stale` SHALL 仅把当前 scope 中 outdated 的评论计入计数，输出沿用现有
path/`--by-dir`（可与 `--depth N` 组合）/过滤/排序/`--reverse`/分页规则；`--stale` 与 `--by-author`
互斥（exit 2），在 outdated 状态未知（如显式 `--scope` 非派生）时 MUST 报错并以退出码 1 结束。
`--json` 在 stale 模式 MUST 输出 `"stale": true` 且 counts 只反映 outdated 评论。

#### Scenario: stale 模式计数与 --status outdated 一致
- **WHEN** 当前范围既有 open 也有 outdated 评论，运行 `diffwalk comment summary --stale --json`
- **THEN** 输出 `"stale": true`，`counts.total == counts.outdated`，每条 path 行的 open/resolved 为 0

#### Scenario: stale 与 by-author 互斥
- **WHEN** 运行 `diffwalk comment summary --stale --by-author`
- **THEN** 退出码 2 并在 stderr 说明互斥

### Requirement: comment export --exclude-outdated
`diffwalk comment export --exclude-outdated` SHALL 从导出选择中排除所有 outdated 评论，
对文本、`--json`、`--jsonl`、`--diff` 与 `--out` 输出一致生效；与 `--status outdated`
组合 MUST 以退出码 2 拒绝（`--status unresolved` 允许并收窄为 open）；在 outdated 状态
未知（显式 `--scope` 或无法派生）时 MUST 以退出码 1 失败并给出对应提示。

#### Scenario: 排除 outdated
- **WHEN** 当前范围含一个 open、一个 resolved 和一个 outdated 评论，运行
  `diffwalk comment export --status unresolved --exclude-outdated`
- **THEN** 导出只包含 open 评论，outdated 评论不出现

#### Scenario: 与 --status outdated 互斥
- **WHEN** 运行 `diffwalk comment export --status outdated --exclude-outdated`
- **THEN** 退出码 2 并在 stderr 说明互斥

### Requirement: comment scopes --match 过滤与 updatedAt
`diffwalk comment scopes --match QUERY` SHALL 仅保留全部空格分词 term（大小写不敏感）都出现在
scope key、kind 或 mode 中的 scope，可与 `--empty`/`--sort`/`--reverse`/分页/`--json`/`--jsonl`
组合；`--prune --match QUERY` SHALL 把 prune 候选限定为匹配的 scope（命名 key 仍需存在于
匹配结果，否则按未找到处理）。`comment scopes --json` 与 `--jsonl` 每行 SHALL 含 `updatedAt` 字段（RFC3339；
零时间输出空字符串，与既有行为一致）。

#### Scenario: 按关键字过滤
- **WHEN** 存在 scope `master...feature/x`（mr）与 `HEAD~1..HEAD`（range），运行
  `diffwalk comment scopes --match feature --jsonl`
- **THEN** 仅输出包含 `feature` 的 scope 行，每行含 `updatedAt`

#### Scenario: prune 限定
- **WHEN** 两个空 scope 都存在，运行 `diffwalk comment scopes --prune --empty --match feature --dry-run`
- **THEN** 仅匹配 `feature` 的空 scope 出现在候选输出中

### Requirement: comment --path 支持 glob 与目录前缀
comment 子命令的 `--path` MUST 同时支持既有目录/文件前缀匹配（不含 `*`、`?` 且不含
带闭合 `]` 的 `[...]` 字符类的值，`dir` 匹配 `dir` 与 `dir/...`，字面前缀匹配优先）
与 gitignore 风格 glob（语义与 `mark add --path`、`stats --path` 一致：`*`/`?`/`[...]`
单段、`**` 跨段、区分大小写；glob 值每条 flag 是一个整体模式，不按逗号拆分；普通值
仍可按逗号拆分）；多个 `--path` 取并集；非法 glob MUST 在参数校验阶段以退出码 2 失败。

#### Scenario: glob 匹配测试文件
- **WHEN** 存在 `pkg/x_test.go` 与 `pkg/x.go` 的评论，运行 `diffwalk comment list --path '**/*_test.go' --json`
- **THEN** 只返回 `pkg/x_test.go` 的评论

#### Scenario: 前缀匹配保持不变
- **WHEN** 运行 `diffwalk comment list --path pkg --json`
- **THEN** 仍返回 `pkg/` 下全部文件的评论（含 `pkg/x_test.go` 与 `pkg/x.go`）

#### Scenario: 字面方括号目录仍按前缀匹配
- **WHEN** 存在 `app/[slug]/page.tsx` 的评论，运行 `diffwalk comment list --path 'app/[slug]' --json`
- **THEN** 返回该文件的评论（字面前缀优先于字符类解释）

#### Scenario: 非法 glob
- **WHEN** 运行 `diffwalk comment list --path 'pkg/*.go/'`
- **THEN** 退出码 2，stderr 说明非法 --path pattern

### Requirement: comment --text 与 scopes --match 支持 !term 排除
`comment` 子命令中接受 `--text SUBSTR` 的 `list`/`export`/`summary`/`review`/`send`/`resolve --all`/`reopen --all`/`delete --all` SHALL 把以 `!` 开头且 `!` 后至少含一个非 `!` 字符的值作为排除词：线程任意消息正文（不区分大小写）包含该子串即被剔除；其余值为包含词，多包含词之间仍为 OR，包含词与排除词按 AND 组合；仅由 `!` 组成的值（`!`、`!!`）MUST 按字面包含词处理；`!word` 值原样保留（不 trim、不按逗号切分），以空格开头的 `" !word"` 不触发排除。`diffwalk comment scopes --match QUERY` 的空格分词中 `!term` SHALL 排除 key/kind/mode 包含该子串的 scope，其余词仍为 AND 包含，`--prune --match` 同规则；`--text=` 等空值仍以退出码 2 失败。

#### Scenario: --text 排除词
- **WHEN** 评论 A 正文含 `retry`，评论 B 回复含 `retry later` 且含 `WIP`，用户运行 `diffwalk comment list --json --text retry --text '!wip'`
- **THEN** 只列出评论 A，退出码 0

#### Scenario: 纯排除与裸 !
- **WHEN** 用户运行 `diffwalk comment list --json --text '!wip'`，或 `--text '!'` 且某评论正文含 `!`
- **THEN** 前者保留所有不含 `wip` 的线程，后者按字面匹配含 `!` 的线程

#### Scenario: scopes --match 排除
- **WHEN** 存在 scope `master...feature/x` 与 `master...feature/x-old`，用户运行 `diffwalk comment scopes --match 'feature !old' --jsonl`
- **THEN** 只输出 `master...feature/x`


### Requirement: comment review 汇总包含书签
`diffwalk comment review` 的输出（text/--json/--jsonl/markdown）SHALL 包含当前派生 scope 的书签汇总：`bookmarks` 对象 `{total, files, stale}`（total=scope 全部书签数，files=有书签的变更文件数，stale=不在变更集或其 diff 锚点不存在的书签数），每个文件条目 SHALL 带 `bookmarks`（该文件书签数）；无书签时各项为 0；text 汇总行输出 `bookmarks: N (M files, K stale)`，每文件行追加 `bookmarks: N`；review MUST 只读且不创建数据库。

#### Scenario: 汇总与每文件计数
- **WHEN** 当前 scope 在 `a.txt` 有 2 个有效书签、`ghost.txt` 有 1 个 stale 书签，运行 `diffwalk comment review --json`
- **THEN** 输出 `bookmarks: {total:3, files:1, stale:1}`，`a.txt` 文件条目 `bookmarks: 2`，text 输出含 `bookmarks: 3 (1 files, 1 stale)`

### Requirement: comment review --check 计入 stale 书签
`diffwalk comment review --check` SHALL 把 stale 书签计入未决项：`check` 对象带 `staleBookmarks`，stale 书签 > 0 时 `ok=false` 并退出 1，text check 行在末尾追加 `, N stale bookmarks`（为 0 时输出与原格式一致）；无 stale 书签时 check 行为不变。

#### Scenario: stale 书签使 check 失败
- **WHEN** 所有文件已 reviewed 且无 open/outdated 评论，但存在 1 条 stale 书签，运行 `diffwalk comment review --check --json`
- **THEN** `check.ok=false`、`check.staleBookmarks=1`，退出 1

### Requirement: comment review --sort bookmarks
`diffwalk comment review --sort bookmarks` SHALL 按文件书签数降序排序（ties 按 path 升序），`--reverse` 反转；markdown 报告汇总段 SHALL 显示书签汇总，文件行显示书签数；completion 的 review `--sort` 枚举包含 `bookmarks`。

#### Scenario: 按书签数排序
- **WHEN** `a.txt` 有 2 个书签、`b.txt` 有 1 个、`c.txt` 无书签，运行 `diffwalk comment review --sort bookmarks --json`
- **THEN** files 顺序为 a.txt、b.txt、c.txt


### Requirement: comment scopes 统计书签与标记
`diffwalk comment scopes` SHALL 在 JSON/JSONL 输出中带 `bookmarks` 与 `marks` 计数字段，文本行在 scope 有书签时追加 `  N bookmarks`；`--sort bookmarks` 按书签数降序排序（ties 沿用现有规则），completion 的 `scopes --sort` 枚举包含 `bookmarks`。

#### Scenario: scopes 输出书签计数
- **WHEN** 某 scope 有 1 条评论与 2 个书签，运行 `diffwalk comment scopes --json` 与文本输出
- **THEN** JSON 该 scope 含 `bookmarks: 2` 与 `marks: 0`，文本行含 `2 bookmarks`

### Requirement: comment scopes --empty/--prune 保留有书签或标记的 scope
`diffwalk comment scopes --empty` SHALL 只列出无评论且无书签的 scope（仅审阅标记不视为内容，沿用旧语义）；`--prune` SHALL 只删除满足该条件的 scope，存在评论或书签的 scope MUST 被拒绝删除（按位置参数 prune 时报错且整批不删除）。

#### Scenario: 只剩书签的 scope 不视为空
- **WHEN** 一个 scope 没有评论但有一个书签，运行 `diffwalk comment scopes --empty` 或 `--prune --dry-run`
- **THEN** 该 scope 不出现在 empty 列表/不标记为 pruned；删除真正的空 scope 后该 scope 仍保留书签
