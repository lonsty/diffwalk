# Design

## Context

`cmd/diffwalk/comment.go` 的 `cmdList` 固定输出 `(%d messages)`。`cmd/diffwalk/main.go` 的 `usageTail` 环境变量段缺 `DIFFWALK_HOME`。`internal/ui/keymap.go` 的 `readmeKeymapMarkdown` 写死评论编辑器标题。`internal/ui/store.go` 与 `internal/store/store.go` 的 `LastError`/`modeOf` 无调用方，`ReviewStore.Save` 只在测试中使用。

## Goals / Non-Goals

**Goals:**
- 修正单复数文案、补全 `--help` 环境变量与 README 标题。
- 删除无调用方死代码，保持 `SaveMarks` 单一写入入口。

**Non-Goals:**
- 不改任何评论存储/CLI/UI 行为或键位本身。

## Decisions

- 单复数用 `fmt.Sprintf("%d %s", n, plural(n, "message", "messages"))` 形式的局部 helper，不引入 i18n 库。
- `--help` 在 `environment:` 下补 `DIFFWALK_HOME` 一行，与 README Configuration 表和 `usageTail` 现有注释一致。
- README 标题由 `readmeKeymapMarkdown` 生成，修改该函数文本后运行 `UPDATE_README=1 go test ./internal/ui -run TestReadmeKeymapUpToDate` 重写键位块。
- 删除 `DB.LastError`/`lastErrMsg` 与 `ReviewStore.LastError`/`ReviewStore.modeOf`；测试改用 `SaveMarks` 后删除 `ReviewStore.Save`。

## Risks / Trade-offs

- [README 标题与测试生成块不一致导致 `TestReadmeKeymapUpToDate` 失败] → 用 `UPDATE_README=1` 重新生成并跑测试。
