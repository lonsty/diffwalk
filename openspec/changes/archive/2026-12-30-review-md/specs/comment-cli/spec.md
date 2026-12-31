# Spec Delta

## ADDED Requirements

### Requirement: comment review --markdown 报告头

`diffwalk comment review --markdown` SHALL 输出 Markdown 复核报告（与 `--json` 互斥，退出码 2），且 MUST 只读。首行标题 `# Review: <repo> — <scope> (<mr|range>)`，随后项目列表依次含 `- base`、`- head`、`- compare`、`- marks: <reviewed>/<files> reviewed (<pct>%)`、`- comments: <total> (open O, resolved R, outdated X)`。

#### Scenario: 报告头
- **WHEN** 当前范围有 a.txt（已读）与 b.txt（未读）且 a.txt 有 1 条 open 评论，用户运行 `diffwalk comment review --markdown`
- **THEN** 首行为 `# Review: <repo> — <scope> (mr)`，随后列表含 `- marks: 1/2 reviewed (50%)` 与 `- comments: 1 (open 1, resolved 0, outdated 0)`

### Requirement: comment review --markdown 文件清单小节

Markdown 报告的 `## Files` 小节 MUST 按路径升序列出全部变更文件，每行 `- [x] \`path\` (+A -D)`（A/D 为增删行数）（已读，未读为 `- [ ]`），非 M 状态在路径后附 \`STATUS\`，低关注文件附 `(low)`，该文件有过滤后评论时行尾附 ` — O open, R resolved, X outdated`；无变更文件时该小节写 `no files`。过滤参数 MUST 只影响 Comments 小节与评论计数，Files 小节 MUST 始终列全部变更文件。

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
