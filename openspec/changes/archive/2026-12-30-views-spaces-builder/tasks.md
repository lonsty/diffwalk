# Tasks

## 1. 实现

- [x] 1.1 `internal/ui/style.go`：`spaceString`/`repeatRule`/`repeatDash` 共享串与替换 fill/fitWidthW/fillClip/padTo/addColoredPadded。
- [x] 1.2 替换 `layout.go`、`picker.go`、`quickpick.go`、`comment_editor.go`、`comment_card.go`、`keymap.go` 的填充调用。

## 2. 测试与校验

- [x] 2.1 `space_string_test.go` 字节对比 + 分配基准。
- [x] 2.2 CI 等价检查 + `openspec validate views-spaces-builder --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
