# Design

## Context

见 proposal.md - Why。到 `diff-page-state` 为止，`model` 仍是 60 个直接字段。其中基础设施只有 `repo`/`opts`/`theme`/`store` 与独立组件值；其余都是可按 feature 归组的状态。

## Goals / Non-Goals

**Goals:**
- 顶层 `model` 只保留基础设施与内嵌 feature 单元（`changeListState`、`headerState`、`frameState`、`inputState`、`commentState`、`outdatedState`、`diffState`、`searchState`）。
- 零行为变化；绝大多数调用点与测试因字段提升不变。

**Non-Goals:**
- 不改 `pageSpec` 声明机制与页面文件布局。
- 不合并 `picker`/`rps`/`claudePage`（已是独立值类型）。

## Decisions

### 1. 四个内嵌单元与内容划分

- `changeListState`：比较两端与模式、指纹/范围、HEAD 快照、仓库状态、快速栏、变更文件/树/行、树光标与滚动、`showAll`、忽略规则与错误、列表错误、reload/fetch 代际与状态。
- `headerState`：header 临时输入模式与其输入值。
- `frameState`：终端尺寸、当前页、notice 与其代际/dispatch、确认态、帮助滚动。
- `inputState`：列表点击/双击与四类 hover 位置，以及快速栏双击跟踪。

### 2. 字面量构造适配

字段提升不支持复合字面量设置提升字段，因此 3 处 `model{...}` 字面量（`model_test.go`/`ui_test.go` 两处测试 + `repo_picker.go` 构造）改用内嵌单元字面量；其余测试通过 helper 构造且用 `m.field` 访问，无需改变。

### 3. 反射约束测试

`TestModelIsThinShell`：断言 `model` 的直接字段仅为基础设施 + 内嵌单元 + 独立组件值，禁止任何新状态平铺回顶层；三个 feature 约束测试继续保留。

## Risks / Trade-offs

- [字段名提升可能与未来新增字段重名] → 编译器会报 ambiguous selector，立即暴露。
- [大量字段命名保留 `diffXxx` 等前缀] → 不重命名以保持 diff 面积最小，归属由结构体边界表达。

## Migration Plan

1. 定义 4 个状态单元并嵌入 `model`，删除原字段；
2. 修正字面量构造；
3. 增加 `TestModelIsThinShell`，跑全量检查；
4. 单 commit，可整体回滚。
