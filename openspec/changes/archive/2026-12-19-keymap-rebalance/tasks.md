# Tasks

## 1. diff 页与 outdated 模式键位

- [x] 1.1 `internal/ui/diff.go` 的 `updateDiff` 增加 `case "s"`/`case "t"` 打开 source/target ref picker；确认或取消均回到 tree。验证：新增测试断言 diff 页 `s`/`t` 打开对应端 picker，确认后停留 tree；outdated 模式内 `s`/`t` 不触发 picker。
- [x] 1.2 `internal/ui/comment_outdated.go` 的 `updateReattachKey` 将下一条/上一条从 `s`/`tab`、`S`/`shift+tab` 改为 `}`、`{`；`internal/ui/keymap.go` 更新 `outdated-skip`（`}` next）并新增 `outdated-prev`（`{` prev），`diff-outdated` Long 更新；`internal/ui/pagespec.go` 的 outdated hint 顺序更新（`↑↓ move ⏎ attach } next { prev x resolve d delete esc cancel`）。验证：新增/更新 `outdated_test.go`、`reattach_mouse_test.go`、`comment_counts_test.go` 中跳过用例为 `}`/`{`，断言 `s`/`S`/`Tab` 不跳过。

## 2. tree 页键位

- [x] 2.1 `internal/ui/tree.go`：未审阅跳转由 `u` 改为 `n`（下一个）/`N`（上一个），`jumpNextUnreviewed` 接收方向参数并循环；删除 `case "u"`。验证：`tree_filter_test.go` 未审阅用例改为 `n`/`N` 并覆盖向上循环；断言 `u` 不再跳转。
- [x] 2.2 `internal/ui/tree.go` + `internal/ui/model.go`：忽略配置生成键 `i`→`I`，`confirmIgnoreConfig.confirmKey()` 返回 `"I"`、`prompt()` 文案 `I confirm`，`emptyTreeLines` 提示 `I generate ...`；`keymap.go` `tree-ignore` 更新为 `I`。验证：`ignore_ui_test.go` 与 `keymap_test.go` 用例更新为 `I`，断言 `i` 在 tree 无动作。

## 3. repo picker 与页脚描述修复

- [x] 3.1 `internal/ui/repo_picker.go` 支持 `shift+down` 全展开、`shift+up` 全折叠；`keymap.go` 新增 `repo-expand-all` 条目。验证：`repo_picker_test.go` 新增全展开/全折叠测试。
- [x] 3.2 `keymap.go` 为 `tree-source-target` 补 `HintKey: "s/t"`、`Short: "refs"`；`keymap_single_source_test.go` 增加守卫：所有 `HintKey != ""` 的条目必须有非空 `Short`。验证：`TestKeymapHintIDsResolve`、新增守卫测试通过。

## 4. 文档与整体验证

- [x] 4.1 更新 README（`UPDATE_README=1 go test ./internal/ui/ -run TestReadmeKeymapUpToDate`）并检查 README 叙述中 `i`/`u`/`s`/`Tab` 相关说明；运行 `go test ./internal/ui/ -run 'TestKeymap|TestReadme'` 通过。验证：键位块同步。
- [x] 4.2 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test ./...` 全部通过。验证：命令退出码 0。
