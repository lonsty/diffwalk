# Spec Delta

## ADDED Requirements

### Requirement: diffwalk ignore init --repo 仓库级忽略模板

`diffwalk ignore init --repo` SHALL 在当前仓库根目录创建 `.diffwalkignore` 注释模板（只含注释与示例规则，不复制全局默认规则），模板说明本地规则追加在全局/内置默认规则之后、`!pattern` 可覆盖以及 `.gitignore` 风格语法，且模板本身解析后不含生效规则；成功后输出 `wrote <path>` 并以退出码 0 结束。目标文件已存在时 MUST NOT 覆盖，以退出码 1 失败并点名路径；不在仓库内运行时 MUST 以退出码 2 失败；未知标志或多余参数 MUST 以退出码 2 失败；无 `--repo` 的 `diffwalk ignore init` 仍只写全局配置。`internal/diff` SHALL 提供 `LoadIgnoreLayers(globalPath, repoDir)` 分层加载（全局层、本地层、合并后的有效规则）供 `ignore rules` 单次读取两层规则，`ignore rules` 输出与错误语义保持不变；全局或本地配置不可读/为目录时继续报告错误。

#### Scenario: 仓库初始化与不覆盖
- **WHEN** 仓库内尚无 `.diffwalkignore`，用户运行 `diffwalk ignore init --repo` 两次
- **THEN** 第一次在仓库根创建 `.diffwalkignore` 并输出 `wrote <path>`、退出 0；第二次退出 1 提示已存在，文件内容不变

#### Scenario: 非仓库与参数错误
- **WHEN** 在仓库外运行 `diffwalk ignore init --repo`，或运行 `diffwalk ignore init --repo extra` / `--bogus`
- **THEN** 以退出码 2 失败并输出 usage/错误信息

#### Scenario: rules 单次分层读取
- **WHEN** 仓库根存在 `.diffwalkignore` 含 `*.md`，运行 `diffwalk ignore rules --json`
- **THEN** 输出仍含 `repoPath`/`repoExists:true`/`repoRules`（pattern `*.md`、source `repo`），`rules` 含合并后的默认与本地规则，退出 0
