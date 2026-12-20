# Proposal

## Why

两处真实缺陷：
1. ref picker 在窄终端（宽度小于 25 列）下 `pickerColumns` 把左列最小宽度钳到 22，右列 `rightW = total - leftW - 3` 变成负数，`viewPicker` 对负宽度调用 `strings.Repeat` 直接 panic。
2. 仓库选择页启动时 `Init` 直接 `scanRepos` 而没有设置 `rps.loading`，异步扫描期间 `viewRepoPicker` 看到 `rows==0 && !loading && err==""` 立即渲染 `no repositories found` 空态，状态栏也不显示 `scanning repositories…`（按 `r` 重扫才有）。

## What Changes

- `pickerColumns` 在窄宽度下先保证右列不为负：`leftW` 不超过 `max(0, total-3)`，`rightW = max(0, total-leftW-3)`；宽屏行为不变（`22..44` 与 2/5 比例保持）。
- 构造仓库选择模型时即进入 `loading` 状态，使 `Init` 启动的初始扫描期间显示 `scanning repositories…` 而不是空态；`Init` 在 `!scanned && loading` 时返回扫描命令（值接收者无法回写 model 状态，早期在 `Init` 内设置 loading 无效）。
- 同步规格与测试。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: ref picker 窄终端列宽不产生负宽度；仓库选择页初始扫描期间显示扫描状态而非空态。

## Impact

- `internal/ui/picker.go`、`internal/ui/model.go`、测试、`openspec/specs/terminal-ui/spec.md`。
