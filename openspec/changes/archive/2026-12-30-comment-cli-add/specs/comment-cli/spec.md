# Spec Delta

## ADDED Requirements

### Requirement: comment add 子命令新建行内评论

`diffwalk comment add --path PATH (--new N | --old N) --as NAME --message TEXT|- [--json] [--base REF] [--head REF] [--compare MODE]` SHALL 在当前范围新建行内评论线程。范围 MUST 由工作树推导（可传 `--base`/`--head`/`--compare`），显式 `--scope` MUST 以退出码 1 拒绝；`--path` MUST 在变更集内，`--new N` 或 `--old N` MUST 为正整数且该行 MUST 在 raw unified diff 中（含上下文行），两者互斥且必选其一。

#### Scenario: 新建评论成功
- **WHEN** 当前范围中 a.txt 第 2 行是新增行，用户运行 `diffwalk comment add --path a.txt --new 2 --as Claude --message "missing error check"`
- **THEN** 退出码 0，标准输出为 `added <id> (a.txt new 2, open)`，`comment show <id> --json` 返回 old=0、new=2、quote 为该行完整原文、非空 blob、author=Claude、source=claude，`comment list` 包含该评论

#### Scenario: 上下文行、修改行与删除行锚点
- **WHEN** 用户分别对上下文行运行 `--new 1`，对修改行（新旧行数相同的 hunk 中成对的 `+` 行）运行 `--new N`，对删除行运行 `--old M`
- **THEN** 上下文行与修改行评论同时记录 old 与 new 行号，删除行评论记录 old=M、new=0，三者的 quote 均为 raw diff 行原文

#### Scenario: 重复锚点与非法目标
- **WHEN** 同一锚点已有评论（active 或 outdated）时再次 add，或路径不在变更集、行号不在该文件 diff 中，或显式传入 `--scope`
- **THEN** 分别以退出码 1 失败，错误信息指出既有评论 id 或不可用的目标/范围，且不写入新评论

### Requirement: comment add 的锚点归属与输出

`comment add` MUST 从 raw unified diff 提取 `Quote`（去掉前缀与末尾 `\r`，保留 tab 与行尾空格），上下文行 MUST 同时记录 old 与 new 锚点，新增行仅 new，删除行仅 old，修改行同时记录 old 与 new，`Blob` MUST 为锚定侧 blob hash。写入 MUST 复用 `store.CreateComment`（author 为 `--as`，source 为 `claude`，body 去首尾空白后非空，`--message -` 读 stdin）。文本输出 MUST 为 `added <id> (<path> new:N, open)`（old 侧为 `old:N`），`--json` MUST 输出与 `show --json` 相同的单个评论对象；参数错误 MUST 以退出码 2 失败且不修改数据库。

#### Scenario: JSON 输出
- **WHEN** 用户以 `--json --message -` 从标准输入读取多行消息成功创建评论
- **THEN** 标准输出为可解析为 `show --json` 同构的评论对象，正文包含多行消息

#### Scenario: 参数错误不写库
- **WHEN** 用户缺少 `--new`/`--old`、同时给出两者、给非正整数行号、空消息、缺 `--as` 或多余位置参数
- **THEN** 各命令以退出码 2 失败，评论数量保持不变
