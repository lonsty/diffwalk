# Design

## 共享指纹

```go
// store.PathFingerprints returns base:head content identifiers for paths,
// matching the UI's review-mark fingerprint.
func PathFingerprints(repo *git.Repository, baseCommit string, head git.Ref, paths []string) map[string]string
```
- 从 `internal/ui/store.go` 移入 `internal/store`（同实现：`repo.Fingerprints(baseCommit, paths)` + `repo.Fingerprints(head.Rev(), paths)`，head.Rev()==baseCommit 时复用）；UI 侧改为调用它。

## CLI (`cmd/diffwalk/mark.go`)

```go
type markCLI struct { stdout, stderr io.Writer; dir string }
func runMarkCLI(args []string) int
```
- 子命令 `list`、`add`、`remove`、`clear`、`help`；未知子命令退出码 2 + usage。
- 范围解析复用 `deriveScope(repo, base, head, compare)`（与 comment.go 同包）；`--scope KEY` 时 `scopeFromFlag`，但无法解析当前变更文件（change list）→ `mark list --scope` 只读数据库标记无法给出文件状态：拒绝 `--scope` 与需要文件列表/指纹的 add/remove/clear（退出码 2 说明 `mark` 需要从工作树推导范围；`list --scope` 同样拒绝）。
- 文件列表：`rules, _ := diff.LoadIgnoreRules(diff.IgnoreConfigPath())`；`files, err := repo.ListChangedOpts(spec.mode, spec.baseRef.Rev(), spec.head.Rev(), rules.Match, false)`；`baseCommit := store.BaselineCommit(...)`；`fps := store.PathFingerprints(repo, baseCommit, spec.head, paths)`；`marked := db.LoadMarks(spec.key, paths, fps)`。
- `list`: flags value `scope base head compare`, bool `json unreviewed reviewed low-attention`；`--reviewed` 与 `--unreviewed` 互斥（2）。items 过滤；文本行 `%s  %c  %s  +%d -%d`（状态字母来自 `FileEntry.Status`，与 `--debug-diff` 一致，`?` 表示 untracked 时用 `FileEntry.Status` 原字母）；low-attention 在行尾追加 `  low`。JSON 结构见 proposal。
- `add`/`remove`: flags value `scope base head compare`, bool `all json dry-run`；位置参数 `PATH...`；校验：`--all` 与位置参数互斥；都没有 → 2；每个位置参数必须是 `files` 中存在的 Path（不存在 → stderr 点名 + 2，不写库）；`--all` 选全部变更文件。
  - add：`reviewed := map[string]bool{}` 仅选中路径为 true；`removed` 空；调用 `db.SaveMarks(spec.key, modeString, kind, baseCommit, reviewed, nil, selected, fps)`（只写选中路径）。
  - remove：`reviewed` 空；`removed = selected`；`db.SaveMarks(..., map[string]bool{}, selected, nil, fps)`。
  - dry-run 不调用 SaveMarks。
  - 文本每行：add 非 dry `path reviewed`、dry `path would be reviewed`；remove 非 dry `path unreviewed`、dry `path would be unmarked`；`--json` `{action, scope, paths, count, dryRun?}`（action `marked`/`unmarked`；保存无错误时返回 0；SaveMarks 无错误返回——store.SaveMarks 当前不返回 error，保持现状）。
- `clear`: flags 同 remove 但无位置参数与 `--all`；选中全部变更文件进 removed；输出等同 remove 文本；JSON action `unmarked`。
- 退出码：成功 0；参数/路径错误 2；范围推导失败或 DB 打开失败 1。

## 测试

- `cmd/diffwalk/mark_test.go` 用 `newCLIRepo` 风格临时仓库（复刻 cliRepo：master + feature/x 改 a.txt、b.txt）：list 初始全部 unreviewed；`mark add a.txt` 后 list 显示 reviewed 且 `--json` 字段；`mark add --all`；`mark remove a.txt`；`mark clear`；`--dry-run` 不写库；不存在路径退出码 2；`--all` 与路径互斥；低关注过滤（加 `x_test.go`）；修改文件后指纹失效标记自动回到 unreviewed；`--scope` 被拒绝退出码 2。
