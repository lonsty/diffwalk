# Tasks

## 1. 身份与 key

- [x] 1.1 `internal/store/store.go`：`ResolvedHeadKey` 对 working tree 返回 `WT`（不解析 HEAD）；`ReviewIdentity` 仅在两端为不同分支时返回 MR，同分支/固定提交范围/纯 hash 端点走 range。更新注释。
- [x] 1.2 更新身份测试 `internal/store/store_test.go`、`internal/ui/store_test.go`、`internal/ui/mr_identity_test.go`、`cmd/diffwalk/comment_test.go`：`WT`、同分支 range、不同分支 MR、detached、纯 hash、`HEAD~n..HEAD`。

## 2. chip 渲染、命中与 hover

- [x] 2.1 `internal/ui/style.go` 增加 `iconWorktree = "󰉋"`（nf-md-folder_open）与 `wtGlyph` helper（icons off → `wt`）。
- [x] 2.2 `internal/ui/layout.go`：以 `chipParts()`/`chipRender()` 重写 `refChipParts`/`refChip`/`chipSpan`/`headerChips`；实现 MR/range 身份、view 后缀、WT 后缀、窄宽度回退（先丢 view，再截分支名，保留 WT）。
- [x] 2.3 移除分隔符 hover/点击：`internal/ui/mouse.go`、`layout.go`、`tree.go` 删除 `hoverChip==3`、sep 命中与 `toggleCompareFromHeader`；分隔符 `...`/`..` 由 identity 决定。`emptyTreeLines` 使用新的 plain chip 文本。
- [x] 2.4 `internal/ui/layout.go` + `model.go`：hover 文案生成与 footer 中间段接入（优先级在 notice 之后、hint 之前）；`statusBarText` 返回 `角色 值 · 状态 · click to open picker · scope <key>`。
- [x] 2.5 更新与新增测试：chip 各形态、icons off、窄宽度回退、点击整块、分隔符不可点/不可 hover、hover 文案与优先级、empty state。

## 3. 导出/发送 scope

- [x] 3.1 `internal/comment/export.go`：`Format` 增加 `scope` 参数，头部输出 `scope: <key>` 与 `list with: diffwalk comment list --scope <key>`；更新 `exportText` 调用与测试。
- [x] 3.2 更新 `internal/comment/export_test.go`、`internal/ui/*_test.go` 中对导出头的断言；验证剪贴板、副本、发送文本一致。

## 4. 文档、规格与验证

- [x] 4.1 写 deltas：`terminal-ui`、`review-comments`、`review-state`、`comment-cli`、`ref-quick-picks`；更新 README（chips、hover、分隔符、range/WT、导出头、MR 身份）。
- [x] 4.2 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race -count=1 ./...`、默认与 preview 构建。
- [x] 4.3 `/code-review high` 并修复发现、补回归测试，重跑 CI。
- [x] 4.4 一次性重挂本地 `~/.diffwalk/diffwalk.db` 中旧 `wt@` scope 到 `WT`（备份先行，不写应用层迁移）。
- [x] 4.5 归档 `scope-chip-identity`（同步主 specs），squash 推 master，清理 worktree/分支，重建二进制，demo verify。
