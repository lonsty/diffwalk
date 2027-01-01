# Proposal: 查询输入历史跨会话持久化（$DIFFWALK_HOME/history.json）

## 背景

第 270 轮给树过滤、diff 搜索、comments/picker/repo/help/claude 过滤输入加了
Up/Down 历史回溯，但历史只存在内存里，每次退出 TUI 就丢失。成熟工具（fzf、
shell、VS Code 搜索历史）都把查询历史跨会话保存，用户重启后仍能 ↑ 调出上次
的过滤词。

## 目标

- 把各文本输入的已提交查询历史保存到 `$DIFFWALK_HOME/history.json`（JSON：
  `{"version":1,"histories":{"tree-filter":[...],"diff-search":[...]}}`），
  每个 kind 最多 50 条（与现有 histLimit 一致），相邻重复仍忽略。
- TUI 启动时（`ui.New`）加载历史填充 `m.hist`；每次 Enter 提交查询（含 Tree
  过滤、Diff 搜索、picker/repo/help/claude/comments 过滤）和浏览恢复 draft 后
  写回文件；Esc 清查询不写历史。
- 写回采用临时文件 + rename 原子替换；写入失败不影响交互，在树页状态栏给出
 一次 notice（不阻塞操作），文件不可读/损坏时当作空历史并在树页状态栏报错。
- 不持久化 `:` 行号跳转输入（原本就不记录历史）；测试环境沿用现有
  `DIFFWALK_HOME` 隔离。
- 新增测试 `internal/ui/history_persistence_test.go`：跨模型实例恢复（重建
  model 后 ↑ 可取回）、50 条截断、损坏 JSON 报错并回退空历史、原子写、Esc
  不落盘；README Configuration/Reviewing 说明 history 文件。

## 非目标

- 不改变内存历史浏览语义（↑/↓、draft 恢复、相邻去重）。
- 不新增 CLI 子命令或配置键。
