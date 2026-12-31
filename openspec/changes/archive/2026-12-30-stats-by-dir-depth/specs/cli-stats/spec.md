# Spec Delta

## ADDED Requirements

### Requirement: stats --by-dir 分组深度与 low 排序

`diffwalk stats --by-dir` SHALL 接受 `--depth N`（正整数，默认 1）按路径前 N 段分组，目录名以 `/` 连接，路径段数不足时归入其实际父目录，根文件归入 `.`；默认深度 1 行为不变。`--depth` 不带 `--by-dir`、非正整数或空值 MUST 以退出码 2 失败。`--sort` 接受值 MUST 增加 `low`（按 `lowAttention` 降序，并列按目录名升序），`--reverse` 翻转最终顺序；深度分组与 `low` 排序同时作用于文本表格与 `--json` 的 `dirs` 数组。

#### Scenario: 深度分组
- **WHEN** 变更集含 `internal/ui/a.go`、`internal/ui/sub/b.go`、`internal/git/c.go` 与根文件 `main.go`，运行 `diffwalk stats --by-dir --depth 2 --json`
- **THEN** `dirs` 含 `internal/ui`、`internal/git` 与 `.` 三行，文件计数之和等于总数

#### Scenario: 非法 depth 与组合
- **WHEN** 运行 `diffwalk stats --depth 2`（无 `--by-dir`）或 `diffwalk stats --by-dir --depth 0` / `--depth abc` / `--depth=`
- **THEN** 以退出码 2 失败并输出错误信息

#### Scenario: low 排序
- **WHEN** 运行 `diffwalk stats --by-dir --sort low` 与 `--reverse`
- **THEN** 文本表格与 JSON `dirs` 按 `lowAttention` 降序（并列按目录名升序）排列，`--reverse` 翻转顺序
