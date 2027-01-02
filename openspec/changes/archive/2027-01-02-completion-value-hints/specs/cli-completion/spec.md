# Spec Delta

## ADDED Requirements

### Requirement: 补全脚本按值型选项补全合法取值
三种 shell 的补全脚本 SHALL 在光标前一个词为值型选项时只补全该选项的合法取值或保持空白：有固定取值的选项（顶层与子命令的 `--compare`、`--status`、`--sort`、`--source` 等）MUST 只给出该选项自己的取值词，不得混入子命令标志词或其他选项的取值；无固定取值的值型选项（如 `--path`、`--base`、`--head`、`--limit`、`--offset`、`--depth`、`--author`、`--text`、`--since`、`--until`、`--scope`、`--out`、`--match`、`--to`、`--as`、`--message`、`--seq`、`--new`、`--old`）MUST NOT 再补全标志词；其余位置补全该子命令的标志词。筛选条件与生成脚本 MUST 由同一份声明表派生，不按子命令硬编码特判。生成脚本 MUST 通过 `bash -n` 与 `zsh -n` 语法检查。

#### Scenario: --sort 后只给排序取值
- **WHEN** 用户在 bash、zsh 或 fish 中停留在 `diffwalk comment list --sort ` 后的光标位置
- **THEN** 候选仅为 `path line created updated status replies author unresolved open outdated`，不含标志词

#### Scenario: --status 后只给状态取值
- **WHEN** 用户停留在 `diffwalk comment list --status `、`diffwalk comment export --status ` 或 `diffwalk comment send --status ` 后的光标位置
- **THEN** 前两者候选为 `open resolved outdated unresolved`，`send` 只给 `open`

#### Scenario: 自由值选项后不补标志词
- **WHEN** 用户停留在 `diffwalk comment list --path ` 或 `diffwalk mark list --path ` 后的光标位置
- **THEN** 不补全任何标志词，交由文件补全或留空

#### Scenario: 语法有效
- **WHEN** 生成 bash 与 zsh 补全脚本并运行 `bash -n` 与 `zsh -n`
- **THEN** 语法检查通过（退出码 0）
