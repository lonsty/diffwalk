# Tasks

- [x] 1. `internal/diff` 增加 `.diffwalkignore` 解析、Merge 与 `LoadEffectiveIgnoreRules`，规则携带 source。
- [x] 2. 更新 `cmd/diffwalk/ignore.go`（check/rules/path 报告仓库本地规则）与用法文本。
- [x] 3. 统一其余调用方（mark/stats/debug-diff/doctor/TUI）使用有效规则。
- [x] 4. 更新 README 与 usage 文档，补测试。
- [x] 5. 运行 gates、code review、修复发现，同步 spec（`ignore-config`）并归档交付。
