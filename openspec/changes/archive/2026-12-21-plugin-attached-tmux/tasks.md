# Tasks

## 1. 实现

- [x] 1.1 更新 `claude-plugin/scripts/open-diffwalk.sh`：`$TMUX` 为空时通过 `tmux list-clients` 选择 focused/attached 客户端会话并用 `-t <session>` 分屏
- [x] 1.2 新增脚本测试（fake tmux 模拟 attached/focused 客户端、无客户端分支）
- [x] 1.3 更新 `claude-plugin/README.md` 与根 README 说明回退行为

## 2. 验证

- [x] 2.1 `/code-review`（low）并修复发现
- [x] 2.2 CI：`gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test ./...`、两个 build、`bash -n`、`claude plugin validate --strict claude-plugin`
- [x] 2.3 归档 change 并 `openspec validate --specs`
