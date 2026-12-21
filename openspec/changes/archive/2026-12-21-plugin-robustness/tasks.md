# Tasks

- [x] 1.1 更新 `claude-plugin/commands/open.md`：移除 `$ARGUMENTS` 动态拼接，说明目录来自会话环境
- [x] 1.2 重写 `claude-plugin/scripts/open-diffwalk.sh`：后端探测（tmux/zellij/wezterm/kitty）、同目录去重、`DIFFWALK_PLUGIN_NEW`、无后端指引、tmux 标记 `@diffwalk_dir`
- [x] 1.3 扩展 `internal/plugin/plugin_test.go` fake 后端测试覆盖各后端、复用、强制新建、无后端、错误分支
- [x] 1.4 更新根 README、`claude-plugin/README.md`、`claude-plugin/.claude-plugin/plugin.json` 描述如需要
- [x] 1.5 `/code-review low`、CI 全套（含 `bash -n`、`claude plugin validate --strict claude-plugin`、marketplace 校验）、归档并 squash 推送
