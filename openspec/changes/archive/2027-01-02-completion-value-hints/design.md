# Design

## 决策

- `cmd/diffwalk/completion.go` 数据结构：
  - 新增 `completionOpt{name string, values []string, takesValue bool}` 与 `completionGroup.subOpts map[string][]completionOpt`（替换原 `subFlags map[string][]string`）；`completionTopOpts []completionOpt` 替换 `completionTopFlags`。
  - 有固定取值的选项 `values` 非空（`--sort`、`--status`、`--compare`、`--source`）；无固定取值但吃值的选项 `takesValue: true`（`--path`、`--base`、`--head`、`--limit`、`--offset`、`--depth`、`--author`、`--text`、`--since`、`--until`、`--scope`、`--out`、`--match`、`--to`、`--as`、`--message`、`--seq`、`--new`、`--old`）；其余为布尔标志。
  - 派生辅助：`optWords()`（标志词）、`optWithValues()`（`--sort=path` 形式）、`valueOpts()`（值型选项列表）。
- 生成器统一从声明表派生：
  - bash：子命令 case 分支前生成 `case "$prev" in --sort) COMPREPLY=( $(compgen -W "..." -- "${cur}") ) ;; --path|...) ;; esac; return 0;` 形式；顶层 `--compare` 同样处理。
  - zsh：子命令 `case "${words[CURRENT-1]}" in` 分支内给出值型选项的取值 `compadd -- ...`（无固定取值的 `return`），其余情况 `compadd --` 仅标志词；删除把取值词与 `--sort=value` 混在标志列表的旧写法（保留 `=` 形式或按需保留，但避免重复）。
  - fish：对每个有固定取值的值型选项生成 `complete -c diffwalk -n '...; and __fish_prev_arg_in --sort' -l sort -a '...'`；`not __fish_prev_arg_in <所有值型选项>` 条件加在子命令标志规则上；移除 `comment summary` / `comment review` 手写块，改由统一循环生成。
- 测试：`cmd/diffwalk/completion_test.go` 新增：
  - 每个 shell 的脚本对 `comment list --sort` 生成仅取值规则（脚本含 `--sort)` / `__fish_prev_arg_in --sort` / `compadd -- 'path' ...`）；
  - `--path` 等无固定取值选项在前词位置被跳过（bash 的 `--path|--base` case 分支、zsh 的 `--path) return`、fish 的 `not __fish_prev_arg_in` 含 `--path`）；
  - 输出脚本中不含重复取值词（例如 \`open\` 在 `comment:list` 标志列表中出现一次）；
  - 通过 `bash -n` 与 `zsh -n` 语法检查（解释器不存在时 `t.Skip`）。
- README 的 Shell completion 段与 `completionUsage` 增补说明：值型选项后补全其合法取值（`--sort`、`--status`、`--source`、`--compare`）。
