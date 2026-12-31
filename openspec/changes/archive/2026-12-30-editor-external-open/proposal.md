# Proposal: 评论编辑器支持 Ctrl+O 用 $VISUAL/$EDITOR 外部编辑

## Why

内联评论编辑器只支持行内输入与粘贴；写长评论或想把草稿交给熟悉的编辑器（vim/nano/VS Code `--wait`）时没有入口。git commit 与多数 TUI（lazygit、gh）用 `Ctrl+O`/`$EDITOR` 打开外部编辑器并读回文本。编辑器已具备多行缓冲、撤销栈与 dirty 判定，外部编辑只需在文件与缓冲间做一次可撤销的同步。

## What Changes

- 评论编辑器（根评论与回复两种模式）新增 `Ctrl+O`：把当前缓冲文本（含未保存内容）写入临时文件，按 `$VISUAL` → `$EDITOR` 解析命令并追加临时文件路径，通过 `tea.ExecProcess` 释放终端后运行；返回后读回文件内容，规范化换行/去控制字符，若与当前文本不同则作为一次可撤销编辑（`Ctrl+Z` 可整体回退）写入缓冲并把光标放到末尾，随后删除临时文件。
- `$VISUAL`/`$EDITOR` 均未设置：不写临时文件，状态栏提示 `set VISUAL or EDITOR to open an external editor`。
- 命令解析支持 `"code --wait"` 这类带参数的值（按空白切分，首个 token 为程序）；启动失败或读回失败在状态栏提示 `editor failed: <err>` 并保留原文本。
- 返回值与当前文本一致时提示 `no changes from editor`；有变化时提示 `updated from editor`。外部编辑器运行期间编辑器保持打开（不丢失草稿/模式/回复历史），返回后仍是编辑模式，`Enter` 保存、`Esc` 取消。
- 确认态（discard/quit 确认）下 `Ctrl+O` 被忽略，避免在确认提示期间启动外部进程。
- 键位单一来源表新增 `editor-external`（`Ctrl+O`），同步帮助页、`--help`、README 键位块与注释编辑器说明段落。

## Assumptions

- 外部编辑器只本次终端会话生效，不改写 `$EDITOR` 配置；临时文件在 `os.TempDir()`，权限 0600，返回后删除。
