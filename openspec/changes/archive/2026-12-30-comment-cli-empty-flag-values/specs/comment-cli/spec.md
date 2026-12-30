# Spec Delta

## ADDED Requirements

### Requirement: comment CLI 显式空值带值标志以退出码 2 拒绝

`diffwalk comment` 的每个子命令对显式传入空值（`--flag=`、`--flag ""` 或仅空白）的带值标志（`--scope`、`--base`、`--head`、`--compare`、`--out`、`--as`）MUST 以退出码 2 失败并在标准错误输出 `flag --<name> needs a value`，MUST NOT 静默退回未提供该标志时的默认行为（例如推导当前工作树范围、写入默认文件或修改数据库）；`--message=` 空值 MUST 保持各命令既有的专用错误文案与退出码 2（`reply message is empty` / `comment message is empty`）；不传这些标志时行为 MUST 不变；`--status=`/`--path=`/`--author=` 保持既有空值退出码 2 行为。

#### Scenario: 空范围标志与空参数
- **WHEN** 用户运行 `diffwalk comment list --scope=`、`diffwalk comment show <id> --scope=`、`diffwalk comment export --base=`、`diffwalk comment summary --compare=`、`diffwalk comment delete <id> --as=` 或 `diffwalk comment resolve <id> --as "  " --dry-run`
- **THEN** 命令均以退出码 2 失败，标准错误含 `needs a value`，不修改数据库，标准输出为空

#### Scenario: 空输出路径与空消息
- **WHEN** 用户运行 `diffwalk comment export --out=` 或 `diffwalk comment reply <id> --as Claude --message=`
- **THEN** 前者退出码 2 并提示 `--out needs a value`（不写文件、不打印 Markdown）；后者以原有 `reply message is empty` 退出码 2 失败
