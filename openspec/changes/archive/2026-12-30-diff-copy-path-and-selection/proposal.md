# Proposal: diff 页 C 键多级复制（代码行 / path:line / 文件路径）与 y 导出后缀

## 背景

diff 页目前 `C` 只复制当前代码行文本；评审时用户还常要复制
`<path>:<line>` 锚点（发给同事或写进提交消息）、整个文件路径，以及
"当前行 + 上下文"。同时 `comment export --out FILE` 已支持原子写并输出
`exported N comment(s) to FILE`，但 CLI 没有"只输出路径/绝对路径"的选项，
脚本接管道时路径处理不便。

## 目标

- diff 页 `C` 保留原行为（复制代码行），新增 `c` 的修饰键不现实——改为
  新增 `1`/`2`/`3` 三个键（与 tree 页 quick buttons 不冲突；diff 页当前
  未占用数字键）：`1` 复制代码行（同 `C`）、`2` 复制 `<path>:<line>`、
  `3` 复制文件路径 `<path>`；无可用内容时显示现有 notice
  `nothing to copy on this line`（`3` 在无文件时为 `nothing to copy`）。
  keymap/help/README keymap 块同步并写测试。
- `comment export --out` 与 `comment review --markdown --out` 增加
  `--out -`：把导出文本写到 stdout（不写文件、不打印 `exported ...`），
  便于 `| pbcopy`；`--out -` 与默认 stdout 输出一致但保留导出路径的
  同一函数；`--json`/`--jsonl` 与 `--out -` 的组合按既有互斥规则处理。
- README 说明 `--out -` 与 diff 页数字复制键。

## 非目标

- 不改变 `comment export`/`review --markdown` 的导出内容格式。
- 不新增剪贴板库依赖（仍用 OSC 52）。
