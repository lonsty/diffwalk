# Spec Delta

## ADDED Requirements

### Requirement: 顶层未知选项错误与建议
顶层 `diffwalk` 调用遇到未知的 `-`/`--` 选项时 SHALL 报 diffwalk 自身的错误（`diffwalk: unknown option: <flag>`），MUST 附带 did-you-mean 建议（候选为顶层选项 `-h`、`--help`、`-v`、`--version`、`--compare`、`--debug-diff`、`--json`，至多两个），MUST 以退出码 2 结束并提示 `Run "diffwalk --help" for usage.`，MUST NOT 把该参数当作 base ref 传给 git 或显示 git 的错误/usage；`--` 之后的参数 MUST 作为位置参数（base/head ref）处理；`--json` 仅在 `--debug-diff` 下有效，否则按未知选项报错。`--debug-diff` 分支的未知选项 MUST 报同样的错误。

#### Scenario: 未知短选项
- **WHEN** 用户运行 `diffwalk -V`
- **THEN** 标准错误输出 `diffwalk: unknown option: -V (did you mean -v or --version?)` 与 `Run "diffwalk --help" for usage.`，退出码 2，输出不含 `git diff` 的 usage 文本

#### Scenario: 未知长选项建议
- **WHEN** 用户运行 `diffwalk --versoin` 或 `diffwalk --debg-diff`
- **THEN** 分别提示 `--version` / `--debug-diff` 的建议，退出码 2

#### Scenario: 双横线终止选项
- **WHEN** 用户运行 `diffwalk -- -weird-ref`
- **THEN** `-weird-ref` 作为 base ref 位置参数处理，不报未知选项
