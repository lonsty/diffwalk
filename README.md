# diff-tui

终端里的改动审查器。**树形文件导航 + 整页 diff**，为审阅 agent 改动用。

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

依赖：`git`、`delta`（渲染 diff；没有则退回原始 diff）

可选：Nerd Font 字体。没有的话 `DIFF_TUI_ICONS=0` 关掉图标。

## 用法

```bash
cd core
diff-tui                 # 自动选基线
diff-tui origin/master   # 指定基线
```

## 界面

两个整页，不是左右分栏——**树和 diff 各占满屏**，省掉对齐和宽度压缩。

### 树页

```
 diff-tui   15 个文件 · 已看 6                                        基线 origin/master
─────────────────────────────────────────────────────────────────────────────────────
 cmd/                                                                            1/1
 └─  M main.go                                                                 +24 -20
 internal/                                                                       1/8
 ├─  logic/                                                                      1/7
 │  ├─  converter/                                                               0/1
 │  │  └─  D batch_renew.go                                                          D
 │  ├─  M batch_field_mapper.go                                                +5 -5
 │  ├─  M keyword.go                                                           +76 -1
 │  ├─  A renew_evaluator.go                                                    +144
 │  └─  A renewal_scan.go                                                       +261
 └─  repo/                                                                       0/3
...
```

- **目录名蓝色加粗**，右侧是 `已看/总数`：全未读只显示总数，读了一部分显示 `2/5`（青色），
  全部读完显示 `5/5` 且目录本身变灰
- **状态字母**：`A` 绿（新增）· `M` 黄（修改）· `D` 红（删除）
- **已看 = 整行压暗**：不用 `✓` 或任何标记字符——那会引入对齐问题。状态只靠颜色表达
- **灰色**：自动生成文件（默认隐藏）

### diff 页

```
 diff-tui › M internal/logic/batch_field_mapper.go                                +5 -5
─────────────────────────────────────────────────────────────────────────────────────
  1 ⋮  1 │package logic
  2 ⋮    │// old comment
    ⋮  2 │// new comment
...
─────────────────────────────────────────────────────────────────────────────────────
 ↑↓ 翻页  n/N 下/上一个  l/H 平移  u 标记未读  ← 返回                      32%  61/188
```

宽于 150 列自动用 delta 的左右分栏，否则单栏。文件头、hunk 头都被省掉——
标题栏已经有路径了。

## 键位

**树页**

| 键 | 作用 |
|---|---|
| `↑` `↓` / `k` `j` | 上下移动 |
| `→` / `l` / `Enter` | 展开目录 / 打开 diff |
| `←` / `h` | 折叠目录 / 跳到父目录 |
| `Tab` | 切换当前目录展开状态 |
| `Shift+↓` / `Shift+↑` | 全部展开 / 全部折叠 |
| `Space` | 目录：折叠；文件：标记已看 |
| `s` | 标记已看并跳到下一个文件 |
| `a` | 显示/隐藏自动生成文件 |
| `g` / `G` | 首行 / 末行 |
| `Esc` / `q` | 退出 |

**diff 页**

| 键 | 作用 |
|---|---|
| `↑` `↓` / `k` `j` | 滚动一行 |
| `Space` / `Ctrl+D` / `PgDn` | 下翻半页 |
| `l` / `H` | 向右平移 4 列 / 回退 8 列（长行用） |
| `n` / `N` | 下一个 / 上一个文件（不返回列表） |
| `s` | 标记已看并跳到下一个 |
| `u` | 标记未读 |
| `Esc` / `q` / `←` | 返回列表 |

打开 diff 时自动标已看。

## 自动生成文件的判定

默认隐藏，按 `a` 显示（显示时灰色弱化）：

| 规则 | 例子 |
|---|---|
| 特定文件名 | `go.sum`、`package-lock.json`、`yarn.lock`、`uv.lock`、`Cargo.lock` |
| 后缀 | `.sum`、`.lock`、`_test.go`、`.pb.go`、`.gen.go`、`.min.js`、`.min.css` |

改规则在 `main.go` 的 `noisySuffixes` / `noisyNames`。

## 基线解析

和 `gd` 一致：命令行参数 → `origin/main` → `origin/master` → `origin/HEAD` →
上游分支 → 本地 `main`/`master` → 根提交。无远程的仓库也能用。

## 与其他命令的分工

| 命令 | 形态 | 场景 |
|---|---|---|
| `gda` | 多仓总览 | 先看哪个仓有动静 |
| `gd --stat` | 文件清单 | 快速扫一眼 |
| `gdv` | 全量 + 分页 | 通读，文件少 |
| **`diff-tui`** | **树形 + 已读 + 噪音压制** | **逐文件审，改动多** |

## 已知限制

- **已读状态不跨次持久**：只在本次运行有效
- **不处理二进制**：显示 `bin` 标记，diff 页交给 git 的提示
- 需要 Go 1.27+ 编译；产物 5MB

## 开发

```bash
go build -o ~/.local/bin/diff-tui .          # 正式构建
go run -tags preview . 110 30 down enter     # 离屏渲染某一屏，便于调样式
go run -tags preview . 110 30 down enter esc # 看回到列表后的状态
```

`dev_preview.go` 只在 `preview` tag 下编译，不进正式二进制。
`DT_RAW=1` 输出转义后的 ANSI，方便检查颜色序列。

## 后续可能加

- 已读状态持久化（写到 `.git/diff-tui-seen`）
- diff 面板内搜索
- 按改动大小排序
- `*_test.go` 与对应源文件配对显示
