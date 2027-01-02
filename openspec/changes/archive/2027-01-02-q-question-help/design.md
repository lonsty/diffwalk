# Design

## 决策

- 参考：git `git -?` 等价于 `git --help`、less/vim 的 `?` 帮助、多数 GNU 工具把 `-?` 当 `-h`；git 引用名不允许包含 `?`，因此把 `?` 作为顶层位置参数拦截为帮助不会与真实分支冲突。
- `-?` 在 main 的早期选项扫描中与 `-h`/`--help` 同级处理；`?` 在 `parseCompareFlag` 之后、ref 校验之前作为首个位置参数拦截（仅当无其它位置参数时；`diffwalk ? base` 仍按未知子命令报错？——简化：首个位置参数为 `?` 即打印顶层帮助并退出 0）。
- `help ?` 在 `helpCLI.run` 的 topic switch 中与 `help` 分支共用顶层帮助输出；`?` 进入 `helpTopicCandidates()` 与 `helpTopicNames()`，使 `diffwalk help --help` 的 `try:` 提示与 did-you-mean 覆盖它。
- `--debug-diff ?` 不做特殊拦截（调试模式保持参数原义），避免改变机器可读诊断的输入域。

## 边界

- 不改 `--help`/`-h`/`help` 的输出文本与配色（仅在 help 文档补一句 `?` 说明）。
- 不改未知选项/未知子命令报错与退出码。
- 不改 TUI 内的 `?` 帮助覆盖层。
