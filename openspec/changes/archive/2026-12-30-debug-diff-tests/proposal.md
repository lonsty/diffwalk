# Proposal: `diffwalk --debug-diff` 抽取为可测试函数并补齐测试

## Why

`--debug-diff` 是仓库里唯一在无终端环境下回答“变更列表为空还是渲染失败/引用解析成了什么/忽略规则读到了哪里”的诊断入口，但它现在直接写死 `os.Stdout`/`os.Exit`/`os.Getwd` 且没有任何测试覆盖（`cmd/diffwalk` 里只有 comment 子命令的测试）。ref 解析、compare mode 解析、范围与文件列表、low-attention 标记、无仓库时的仓库扫描输出等分支都靠手工验证，回归风险高。成熟 CLI 工具把诊断命令做成可测试的纯函数/可注入 IO，并用脚本化用例覆盖错误路径与输出契约。

## What Changes

- `cmd/diffwalk/main.go`：把 `debugDiff(args []string)` 重构为 `runDebugDiff(args []string, stdout, stderr io.Writer, getwd func() (string, error), discover func() (*git.Repository, error)) int`（不调用 `os.Exit`，返回退出码；`debugDiff` 变成薄包装 `os.Exit(runDebugDiff(args, os.Stdout, os.Stderr, os.Getwd, git.Discover))`），输出字节保持不变。
- 新增 `cmd/diffwalk/main_test.go`：
  - 临时 git 仓库 + 提交：验证 `--debug-diff` 输出包含 `repo root:`、`compare : two-dot`、`merge-base:`、`base  :`、`head  :`、`git diff  :`、`ignore    :`、`files     : N (M low-attention)` 与文件行（含 `h` 标记的 low-attention 文件、重命名 `<- old` 行）。
  - `--compare three-dot` 输出 `compare   : three-dot`；非法 `--compare bogus` 返回退出码 1 并在 stderr 输出 `diffwalk: unknown compare mode`（原实现 `fmt.Println` 写 stdout——改为与 main 其它错误一致写 stderr 并断言）。
  - 不在 git 仓库时（注入 `getwd` 到 t.TempDir()、`discover` 返回 error）输出 `repo root : (none — ...)`、`repos     : 0`，返回 0。
  - 显式 base/head 参数与 `DIFFWALK_BASE` 环境变量优先顺序（用 t.Setenv）。
  - 列表错误（例如 base 引用不存在）返回退出码 1 并在 stderr 说明。
- README/usage 不变（输出格式一致；仅错误流从 stdout 改到 stderr，在 `--help` 的 diagnostics 说明里注明）。

## Assumptions

- 输出行格式与字段顺序保持不变（现有用户脚本可能 grep 这些前缀）。
- 错误统一写 stderr 是唯一行为变化（原 `parseCompareFlag`/`ParseCompareMode` 错误与 `os.Getwd` 失败已写 stderr；未知 compare / listChanged 错误从 stdout 改 stderr 更符合 CLI 惯例）。
