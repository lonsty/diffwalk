# Spec Delta

## ADDED Requirements

### Requirement: 二级子命令 -h/--help 输出所属组 usage
`comment`、`ignore`、`mark` 的每个子命令及 `config` 的 `path/show/init/set/unset` 与
`stats` SHALL 接受 `-h`/`--help`（`--` 之前任意位置，优先于其他 flag/缺失值/未知 flag），
在 stdout 打印所属组 usage 并以退出码 0 结束，不发现仓库、不读写数据库或配置文件。

#### Scenario: 子命令 help flag
- **WHEN** 在非 git 目录运行 `diffwalk comment list --help`、`diffwalk mark list -h`
  与 `diffwalk ignore rules --help`
- **THEN** 均退出 0，stdout 含对应组 usage，stderr 为空

#### Scenario: help 优先于其他 flag 与值
- **WHEN** 运行 `diffwalk comment list --path --help` 或 `diffwalk comment list --bogus --help`
- **THEN** 退出 0 并输出 `diffwalk comment` usage

#### Scenario: -- 之后不识别 help、未知 flag 仍失败
- **WHEN** 运行 `diffwalk comment list -- --help` 或 `diffwalk comment list --bogus`
- **THEN** 均以退出码 2 失败
