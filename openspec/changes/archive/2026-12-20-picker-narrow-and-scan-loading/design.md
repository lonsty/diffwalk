# Design

## Context

- `pickerColumns`（`internal/ui/picker.go:510`）返回 `leftW, total-leftW-3`：当 `width < 25` 时 `leftW=22`，`rightW <= -1`。`viewPicker` 用 `rightW` 做 `strings.Repeat(" ", rightW)`、`fill` 与 `clip`，负值 panic。
- `Init`（`internal/ui/model.go:742`）在 `pageRepo && !scanned && !loading` 时返回 `scanRepos(m.startDir, m.rps.gen)`，未设置 `loading`；`viewRepoPicker`（`repo_picker.go:543`）与 `repoPickerPage.Status`（`pagespec.go:500`）依赖 `loading` 区分空态与扫描中。

## Goals / Non-Goals

- 目标：窄终端不 panic；初始扫描显示 loading 状态。
- 非目标：不改宽屏列宽比例、不改 picker 的交互或鼠标逻辑。

## Decisions

- `pickerColumns`：`if leftW > total-3 { leftW = max(0, total-3) }`；`rightW = max(0, total-leftW-3)`。宽度足够时与原公式完全一致。
- `NewRepoPicker` 构造时设 `loading: true`（初始即扫描中），`Init` 在 `!scanned && loading` 时返回 `scanRepos(m.startDir, m.rps.gen)`；值接收者 `Init` 无法把状态改回模型，因此状态必须在构造时预设。

## Risks / Trade-offs

- `rescanCmd` 递增 `gen`，之前 `Init` 使用当前 `gen`；`reposScannedMsg` 用 `msg.gen != m.rps.gen` 过滤，递增后命令携带同一新 gen，正确。
