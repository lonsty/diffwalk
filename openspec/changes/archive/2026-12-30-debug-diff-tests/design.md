# Design

- `runDebugDiff` 签名：
  ```go
  func runDebugDiff(args []string, stdout, stderr io.Writer, getwd func() (string, error), discover func() (*git.Repository, error)) int
  ```
  内部所有 `fmt.Printf`/`fmt.Println` 改 `fmt.Fprintf(stdout, ...)`；错误 `fmt.Fprintln(stderr, "diffwalk:", ...)` 并 `return 1`；成功 `return 0`。
- 无仓库分支：`dir, err := getwd()` 失败 → stderr + 1；否则 `git.DiscoverRepos(dir)` 列表照旧。
- `parseCompareFlag(args)` 注意：当前 `debugDiff` 先 `git.Discover()` 再 `parseCompareFlag`；保持顺序（无仓库时忽略 `--compare` 解析，与旧行为一致）。
- 测试 helper：在 `main_test.go` 中 `newDebugRepo(t)` 用 `git init -b master` + 两个提交（含 `dir/a.txt`、`docs/x.md`），用 `git mv`/修改产生 modified/renamed/added，写一个 `yarn.lock` 触发内置 low-attention 规则（`.lock`）。
  - `runDebugDiff(args, &out, &errb, os.Getwd, git.Discover)` 直接调用（测试 `chdir` 或注入 `getwd`/`discover` 闭包返回 `git.DiscoverIn`? 检查 git 包是否有 `DiscoverIn(dir)`；若无，用 `os.Chdir` 到临时仓库 + `t.Cleanup` 恢复，或注入 `discover` 返回 `git.Discover` 在当前 cwd——用 `os.Chdir`）。
- 断言：
  - 默认：`repo root : <dir>`、`compare   : two-dot`、`merge-base: <sha>`、`base      : origin/master`?（临时仓库无 origin → `AutoBase` 返回 `master` 或空：确认 `AutoBase` 行为后断言 `files     :` 行与 `ignore    :` 行存在，文件行包含 ` h M yarn.lock` 之类——用 `strings.Contains` 宽松断言结构，不锁死具体数字）。
  - `--compare three-dot` 行；`--compare bogus` → code 1, stderr 含 `unknown compare mode`，stdout 无该文本。
  - base 不存在（`diffwalk --debug-diff nosuchref`）→ code 1，stderr 非空。
  - 非仓库目录：`getwd` 返回 temp dir，`discover` 返回 error → stdout 含 `(none`、`repos     : 0`，code 0。
  - `DIFFWALK_BASE`：设置后不传 args 时 `base` 行显示该值。
