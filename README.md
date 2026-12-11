# diff-tui

终端里的改动审查器。**树形文件列表 + 左右分屏 diff**，专为审阅 agent 改动用。

## 为什么做

`gdv` 一次刷出所有文件，`gdf` 用编号菜单选文件。两者都缺三样东西：

1. **树形结构**——改动散在多个目录时，平铺列表看不出层次
2. **已读状态**——审到一半被打断，回来不知道看到哪了
3. **噪音压制**——`go.sum`、`*_test.go` 混在关键改动里

diff-tui 补的就是这三样。

## 安装

```bash
cd ~/workspace/git/mine/diff-tui
go build -o ~/.local/bin/diff-tui .
```

依赖：`git`、`delta`（用于 diff 渲染，可选；没有则输出原始 diff）

## 用法

```bash
cd core
diff-tui                 # 自动选基线
diff-tui origin/master   # 指定基线
```

## 键位

| 键 | 作用 |
|---|---|
| `↑` `↓` / `k` `j` | 上下移动 |
| `→` / `l` / `⏎` | 展开目录 / 查看文件 diff |
| `←` / `h` | 折叠目录 / 从 diff 返回 |
| `Tab` | 切换当前目录的展开状态 |
| `Shift+↓` / `Shift+↑` | 全部展开 / 全部折叠 |
| `Space` | 目录：折叠；文件：标记已看 |
| `s` | 标记当前文件已看并跳到下一个 |
| `a` | 切换「显示/隐藏自动生成文件」 |
| `g` / `G` | 跳到首行 / 末行 |
| `Ctrl+D` / `Ctrl+U` | diff 面板下翻 / 上翻 |
| `Esc` / `q` / `Ctrl+C` | 退出 |

**打开某个文件的 diff 时自动标记为已看**，不用手动 `s`。

## 界面

```
 diff-tui   5 个文件 · 已看 2  基线 origin/master
│▾ cmd/                          │
  ✓ main.go  +1                  │cmd/main.go
▾ internal/                      │──────────────
  ▾ logic/                       │  5 │package main      │  5 │package main
    ✓ a.go  +1                   │  6 │                  │  6 │
  ▸ repo/                        │  7 │func main() {}    │  8 │// x
    b.go  +1                     │
  go.sum  new                    │ ← 灰色，默认隐藏
```

- **`✓`**：本次会话已看过
- **灰色**：自动生成文件（`go.sum`、`*_test.go`、`*.pb.go`、lock 文件等）
- **`new`**：新增文件

## 自动生成文件的判定

默认隐藏，按 `a` 显示（显示时用灰色弱化）：

| 规则 | 例子 |
|---|---|
| 特定文件名 | `go.sum`、`package-lock.json`、`yarn.lock`、`uv.lock`、`Cargo.lock` |
| 后缀 | `.sum`、`.lock`、`_test.go`、`.pb.go`、`.gen.go`、`.min.js`、`.min.css` |

改这个规则在 `main.go` 的 `noisySuffixes` / `noisyNames`。

## 基线解析

和 `gd` 一致：

1. 命令行参数
2. `origin/main` → `origin/master` → `origin/HEAD`
3. 上游分支
4. 本地 `main` / `master`
5. 根提交

无远程的仓库也能用。

## 与其他命令的分工

| 命令 | 形态 | 场景 |
|---|---|---|
| `gda` | 多仓总览 | 先看哪个仓有动静 |
| `gd --stat` | 文件清单 | 快速扫一眼 |
| `gdv` | 全量 + 分页 | 通读，文件少 |
| **`diff-tui`** | **树形 + 已读 + 噪音压制** | **逐文件审，改动多** |

## 已知限制

- **改动不跨次持久**：`✓` 标记只在本次运行有效，退出即清空
- **diff 面板不能横向滚动**：超长行会截断
- **不处理二进制文件**：显示 git 的 `Binary files differ` 提示
- 需要 Go 1.27+ 编译；产物是单二进制，5MB

## 后续可能加

- 已读状态持久化（写到 `.git/diff-tui-seen`）
- diff 面板内搜索
- 按改动大小排序
- `*_test.go` 与对应源文件配对显示
