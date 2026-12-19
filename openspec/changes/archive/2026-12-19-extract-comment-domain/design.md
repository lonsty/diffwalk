# Design

## Context

见 proposal.md - Why。当前 `internal/ui/comment.go`（2079 行）同时承载领域规则与 UI 行为；`Comment` 类型、计数、outdated 判定、导出格式与编辑器、outdated 模式、卡片渲染混在一个文件里。`internal/git`、`internal/diff` 已是无 UI 依赖的包，`internal/comment` 沿用同样的分层方式。

## Goals / Non-Goals

**Goals:**
- 评论领域规则集中在一个不依赖终端 UI 的包里，可独立测试。
- 不改变任何用户可见行为、键位、持久化 JSON 形状或导出文本格式。

**Non-Goals:**
- 不移动编辑器、outdated 处理模式、卡片渲染等 UI 行为（后续 change 处理）。
- 不改动 `model` 的结构体字段布局（后续 change 处理）。

## Decisions

### 1. 包名与依赖方向：`internal/comment` → `internal/git` + `internal/diff`

`Comment`、计数、outdated 推导、导出格式需要 `git.Repository`/`git.Ref`/`diff.FileEntry`（`ComputeOutdated` 读取两端文件行，`Format` 打印 ref 标签）。依赖方向为 `ui → comment → git/diff`，不反向。不支持 `ComputeOutdated` 的替代方案（把读取文件行留到 ui）：领域包内集中测试更直接；且 `git.Repository.FileLines` 已是纯数据访问。

### 2. ui 侧用类型别名衔接，避免大面积无意义重命名

`internal/ui` 保留 `type Comment = comment.Comment` 与 `type commentCounts = comment.Counts`，调用点通过别名访问；需要保留的测试入口如 `anchorKey` 保留一行委托。理由：保持现有 300 个测试与所有 `Comment{...}` 字面量不变，只迁移实现；避免在同一个 change 里混入数百处机械重命名。

导出 API：
```go
package comment

type Comment struct { ID string; Old, New int; Quote, Text string; Resolved bool }

func AnchorKey(old, new int) string
func ValidID(id string) bool
func IDNum(id string) int
func NormalizeQuote(s string) string
func Line(c Comment) int
func LocationShort(c *Comment) string
func OutdatedLocationLabel(c Comment) string

type Counts struct { Open, Resolved, Outdated int }
func (c Counts) Total() int
func Count(byFile map[string]Comment, outdated map[string]bool) Counts
func FormatCounts(c Counts) string

func ComputeOutdated(repo *git.Repository, source, target git.Ref, files []diff.FileEntry, comments map[string]map[string]Comment) map[string]map[string]bool
func NewlyOutdated(prev, next map[string]map[string]bool, comments map[string]map[string]Comment) int

func Format(repoName string, source, target git.Ref, mode git.CompareMode, comments map[string]map[string]Comment) string
```

### 3. 架构约束测试

在 `internal/comment` 加测试 `TestNoUIMDependencies`（或单独脚本），用 `go list -deps` 或 `go list -f '{{join .Imports "\n"}}'` 断言 `internal/comment` 的传递依赖不包含 `github.com/charmbracelet/bubbletea`、`lipgloss`、`x/ansi`。这样后续改动若把 UI 类型带进领域包会立即失败。

## Risks / Trade-offs

- [`Comment` 别名让 ui 内仍可写 `Comment{}`] → 可接受：别名是同一类型，JSON 序列化与行为不变；后续 change 做单元化时会整体迁出。
- [移动函数后测试引用名称变化] → 需要更新 `comment_counts_test.go`/`comment_export_test.go`/`outdated_test.go`/`comment_store_test.go`/`comment_meta_test.go` 的引用；用别名与委托把改动降到最低。

## Migration Plan

1. 新建 `internal/comment` 包与单测。
2. `internal/ui` 删除重复实现，改为委托/别名，更新调用点。
3. 全量 `gofmt`、`go vet`、`go test ./...`、`go test -tags preview ./...`。
4. 回滚：单 commit，回滚即恢复。
