# Design

## 决策

- `cmd/diffwalk/mark.go`：
  - `cmdSet` 的 flag 解析 value flag 增加 `path`（可重复：用 parseFlagsMulti？
    parseFlags 不收集多值；改为 `parseFlagsMulti(args, []string{...,"path"}, bools, []string{"path"})`，
    其中 `path` 走 multi（逗号切分？路径 pattern 可能含逗号；使用与 --text 一样
    的整值不切分——但 multi 的 text 特判；给 pattern 新增不切分特例或使用
    `--path` 单值仅一次？为一致和简单，采用 repeatable 且逗号切分（pattern
    中逗号罕见）——但会与 name "path" 的既有 --path 语义在 comment CLI 中一致
    (comment --path 是逗号切分)。所以直接借用 multi["path"]。
  - 校验：`--path` 与 `--all`、位置参数路径互斥（exit 2）；`--stdin` 可与
    `--path` 组合（并集）。
  - 匹配函数 `matchMarkGlob(path, pattern string) bool`：将 pattern 按 `/` 分
    节，支持 `**` 匹配任意多节（0+），普通节用 path.Match（含 `*`/`?`/`[...]`）。
    大小写敏感（与 git 一致）。
  - 选择集：`st.files` 中路径匹配任一 pattern 的加入 targets（add 只选未审/
    或全部匹配文件？遵循 selectChanged：add 作用于所有匹配文件，已有 mark 的
    再标记幂等；remove 同样）。
  - 无匹配：非 dry-run 时打印 `no files match <pattern>` 到 stdout 并 exit 0；
    `--json` 输出 action/scope/paths:[]/count:0。
- 测试 `mark_path_filter_test.go`：add --path '*.txt'（匹配根 a.txt）与 'pkg/**'、
  remove --path、--all 互斥、无匹配、--stdin 并集、--json。
