# Spec Delta

## ADDED Requirements

### Requirement: 首个位置参数非法引用的报错
顶层 `diffwalk` 调用的第一个位置参数（base ref）如果既不是可解析的 git 引用、也不是已知子命令，SHALL 报 diffwalk 自身的错误 `diffwalk: unknown subcommand or ref: "<arg>"`（能匹配到近似子命令时附带 ` (did you mean "..."?)`，候选为 `comment`、`mark`、`bookmark`、`ignore`、`stats`、`config`、`doctor`、`completion`、`help`、`version`，至多两个），MUST 以退出码 2 结束并提示 `Run "diffwalk --help" for usage.`，MUST NOT 显示 git 的 `ambiguous argument`/`unknown revision` 报错或 git 的 usage 提示；与子命令同名但确实存在的分支/标签 MUST 仍作为合法的 base ref 接受。

#### Scenario: 拼错的子命令
- **WHEN** 用户运行 `diffwalk commet`
- **THEN** 标准错误输出 `diffwalk: unknown subcommand or ref: "commet" (did you mean "comment"?)` 与 `Run "diffwalk --help" for usage.`，退出码 2，输出不含 git 报错或 git usage

#### Scenario: 无近似子命令的非法引用
- **WHEN** 用户运行 `diffwalk zzzzzz`
- **THEN** 只输出 `diffwalk: unknown subcommand or ref: "zzzzzz"` 与帮助提示，退出码 2

#### Scenario: 存在的分支引用
- **WHEN** 仓库存在名为 `comment` 的分支，用户运行 `diffwalk comment`
- **THEN** 该分支作为 base ref 正常比较，不报错

#### Scenario: 范围与修订表达式
- **WHEN** 首个位置参数是 git 可解析的范围或修订表达式（如 `master..feature`、`HEAD~1`、`HEAD:`）
- **THEN** 视为合法 base ref，不报 `unknown subcommand or ref`

#### Scenario: 双横线后的短横线开头引用
- **WHEN** 仓库存在名为 `-foo` 的分支，用户运行 `diffwalk -- -foo`
- **THEN** 该引用解析为其 commit hash 后作为 base ref 正常比较，不显示 git 的 `invalid option` 报错

#### Scenario: 无提交仓库
- **WHEN** 仓库尚无任何提交，用户运行 `diffwalk HEAD` 或 `diffwalk commet`
- **THEN** 输出 `diffwalk: this repository has no commits yet`，退出码 1
