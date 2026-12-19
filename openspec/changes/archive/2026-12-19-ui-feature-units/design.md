# Design

## Context

见 proposal.md - Why。`comment.go` 现约 1780 行，含编辑器（~700 行）、outdated 模式（~600 行）、导出（~130 行）、存取与计数（~300 行）；`diff.go` 顶部还有卡片换行/渲染，`pagespec.go` 尾部有 `handleReattachMouse`。`model` 字段仍平铺。

## Goals / Non-Goals

**Goals:**
- 评论 feature 的状态、行为、视图各归其文件与结构体。
- 零用户可见变化、零测试改写（利用字段提升保持 `m.comments` 等选择器不变）。

**Non-Goals:**
- 不改动 diff 页其它状态（diffLines/diffDisplay/搜索）——留待 `diff-page-state`。
- 不改动页面声明、鼠标/确认/notice 框架——留待 `thin-model-shell`。

## Decisions

### 1. 用内嵌结构体分组状态并保持字段提升

```go
type model struct {
    ...
    commentState
    outdatedState
    editor commentEditor
    ...
}

type commentState struct {
    comments         map[string]map[string]Comment
    outdatedComments map[string]map[string]bool
    foldedComments   map[string]bool
    nextCommentID    int
    clipOut          io.Writer
    commentsDir      string
    exported         string
}

type outdatedState struct {
    reattachID   string
    hasPreAttach bool
    preAttachOld int
    preAttachNew int
}
```

Go 的提升机制让 `m.comments`、`m.reattachID` 等现有选择器与赋值照常工作（值语义不变，无接口包装），测试与调用点零改动；而字段归属在源码中一目了然。备选方案是命名子结构 `m.comment.comments`——会把 250+ 处测试访问全部改写，收益仅是命名层次，不值得。

### 2. 文件按 feature 拆分，行为仍以 model 方法实现

`comment_editor.go`、`comment_outdated.go`、`comment_export.go`、`comment_card.go` 承接对应函数；行为仍需访问 diff 显示、notice、confirm 等，因此保留 `(m model)` / `(m *model)` 方法形式，但同一 feature 的所有函数集中在同一文件。编辑器核心 `commentEditor` 保持独立类型，其纯编辑方法不依赖 model。

### 3. 新增约束测试

在 `internal/ui` 增测试 `TestModelFeatureStateGrouped`（用反射检查 `model` 不再直接声明 `comments`/`outdatedComments`/`foldedComments`/`reattachID`/`hasPreAttach`/`preAttachOld`/`preAttachNew` 字段，而是经由内嵌的 `commentState`/`outdatedState` 提供），防止新字段回流到 `model`。

## Risks / Trade-offs

- [内嵌结构体可能被误认为多继承] → 仅承载字段，不带方法；行为函数归属由文件划分表达。
- [拆分文件时漏移依赖/引入未用 import] → 用 `go build`/`go vet`/`gofmt` 兜底；测试全量运行验证行为不变。

## Migration Plan

1. 定义 `commentState`/`outdatedState` 并嵌入 `model`，删除原字段；
2. 按节拆分 `comment.go`；移动 `diff.go`/`pagespec.go` 中的评论渲染与 reattach 鼠标；
3. 增加反射约束测试并运行全量检查；
4. 单 commit，可整体回滚。
