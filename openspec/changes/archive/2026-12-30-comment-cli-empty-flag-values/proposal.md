# Proposal: comment CLI 统一拒绝空值标志（--scope=/--base=/--head=/--compare=/--as=/--out=）

## Why

`--status=`、`--path=`、`--author=` 已经以退出码 2 拒绝空值（缺失值/用法错误），但 `--scope=`、`--base=`、`--head=`、`--compare=`、`--out=`、`--as=` 空字符串被 `parseFlags` 当作“未提供”或静默处理：例如 `--scope="$SCOPE"` 在变量为空时不会报错，而是静默退回从工作树推导范围，输出到错误范围的数据；`--compare=` 退回默认 two-dot；`--out=` 则被当作没写文件、改为打印到 stdout；`--as=` 报 `--as required`（语义勉强对但信息不指向空值）。脚本拼装参数时很容易踩坑。成熟 CLI 对显式传入的空值参数一律视为用法错误并以退出码 2 报告。本变更让所有带值标志在显式传空（`--flag=` 或 `--flag ""` 或全空白）时统一以退出码 2 失败并提示需要非空值，同时保留不传该标志的默认行为。

## What Changes

- `cmd/diffwalk/comment.go`：`parseFlagsMulti` 在得到值标志（`values`）后检查 `strings.TrimSpace(val) == ""` → 返回 `flag --NAME needs a value` 错误（由各命令的 `parseFlags` 错误分支统一打印并退出码 2）。适用于 `--scope`、`--base`、`--head`、`--compare`、`--out`、`--as`、`--message`（`--message ""` 已在 reply/edit 内检查为空并报各自文案——`parseFlags` 先拦截会改变现有错误文案与测试断言：保留 `--message` 的现有专用错误文案，即对 `message` 不拦截，交给命令自身；`--message -` 正常）。具体保留名单：仅 `message` 不在此处拦截。
- 各命令原有 `--status`/`--path`/`--author` 空值检查保留（multi 标志不进 `values`）；行为不变。
- `deriveScope` 等无需改动。
- 更新 `commentUsage` 说明（一句：explicit empty flag values are usage errors）与 README `Comment CLI` bullet。
- 新增/更新测试 `TestCommentCLIEmptyFlagValues`：对 `list`/`export`/`scopes`(无值标志跳过)/`summary`/`show`/`reply`/`edit`/`resolve`/`reopen`/`delete` 覆盖 `--scope=`、`--base=`、`--head=`、`--compare=`、`--out=`、`--as=`、`--flag "   "` 均退出码 2 且 stderr 含 `needs a value`；`--message=` 仍走原有 `reply message is empty`/`comment message is empty` 退出码 2；显式空值不产生任何数据库写入。

## Assumptions

- 未知标志/缺值（`--scope` 后没有参数）保持现有 `flag --scope needs a value` 文案（仅在 `=` 形式与空字符串时新增相同文案语义）。
- 仅 CLI 层拦截，不影响 store/git 层。
