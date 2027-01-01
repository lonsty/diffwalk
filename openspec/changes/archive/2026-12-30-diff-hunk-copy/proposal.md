# Proposal: diff 页复制当前 hunk 与整文件 diff

## 背景

diff 页已支持 `C`/`1`/`2`/`3` 复制单行代码、锚点 `path:line` 与文件路径，但审阅者常需要把
**当前 hunk 的原始 unified diff** 或**当前文件的完整 diff** 贴给同事、issue 或 AI 对话：
现在只能手动从终端选择文本，delta 的装饰/折行/色彩会让复制内容混入行号与 ANSI。

## 目标

- diff 页新增 `H`：复制光标所在 hunk 的原始 unified diff（含 `@@` 头与上下文/增删行，
  不含 `diff --git`/`---`/`+++` 元数据；完整未折行、无行号装饰）；光标不在 hunk 内
  （hunk 头之前或空 diff）时 notice `nothing to copy in this hunk` 且不写剪贴板。
- diff 页新增 `D`：复制当前文件的完整原始 diff（`diff --git` 起的原始 git 输出，
  未折行无装饰）；空 diff / 无文件时 notice `nothing to copy` 且不写剪贴板。
- 复制成功 notice 报告 `copied hunk <path>@@<old>,<new> (N chars)` 与
  `copied diff <path> (N chars)`（N 按字符数）；与 `1`/`2`/`3` 共用 OSC 52 写入。
- 解析在 `applyDiffLoaded` 时完成（`diffRaw` 已有），不新增外部进程；raw diff 为空时
  （无原始 diff 的模型/测试）回退为无法复制并提示。
- 更新 keymap、README、help、completion 无（顶层键位）与 `terminal-ui` spec；新增测试。

## 非目标

- 不改 hunk 跳转、搜索、评论锚点逻辑；不增加写入文件的导出格式。
