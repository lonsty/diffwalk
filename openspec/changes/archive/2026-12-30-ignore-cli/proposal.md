# Proposal: 新增 diffwalk ignore 子命令（check / rules / path / init）

## Why

低关注文件规则（内置默认 + `$XDG_CONFIG_HOME/diffwalk/ignore`）目前只能在 TUI 里以 `a` 切换或 `I` 生成，脚本/agent 无法在不启动 TUI 的情况下回答"这个文件为什么被隐藏"、"我的 ignore 规则解析后生效了哪些"、"帮我把默认配置写出来"。`git check-ignore -v` 是该类工具的事实标准（报告命中的规则行与来源），`diffwalk --debug-diff` 只显示文件是否被标为 `h`，不显示依据哪一行规则；`diffwalk ignore` 把同一套 `internal/diff` 规则引擎暴露为可脚本化的只读接口与配置引导命令。

## What Changes

- `internal/diff/ignore.go`：`ignoreRule` 记录来源行号与原始模式文本（`line int`、`text string`）；新增 `IgnoreRuleInfo{Line, Pattern, Negate, DirOnly, Anchored}`、`IgnoreMatch{Line, Pattern, Negate}` 与 `(*IgnoreRules).Rules() []IgnoreRuleInfo`、`(*IgnoreRules).MatchInfo(p string) (IgnoreMatch, bool)`（`ok` 表示是否有规则命中，`Negate` 表示最终由否定规则排除；`Match` 复用同一逻辑保持结果一致）。
- 新增 `cmd/diffwalk/ignore.go` 与子命令分派（`diffwalk ignore ...`，与 `comment` 一样在 TUI flag 解析前分派）：
  - `diffwalk ignore check PATH... [--json]`：把每个 PATH（相对当前目录或仓库根、也接受仓库内绝对路径）归一化为仓库相对路径后判定低关注状态；文本每行 `<path>  low-attention  line N: <pattern>` 或 `<path>  normal`（被 `!` 否定命中时标 `not low-attention  line N: <pattern>`）；`--json` 输出数组 `{path, lowAttention, matched, line?, pattern?, source}`；退出码 0 表示至少一个路径是低关注，1 表示没有（与 `git check-ignore` 一致），路径在仓库外或参数错误退出码 2 并在 stderr 说明；不修改任何文件。
  - `diffwalk ignore rules [--json]`：列出生效规则（用户文件存在时为文件规则并标 `source: "file"` 与路径，否则内置默认 `source: "default"`），文本 `N: <pattern>`（按行号），`--json` 输出 `{source, path, exists, rules:[{line, pattern, negate, dirOnly, anchored}]}`。
  - `diffwalk ignore path [--json]`：打印忽略配置路径、是否存在、来源（text 三行，`--json` `{path, exists, source}`）。
  - `diffwalk ignore init`：把带注释的默认规则写入全局忽略配置（复用 `diff.WriteDefaultIgnoreFile`，已存在时不覆盖并以退出码 1 报告路径）；成功后打印写入路径。
- `cmd/diffwalk/main.go` usage 增加 `ignore` 子命令行；README 新增 `## Ignore CLI` 小节。
- 测试 `internal/diff/ignore_test.go` 增加规则来源行号/`MatchInfo`/否定命中用例；`cmd/diffwalk/ignore_test.go` 覆盖 check 文本/JSON/否定/退出码/相对与绝对路径/仓库外路径、rules 文件与默认来源、path、init 写入与已存在拒绝。

## Assumptions

- `diffwalk ignore check` 的仓库从当前目录向上发现（与 `--debug-diff` 一致）；PATH 为相对路径时先按当前工作目录拼接再相对仓库根，若落到仓库外则报错退出码 2。
- 退出码语义与 `git check-ignore` 对齐：0 = 至少一个匹配，1 = 没有任何低关注匹配；仓库外调用报错退出码 1（与 `--debug-diff` 一致）。
