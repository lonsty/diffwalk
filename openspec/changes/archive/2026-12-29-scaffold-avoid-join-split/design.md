# Design

## Context

`scaffold(body string)` 由 8 个视图调用，调用方均为 `m.scaffold(strings.Join(lines, "\n"))`。`scaffold` 先 `strings.Split(body, "\n")` 得到 `[]string`，再补齐到 `bodyH`、逐行 `trimWidth`、与页眉页脚拼接返回字符串。

## Goals / Non-Goals

**Goals:** 页面视图与 scaffold 之间传 `[]string`，去掉每帧 Join+Split 往返与重复分配；输出字节与行数一致。

**Non-Goals:** 不改每行的 `trimWidth` 语义、不改页眉/页脚/提示逻辑、不改 `scaffold` 签名对外行为。

## Decisions

- 新增 `scaffoldLines(lines []string) string`，把原 `scaffold` 体迁移进去；`scaffold(body string)` 调 `scaffoldLines(strings.Split(body, "\n"))` 保持兼容。
- 8 个调用点改成直接传行切片（`tree.go`, `diff.go`×2, `help.go`×2, `picker.go`, `repo_picker.go`, `claude_sessions.go`）。
- 可选优化：`strings.Join(lines, "\n")` 拼接时可先估算总长度 `Grow`，但保持简单，先用现有 Join。

## Risks / Trade-offs

- [等价性] 切片与字符串 split 的差异仅在空字符串输入（`strings.Split("", "\n")` 得到 `[""]`）；调用方传行切片时 `len(lines)` 至少为 1（各视图都预先填充 bodyH 行），测试对比输出一致。
- [共享切片] `scaffoldLines` 可能修改传入切片元素（trimWidth 结果写回 `lines[i]`）；调用方都是每帧新建的局部切片，无别名问题。
