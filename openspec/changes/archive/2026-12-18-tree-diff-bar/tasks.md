# Tasks

## 1. 改动量条渲染

- [x] 1.1 在 `internal/ui/render.go` / `tree.go` 新增按比例计算改动量的辅助（基于文件 `Added+Deleted` 与变更集最大值 `maxChange`），渲染固定列宽的 `+`/`-` 字符条（`++++----`），颜色用 `theme.Added`/`theme.Deleted`，已审阅/低关注行遵循 faint；二进制文件不画条
- [x] 1.2 在 `model.go` 加载/重载变更列表（`reload`/`reloadCmd` 结果应用处）计算并缓存 `maxChange`（含隐藏的低关注文件，切换 `a` 不改变条宽）；确保渲染路径只读缓存，`renderRow`/`View` 不遍历整个变更集

## 2. 状态区整合、对齐与裁剪

- [x] 2.1 将变动量条放在行最右端的固定列宽列槽（左对齐，宽行 16 列上限、窄行按 `width/5` 收缩，不参与 ` · ` token 列表），状态区右对齐到条形列左侧；`fitTokens`/`renderRow` 调整裁剪优先级：先截断文件名，再整体丢弃条形列槽，再依次丢弃最左 token（`low`、评论、`✓`），差异统计最后保留；条形列槽对同一宽度下所有文件行一致显示；确保所有行同宽、不溢出
- [x] 2.2 测试：条形比例（全新增/全删除/混合/超大改动集）、对齐、窄宽度（40/60/100 列）不溢出且按优先级裁剪、二进制文件无条、`a` 切换条宽稳定、选中/未选中行宽一致、点击行映射不变；运行 `go test ./internal/ui -run 'TestTree|TestHover|TestViewport'` 通过

## 3. 评论图标替换

- [x] 3.1 `internal/ui/style.go` 将 `iconComment` 从 `nf-fa-comments`（U+F086）改为 `nf-md-comment_text_outline`（U+F0189），更新注释；确认 `commentIcon(false)` 仍返回 `◆`、图标后仍保留空格；更新/新增测试断言图标字符与回退
- [x] 3.2 更新 `README.md` 树示例、状态区说明（含变动量条）与评论图标说明；确认 `go test ./internal/ui`、`go vet ./...` 通过

## 4. 集成验证

- [x] 4.1 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`，并确认 `openspec validate tree-diff-bar --strict` 通过
- [x] 4.2 用 `dev_preview` 复核 tree 页：改动量条按比例显示、右对齐、状态区/图标正常，所有状态（已审阅+评论+低关注+统计）同时显示时排版无歧义、无溢出、无高度跳动

## Workflow follow-up

- 代码评审通过后，按项目 squash 流程合并到 master。
- 执行 `openspec archive tree-diff-bar --yes` 同步 specs 并归档。
