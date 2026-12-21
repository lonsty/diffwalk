# Tasks

## 1. 插件目录与脚本

- [x] 1.1 创建 `claude-plugin/.claude-plugin/plugin.json`、`README.md`、`commands/open.md`、`scripts/open-diffwalk.sh`
- [x] 1.2 生成 `claude-plugin/.claude-plugin/icon.png` 以通过 `claude plugin validate --strict`
- [x] 1.3 编写脚本行为测试（假 diffwalk/假 tmux/临时 git 仓库/非 tmux/无依赖分支）

## 2. 文档

- [x] 2.1 根 README 增加 Claude Code 插件一节：调研结论、安装方式（`claude --plugin-dir`、marketplace、`CLAUDE_CODE_PLUGIN_DIRS`）、`/diffwalk:open` 用法与限制
- [x] 2.2 规范 delta 校验通过（`openspec validate --strict`）

## 3. 审查与验证

- [x] 3.1 运行 `/code-review`（low）并修复发现的问题及补充回归测试
- [x] 3.2 运行 CI 检查：`gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test ./...`、两个 build，以及 `bash -n claude-plugin/scripts/open-diffwalk.sh`、`claude plugin validate --strict claude-plugin`
- [x] 3.3 归档 change：`openspec archive claude-code-plugin --yes`，`openspec validate --specs`
