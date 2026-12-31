# Design

## 规则来源

```go
type ignoreRule struct {
    segs []compiledSeg
    negate, dirOnly, anchored bool
    line int
    text string // trimmed raw line as written
}

type IgnoreRuleInfo struct { Line int; Pattern string; Negate, DirOnly, Anchored bool }
type IgnoreMatch struct { Line int; Pattern string; Negate bool }

func (r *IgnoreRules) Rules() []IgnoreRuleInfo
func (r *IgnoreRules) MatchInfo(p string) (IgnoreMatch, bool)
```

- `ParseIgnoreRules` 遍历行时保留 1-based 行号与 trim 后的原行文本。
- `MatchInfo` 与 `Match` 共用倒序扫描；找到最后命中的规则即返回（`ok=true`，`Negate` 表示该规则为否定规则，最终低关注状态 = `!Negate`）。
- `Match` 改为调用 `MatchInfo` 并返回 `!m.Negate`（nil/无规则返回 false 保持原行为）。nil 接收者 `Rules()` 返回 nil、`MatchInfo` 返回 false。

## CLI (`cmd/diffwalk/ignore.go`)

```go
func runIgnoreCLI(args []string) int
func (c *ignoreCLI) run(args []string) int
```
- `ignoreCLI{stdout, stderr, dir}` 与 `commentCLI` 同构，测试注入 `dir`。
- 路径归一化 `repoRelativePath(repo *git.Repository, dir, arg string) (string, error)`：`arg` 绝对则用 `filepath.Clean`，相对则 `filepath.Join(dir, arg)`；再 `filepath.Rel(repo.Dir, abs)`；结果以 `..` 开头或等于 `..` 视为仓库外错误；统一 `filepath.ToSlash`。
- `check` flags: bool `json`；至少一个位置参数（缺失退出码 2）；`--json` 输出数组每项 `{path, lowAttention, matched, line, pattern, source}`（未命中 `matched=false` 且省略 line/pattern；`source` 为 `file` 或 `default`）。文本未命中 `path  normal`，命中 `path  low-attention  line N: pattern`，否定命中 `path  not low-attention  line N: pattern`。退出码：任意 `lowAttention` 为 0，否则 1。路径错误（仓库外）报 stderr 并整体退出码 2。
- `rules`：`path := diff.IgnoreConfigPath()`；`exists` 由 `os.Stat`；`rules, err := diff.LoadIgnoreRules(path)`；`err != nil` 打印 stderr 退出码 1；`source` = `file`（文件存在）或 `default`。文本头部 `source: <source>`、`path: <path>`，然后每行 `<line>: <pattern>`。
- `path`：输出 `path: <path>`、`exists: yes|no`、`source: file|default`；JSON `{path, exists, source}`。
- `init`：`diff.WriteDefaultIgnoreFile(path)`；`errors.Is(err, os.ErrExist)` → stderr `ignore config already exists: <path>` 退出码 1；其他错误 stderr 退出码 1；成功 stdout `wrote <path>`，退出码 0。多余参数/未知标志退出码 2。
- 分派：`main()` 在 `comment` 之后加 `if len(os.Args) > 1 && os.Args[1] == "ignore" { os.Exit(runIgnoreCLI(os.Args[2:])) }`；`usageHead` usage 行补 `diffwalk ignore <check|rules|path|init> [options]`。
- 参数解析：复用 `cmd/diffwalk/comment.go` 中的 `parseFlags`/`parseFlagsMulti`（同包 main）。

## 测试

- `internal/diff/ignore_test.go`：行号与 pattern 保留（含注释/空行/否定）、`MatchInfo` 命中正/否定规则/未命中、`Rules()` 字段。
- `cmd/diffwalk/ignore_test.go`：临时 git 仓库 + 临时 `XDG_CONFIG_HOME`；check 相对/绝对路径、默认与用户规则、否定、`--json` 形状、退出码 0/1、仓库外路径与无参数退出码 2；rules 默认/文件来源与 JSON；path 存在与否；init 首次写入内容等于 `diff.DefaultIgnoreFile()`、再次调用退出码 1 不覆盖；`--help`。
