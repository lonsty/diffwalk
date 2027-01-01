# Design

## 决策

- `cmd/diffwalk/comment.go` `cliPathMatches(path string, filters []string) bool`：
  对每个 filter：若 `isGlobPattern(f)`（含 `*`、`?`、`[` 任一字符，或包含 `**` 段）则用
  `matchMarkGlob(path, f)`（先 `validateMarkGlob` 校验，非法在调用前报错）；否则走现有
  `cleanPathFilter` 前缀逻辑。任一 filter 匹配即返回 true（保持"或"语义）。
- 校验 helper `validateCLIPathFilters(sub string, filters []string, stderr io.Writer) bool`：
  逐个 glob filter `validateMarkGlob`，出错 `diffwalk comment <sub>: invalid --path pattern %q: %v`
  返回 false（caller return 2）。在各子命令 `filterCommentsByPath` 调用之前调用一次；
  为避免漏改，在 `filterCommentsByPath` 返回前不能报错（签名不变），所以在解析
  `pf.multi["path"]` 后的统一位置校验——查看各命令共用的校验入口：`validateAuthorFilters`
  旁新增 `validatePathFilters(sub, pf)` 并在所有含 `--path` 的子命令里消费。
- 注意 `--path` 是多值 flag（逗号切分），glob 里含逗号会被切分——维持现状（`comment --path`
  是目录前缀时代就 comma-split，README 已说明）；不为此改行为，文档写明 glob 的 `[a,b]`
  需写成 `[ab]`。spec 中不承诺逗号保留。
- 测试：`cmd/diffwalk/comment_path_glob_test.go`。
