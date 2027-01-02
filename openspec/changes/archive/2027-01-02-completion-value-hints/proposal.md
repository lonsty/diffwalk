# Proposal: 补全脚本的值型选项取值补全

## 背景

三种 shell 的补全脚本（`completion bash|zsh|fish`）只为顶层 `--compare` 与少数子命令（`stats`、`comment summary`、`comment review`）提供了值型选项的取值补全；其余子命令的 `--sort`、`--status`、`--source`、`--compare` 等在补全时只给平铺标志列表，用户输入 `--sort <TAB>` 不会看到合法取值，zsh 中 `--sort=...` 与子命令标志混在同一 compadd 列表中。成熟 CLI（kubectl、git、cobra 生成的补全）在输入值型选项后只补全该选项的合法取值。

## 目标

- 把补全元数据改为按子命令声明每个值型选项的取值（而非混写 `flag(a|b)`），据此为 bash、zsh、fish 三种 shell 一致地生成：
  - 前一个词是值型选项（带 hint）时，只补全该选项的取值词（如 `comment list --sort <TAB>` 只给 sort 取值，`--status <TAB>` 只给状态取值，`--compare <TAB>` 只给 two-dot/three-dot）；
  - 前一个词是无固定取值的值型选项（如 `--path`、`--base`、`--limit`）时，不补全标志词（交由文件补全/留空）；
  - 否则补全该子命令的标志词列表；
  - zsh 仍以 `--` 保护连字符开头词，去掉把取值词混入标志列表的重复。
- 去掉 `mark list --path` 的特判（统一由“前一个词是值型选项”规则覆盖，且 `comment export --path`、`stats --path` 等同样受益）。
- 补全覆盖检查：新增测试验证 `--sort`/`--status`/`--compare`/`--source` 在三个 shell 的脚本中都生成“前词为该选项 → 仅取值”规则，且 `bash -n`/`zsh -n` 语法通过；README 与 `completion --help` 说明更新。

## 非目标

- 不改各 CLI 的参数解析语义；不做动态补全（分支名、路径列表）；不改 fish 之外的 shell（powershell 等）。
