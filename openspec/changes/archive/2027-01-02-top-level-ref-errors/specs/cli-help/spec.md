# Spec Delta

## MODIFIED Requirements

### Requirement: 首个位置参数非法引用的报错
顶层 `diffwalk` 调用（含 `--debug-diff`）的首个位置参数如果既不是可解析的 git 引用、也不是已知子命令，SHALL 报 `diffwalk: unknown subcommand or ref: "<arg>"`，能匹配到近似子命令时 MUST 附带 ` (did you mean "..."?)`（候选为 `comment`、`mark`、`bookmark`、`ignore`、`stats`、`config`、`doctor`、`completion`、`help`、`version`，至多两个），MUST 以退出码 2 结束并提示 `Run "diffwalk --help" for usage.`；MUST NOT 显示 git 的 `ambiguous argument`/`unknown revision` 报错、git usage 或 `listChanged: error: ambiguous argument`。合法引用、`--` 后的短横线引用与无提交仓库行为见各 Scenario。

#### Scenario: 拼错的子命令
- **WHEN** 用户运行 `diffwalk commet`
- **THEN** 标准错误输出 `diffwalk: unknown subcommand or ref: "commet" (did you mean "comment"?)` 与 `Run "diffwalk --help" for usage.`，退出码 2，输出不含 git 报错或 git usage

#### Scenario: debug-diff 的非法 base
- **WHEN** 用户运行 `diffwalk --debug-diff nosuchref`
- **THEN** 标准错误输出 `diffwalk: unknown subcommand or ref: "nosuchref"` 与帮助提示，退出码 2，不输出 `listChanged: error: ambiguous argument`

#### Scenario: 无近似子命令的非法引用
- **WHEN** 用户运行 `diffwalk zzzzzz`
- **THEN** 只输出 `diffwalk: unknown subcommand or ref: "zzzzzz"` 与帮助提示，不含 `did you mean`，退出码 2

#### Scenario: 存在的分支引用
- **WHEN** 仓库存在名为 `comment` 的分支，用户运行 `diffwalk comment`
- **THEN** 该分支作为 base ref 正常比较，不报错

#### Scenario: 范围与修订表达式
- **WHEN** 首个位置参数是 git 可解析的范围或修订表达式（如 `master..feature`、`HEAD~1`、`HEAD:`）
- **THEN** 视为合法 base ref，不报 `unknown subcommand or ref`

#### Scenario: 双横线后的短横线开头引用
- **WHEN** 仓库存在名为 `-foo` 的分支，用户运行 `diffwalk -- -foo` 或 `diffwalk master -- -foo`
- **THEN** 该引用解析为其 commit hash 后作为 base/head ref 正常比较，不显示 git 的 `invalid option` 报错

#### Scenario: 无提交仓库
- **WHEN** 仓库尚无任何提交，用户运行 `diffwalk HEAD` 或 `diffwalk commet`
- **THEN** 输出 `diffwalk: this repository has no commits yet`，退出码 1

## ADDED Requirements

### Requirement: head 位置参数非法引用的报错
顶层 `diffwalk` 调用（含 `--debug-diff`）的第二个位置参数（head ref）如果不是可解析的单个 commit 引用，SHALL 报 `diffwalk: unknown ref: "<arg>"`，能匹配到近似子命令时 MUST 附带 ` (did you mean "..."?)`，MUST 以退出码 2 结束并提示 `Run "diffwalk --help" for usage.`；MUST NOT 显示 git 的 `ambiguous argument`/`unknown revision` 报错、git usage 或 `listChanged: error: ambiguous argument`。合法 head、空 head、范围 head、短横线 head 与无提交仓库行为见各 Scenario。

#### Scenario: 拼错的 head 引用
- **WHEN** 用户运行 `diffwalk master commet`
- **THEN** 标准错误输出 `diffwalk: unknown ref: "commet" (did you mean "comment"?)` 与 `Run "diffwalk --help" for usage.`，退出码 2，不含 git 报错或 git usage

#### Scenario: debug-diff 的非法 head
- **WHEN** 用户运行 `diffwalk --debug-diff master commet`
- **THEN** 标准错误输出 `diffwalk: unknown ref: "commet"`（带建议）与帮助提示，退出码 2，不输出 `listChanged: error: ambiguous argument`

#### Scenario: 合法 head 引用
- **WHEN** 用户运行 `diffwalk master feature/x` 或 `diffwalk --debug-diff master feature/x`
- **THEN** 正常比较，不报 `unknown ref`；`diffwalk master ""` 的空 head 视为工作树，`diffwalk master feature/x extra` 的额外参数不校验

#### Scenario: head 为范围
- **WHEN** 用户运行 `diffwalk master master..feature/x`
- **THEN** 以 `unknown ref: "master..feature/x"` 报错、退出码 2，不泄露 git 的 usage

#### Scenario: 无提交仓库的 debug-diff
- **WHEN** 仓库尚无提交，用户运行 `diffwalk --debug-diff HEAD`
- **THEN** 输出 `diffwalk: this repository has no commits yet`，退出码 1

#### Scenario: head 无近似候选
- **WHEN** 用户运行 `diffwalk master zzzzzz`
- **THEN** 只输出 `diffwalk: unknown ref: "zzzzzz"` 与帮助提示，不含 `did you mean`，退出码 2
