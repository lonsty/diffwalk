# Design

- `cmdResolve` 的 `parseFlagsMulti` multi 标志加 `"path"`；空值校验与 `list`/`export` 相同（`__seen_path` 且 multi 空 → 退出码 2）。
- 非 `--all` 模式：`--path` 加入“仅适用于 --all”的拒绝列表（`scope/base/head/compare/path`）。
- `cmdResolveAll`：在收集 `ids` 时对 `comments` 先调用 `filterCommentsByPath(comments, pf.multi["path"])`（复用现有函数与归一化）再筛选 open/resolved 非 outdated。
- 测试：在 `TestCommentCLIResolveManyAndAll` 旁新增 `TestCommentCLIBulkResolvePathFilter`，两个路径的 multiple threads，验证 `--path dir` 只解决/重开该目录评论、`--path a.txt,dir`、归一化 `dir/`/`./dir`、无匹配 `no open comments` 不改库、`--path=` 与显式 ID + `--path` 退出码 2、JSON count/ids 一致。

- 评审修正：显式 ID 模式的 flag 组合校验先于空值/缺 ID 校验（`resolve id --path=`、`resolve --path dir` 均提示 `--path only applies with --all`）；`cleanPathFilter` 将 `.` 归一化为空（修复既有注释与行为不一致）；测试补 `reopen --all --path missing.go` 文本/JSON 与 `reopen --json --path dir`。
