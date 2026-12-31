# Tasks

- [ ] 1. `internal/diff`：新增 `RepoIgnoreTemplate`、`WriteRepoIgnoreFile`、`IgnoreLayers`、`LoadIgnoreLayers`，`LoadEffectiveIgnoreRules` 改为薄包装；新增 `ignore_layers_test.go`。
- [ ] 2. `cmd/diffwalk/ignore.go`：`ignore init --repo`（仓库发现、非仓库退出 2、已存在退出 1、成功输出路径）；`cmdRules` 改用 `LoadIgnoreLayers` 单次读取。
- [ ] 3. 更新 `ignoreUsage`、completion（`ignore init` 加 `--repo`）与 README Ignore CLI 段。
- [ ] 4. 新增 `cmd/diffwalk/ignore_repo_init_test.go` 覆盖成功/不覆盖/非仓库/参数错误/rules 分层/不可读错误。
- [ ] 5. 运行 gates、code review、修复发现，同步 spec（`ignore-config`）并归档交付。
