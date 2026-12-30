# Design

## git 层

- `diff.FileDiffOpts` 或在 `Repository` 上新增 `FileDiffIgnoreWhitespace(mode, from, to, path, oldPath string, full, ignoreWS bool) (string, error)`，原 `FileDiff(...)` 委托给新方法传 `ignoreWS=false`，保持所有既有调用不变。参数在 `args` 的 `"diff", "--no-color", "-M"` 后追加 `"-w"`（`--ignore-all-space` 简写）；untracked 的 `--no-index` 路径同样追加 `"-w"`。
- `listChangedRange(rng, head, exclude, ignoreWS)`/`diffRawNumstat(ignoreWS, rng...)`/回退 `--name-status`、`--numstat` 都追加 `"-w"`；保留公开 `ListChangedRange`/`ListChanged` 签名并在内部加 opt 变体（如 `ListChangedRangeOpts(rng, head, exclude, opts)`）。
- 注意 `git diff -w --raw --numstat` 对纯空白改动文件不输出该文件；在工作树 head 下 untracked 列表仍需合并（`-w` 不影响 untracked 列出）。delta 渲染 `-w` 输出保留等价行行号（已验证：` a`, `     b`, ` c`, `+d`）。`diffRawNumstat` 对非空但零 raw 记录的流（如 `-w` 下的 numstat-only 形状）返回 ok=false 走两调用回退，避免静默丢文件。

## UI

- `Options.IgnoreWhitespace bool`；`OptionsFromEnv`：`DIFFWALK_WHITESPACE` trim+lower 为 `ignore`/`1`/`true` 为 true，其余 false。`New` 写入 `diffState.diffIgnoreWS`。
- `diffWhitespaceKey`：翻转 `m.diffIgnoreWS`；若 `m.diffShowing()`：置 `diffLoading=true` 并返回 `m.reloadCmd()`（重读变更列表 + 刷新当前 diff，走既有 reload/load 管线）；reload 失败分支清 `diffLoading`（保留旧 diff，页面不卡在 rendering…）；`diffLoadedMsg` 因 scope 过期被丢弃且文件仍在变更集时按当前状态重发加载。fingerprints、审阅标记与 outdated 计算始终基于未过滤的完整变更集（ignoreWS 开启时用 `ListChangedRangeOpts(..., false)` 取 `outdatedFiles`），因此切换视图不会把纯空白文件上的评论翻成 outdated 或丢失其审阅标记；`files` 列表与文件 diff 才使用 `-w` 结果。
- `loadCmdModeOpt` 的 `repo.FileDiff` 调用改用 ignore 变体；`reloadInput` 的 `ListChanged` 加 `ignoreWS` 参数。
- 标题 badge：diff 标题追加 `{text: m.modeBadge("ignore-ws"), raw: true, badge: true}` 仅在开启时非空（`ignoreWsBadge()` 返回 "" 或 `m.modeBadge("ignore-ws")`），复用上一轮 badge 从右丢的裁剪顺序（布局 badge 先丢，ignore-ws 最右最后丢？按加入顺序决定：compare、layout、ignore-ws 时 ignore-ws 最先丢——可接受：窄屏优先保 compare/layout；宽屏三者都显示。测试断言宽标题含 `[ignore-ws]`，关闭时不含）。
- keymap：`{ID: "diff-whitespace", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "w", ReadmeKeys: "`w`", HintKey: "w", Short: "whitespace", Long: "toggle ignoring whitespace-only changes", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffWhitespaceKey, "w")}}`；idle hint 放在 diff-layout 之后。hint_builder_test.go 更新 `diffDefault`。
- README 配置表 + diff 说明 + `--help` usageTail 加 `DIFFWALK_WHITESPACE`；`UPDATE_README=1` 生成 keys。

## 测试

- `internal/git/git_whitespace_test.go`：两文件（纯缩进变更 + 实质变更），`ListChangedOpts(ignoreWS=true)` 只列实质变更文件；`FileDiffOpts(..., true)` 对纯空白文件无改动行，实质变更文件含 `+two`；`ignoreWS=false` 保持旧行为；untracked 文件 `-w` 路径正常；staged 纯空白新文件的 `-w` 流解析无空路径。
- `internal/ui/diff_whitespace_test.go`：OptionsFromEnv 解析；按键翻转 + 返回 reloadCmd、`diffLoading` 置位、reload 结果后 diff 内容切换；标题 badge 显示/隐藏；hint 含 `whitespace`；模态隔离（编辑器/搜索输入 w 不进切换）；reloadInput 捕获 ignoreWS；切换后活动评论不变 outdated、审阅标记保留；reload 错误清 `diffLoading`；树页 w 不触发。
- 文档一致性测试（README 配置表含 `DIFFWALK_WHITESPACE`、keys 含 `w` 行、--help 含变量）。
