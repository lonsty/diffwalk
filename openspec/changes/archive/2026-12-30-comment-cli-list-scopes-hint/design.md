# Design

- 在 `cmdList` 文本空分支处：仅当 `len(statusFilter)==0 && len(comments)==0` 时读取 `db.ListScopes()`，过滤 `Comments==0` 与当前 `spec.key`；最多取 3 个键，超出追加 `, …`，格式：`stored scopes: a, b, c · run diffwalk comment scopes`（独立一行，`no comments` 行保持原样）。单数/复数不需要区分（消息是固定句式）。
- 不改变 `no comments` 行本身以便现有测试/脚本匹配前缀；提示紧随其后。
- 测试：`TestCommentCLIListEmptyHintsStoredScopes`：新库 `list` 输出仅 `no comments`（不含 `stored scopes`）；写入另一个范围评论后 `list --scope missing` 输出 `no comments` 与提示含 `other`；`--json` 仍为 `[]`。

- 测试注意：运行环境预设 `NO_COLOR=1`，会使 UI 主题/颜色断言失败（与本次改动无关）；CI 等价检查使用 `env -u NO_COLOR go test -race ./...`。
