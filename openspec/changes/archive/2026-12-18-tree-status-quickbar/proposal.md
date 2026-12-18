# Proposal

## Why

上一轮体验后有四组问题：文件树根行只显示仓库名，看不到当前分支与仓库状态，看 origin 基线前还要切终端手动 fetch；`last n` 快捷按钮只能单击进编辑态，想直接用当前值还得再按回车，且编辑态用 `▏` 追加，无法直接覆盖；ref chip 对“分支最新提交”一律显示 `branch@short`，无法一眼区分“跟随分支最新”与“固定到旧提交”，target 停在最新提交时也看不出工作区是否有未提交改动；三个快捷按钮里 `HEAD~1→wt` 与 `last n` 只在工作区脏时有区别，造成常驻重复项。

## What Changes

- **文件树根行显示分支与状态**：仓库根行在仓库名后复刻仓库选择页的状态摘要（分支名/分离 HEAD、`+` 暂存、`!` 未暂存、`?` 未跟踪、`⇡` 领先、`⇣` 落后；干净同步时不显示计数），异步读取，加载/重载/fetch 后刷新。
- **`R` 键异步 fetch**：文件树页新增 `R` 触发 `git fetch --all`（非交互、带超时），期间状态栏提示，成功后刷新状态/HEAD/快捷项与变更列表，失败在状态栏报错；启动与普通 `r` 重载不自动 fetch。
- **快捷栏精简为两个按钮**：只保留 `¹` 默认基线→working tree 与 `²` last n（`HEAD~n..HEAD`）；移除 `HEAD~1→wt`，键位 `³` 取消。
- **`last n` 编辑态与双击**：单击进入编辑态时当前值以选中背景色块显示（不再用 `▏` 追加），首个数字键覆盖当前值、后续追加，退格删除，清空显示弱化默认值 1；双击 `²` 直接应用当前值。
- **ref chip 语义**：指向分支最新提交（未固定或所选提交就是分支最新）只显示分支名；非最新历史提交显示 `branch@short ~N`；在 picker 中确认某分支最新提交时规范化为分支引用（不固定 hash）；目标端停在当前检出分支最新提交且工作区不干净时显示 `branch@short`，干净时省略 hash；目标端为 working tree 仍显示 `working tree`。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `ref-quick-picks`: 快捷项从三项减为两项（`¹` 基线、`²` last n）；`last n` 编辑态显示与覆盖输入、双击应用；相关 chip 展示与文档说明更新。
- `terminal-ui`: ref chip 对最新提交与脏工作区的显示规则；picker 确认最新提交规范化为分支引用；文件树根行显示分支与仓库状态；`R` 键异步 fetch 与状态反馈。
- `git-change-list`: 新增显式非交互 `git fetch --all` 操作（超时、不改工作区、不自动执行）。

## Impact

- 代码：`internal/ui/quickpick.go`（两按钮、编辑态、双击）、`internal/ui/layout.go`（chip 显示与编辑态渲染）、`internal/ui/picker.go`（最新提交规范化）、`internal/ui/tree.go`（根行状态、`R` 键）、`internal/ui/model.go` / `pagespec.go` / `help.go`（状态缓存、fetch 状态、键位帮助）、`internal/git/git.go`（`Ref` 最新提交判定、fetch）、`internal/git/repos.go`（状态摘要复用）、`cmd/diffwalk/main.go`（`--help`）、`README.md`。
- 行为变化：快捷栏不再显示 `² HEAD~1→wt` 与 `³`；`last n` 键入首位数字覆盖原值；根行显示仓库状态；`R` 会访问远端并更新远端跟踪引用（仅显式触发）；最新提交 chip 不再显示 `@hash`（当前分支且工作区脏的 target 除外）。
- 测试：快捷项集合/键位/激活态、编辑态覆盖与退格、双击应用、chip 各状态（最新/历史/脏 target/干净 target/working tree）、picker 规范化、根行状态渲染与刷新、`R` fetch 成功/失败/非树页不响应。
