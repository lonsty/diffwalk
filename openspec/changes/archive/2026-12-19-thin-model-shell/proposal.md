# Proposal

## Why

前三个 change 已把评论、outdated、diff、搜索状态按 feature 收进内嵌单元；`model` 顶层仍平铺着变更列表与 ref 状态（文件、树、行、光标、滚动、快速栏、忽略规则、reload/fetch 代际）、header 瞬态输入、帧/反馈状态（尺寸、当前页、notice、confirm、help）与鼠标/点击状态。后续再扩展这些功能仍会继续把字段堆进顶层 `model`。本 change 收尾，使 `model` 成为只持有基础设施与内嵌 feature 单元的薄壳。

## What Changes

- 新增并内嵌状态单元（字段提升保持现有 `m.files`/`m.cursor`/`m.notice` 等选择器与测试不变）：
  - `changeListState`：`source`、`target`、`compare`、`fingerprints`、`rangeScope`、`head`、`status`、`statusOK`、`quick`、`lastN`、`files`、`maxChange`、`tree`、`rows`、`cursor`、`offset`、`showAll`、`ignore`、`ignoreErr`、`listErr`、`reloadGen`、`reloading`、`fetching`、`fetchErr`、`fetchGen`；
  - `headerState`：`hdr`、`headerEditKey`、`quickN`、`quickNSelected`；
  - `frameState`：`width`、`height`、`cur`、`notice`、`noticeGen`、`dispatch`、`pendingConfirm`、`showHelp`、`helpOff`、`helpTotal`；
  - `inputState`：`clickRow`、`clickCol`、`lastClick`、`hoverRow`、`hoverCol`、`hoverChip`、`hoverQuick`、`quickClickKey`、`quickClickAt`。
- `model` 顶层只保留基础设施字段（`repo`、`opts`、`theme`、`store`）、独立页面/组件值（`editor`、`picker`、`rps`、`claudePage`、`startDir`、`fromPicker`、`prevPage`、`quit`）与内嵌状态单元。
- 更新两处直接构造 `model{...}` 的测试与仓库选择器构造点以使用内嵌单元名；扩充反射约束测试断言新的字段归属。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 补充顶层模型为薄壳、所有 feature 状态归属内嵌状态单元的约束，不改变任何用户可见行为。

## Impact

- `internal/ui/model.go`：新增 4 个状态单元并嵌入，删除平铺字段。
- `internal/ui/repo_picker.go`、`internal/ui/ui_test.go`、`internal/ui/ui_bench_test.go`：更新直接字面量构造。
- `internal/ui/feature_units_test.go`：扩展字段归属约束测试。
- 不改 CLI、键位、界面文案、持久化格式与用户可见行为。
