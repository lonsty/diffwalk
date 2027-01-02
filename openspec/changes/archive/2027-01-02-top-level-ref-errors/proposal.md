# Proposal

## Why

第 7/8 轮已把顶层“未知选项”和“首个位置参数不是合法 ref”改成 diffwalk 自身错误，但：
- 第二个位置参数（`head-ref`，如 `diffwalk master commet`）和 `diffwalk --debug-diff master commet` 中的非法 ref 仍会把 git 的 `ambiguous argument 'commet': unknown revision ...` 及其用法提示直接打到 stderr/stdout；
- `diffwalk --debug-diff nosuchref` 的非法 base 也泄露 git 的 `ambiguous argument`；
- 首个位置参数拼错子命令时只有 “未知 ref” 型报错，而 head 位置完全没有校验。

成熟 CLI（git 自身、gh、lazygit、cargo）会统一校验位置参数并报自己的 “unknown revision/ref” 类错误，而不是让底层命令用法提示泄露给用户。

## What Changes

- 顶层启动与 `--debug-diff` 都校验全部位置参数（base 和 head）：
  - 首个位置参数维持既有 `unknown subcommand or ref: "<arg>"`（带近似子命令建议）；
  - head 位置参数（第二个）报 `unknown ref: "<arg>"`（能匹配到近似子命令/关键字时附 `did you mean "..."?`），并附 `Run "diffwalk --help" for usage.`，退出码 2；
  - `--debug-diff` 对非法 base/head 同样返回 diffwalk 自身错误与退出码 2，不再输出 git 的 `ambiguous argument` 或 `listChanged: error: ambiguous argument ...`。
- 合法引用（分支、标签、范围、修订表达式、`--` 后的短横线开头 ref）行为不变；无提交仓库仍先报 `this repository has no commits yet`。
- 更新测试、README 与 `cli-help` spec。

## Impact

只影响非法位置参数（base/head）的报错来源与退出码；合法引用的比较、TUI 启动与 `--debug-diff` 正常输出不变。
