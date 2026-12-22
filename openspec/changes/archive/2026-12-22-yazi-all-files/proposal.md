# Proposal

## Why

diffwalk 只展示 base..head 的变更文件，想浏览当前 head 的全部文件（含未改动文件）时没有入口。与其在终端里自建文件树与语法高亮预览，不如把「全量文件浏览」委托给成熟的终端文件管理器 yazi：一次按键切出，退出后回到原页面。

## What Changes

- 在文件树页与 diff 页提供按键 `v`：查找 PATH 中的 `yazi`，找到则以当前仓库根目录启动并交给终端（`ExecProcess`），退出 yazi 后回到 diffwalk 原页面与状态。
- 未安装 yazi（PATH 中找不到且无法启动）时，在状态栏提示「yazi not found · install yazi to browse all files」，不改变页面状态。
- 键位 `v` 进入键位表单一来源，自动同步帮助页、`--help` 与 README 键位表；`f` 保持原义（整文件 diff 上下文）。
- 默认仍是仅 diff（changes）视图；不引入内建文件树或只读预览页，不改变评论、审阅标记与 diff 状态。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `terminal-ui`: 文件树页与 diff 页新增 `v` 键，委托 yazi 浏览当前 head 的全部文件；缺少 yazi 时状态栏提示安装。

## Impact

- `internal/ui`（`v` 键处理、yazi 启动命令与退出消息、鼠标上报恢复、键位表）。
- 测试、README、规格与 `--help` 键位块。
