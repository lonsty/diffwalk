# Tasks

## 1. 状态单元

- [x] 1.1 `internal/ui/model.go`：定义并内嵌 `changeListState`、`headerState`、`frameState`、`inputState`，移除对应平铺字段
- [x] 1.2 更新直接 `model{...}` 字面量构造（`repo_picker.go` 与测试/基准中的构造点）以使用内嵌单元字段

## 2. 约束与验证

- [x] 2.1 扩充 `internal/ui/feature_units_test.go` 新增 `TestModelIsThinShell` 断言顶层直接字段白名单与内嵌状态单元字段归属
- [x] 2.2 运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test ./...` 全部通过
- [x] 2.3 按流程 code-review、同步 specs、归档并 squash 合入 master 后推送清理
