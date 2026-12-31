# Proposal: ignore init --repo 仓库级模板 + LoadEffectiveIgnoreRules 错误分层

## Why

`diffwalk ignore` 已支持仓库级 `.diffwalkignore` 分层规则，但用户只能手写该文件；`ignore init` 只写全局配置。成熟工具（`npm init` / `ruff config` / `golangci-lint`）会提供仓库级初始化模板。同时 `LoadEffectiveIgnoreRules` 目前只返回一个 `error`，调用方无法区分“全局配置不可读”与“仓库本地文件不可读”，`ignore rules` 又自己重新读了一遍文件（与 `LoadEffectiveIgnoreRules` 重复逻辑），容易出现两处行为漂移。

本轮：
1. 新增 `diffwalk ignore init --repo`：在仓库根目录写 `.diffwalkignore` 注释模板（只用本地规则：注释头说明本地规则追加在全局/默认后、`!pattern` 可覆盖，加少量示例规则），不覆盖已存在文件（退出 1 点名路径），必须在仓库内（非仓库退出 2）；`ignore init` 无 `--repo` 仍只写全局配置。
2. `internal/diff` 新增结构化分层加载：`IgnoreLayersGlobal`, `IgnoreLayersRepo`, `LoadIgnoreLayers(globalPath, repoDir) (layers, error)`（及保留旧 `LoadEffectiveIgnoreRules` 作为薄包装 getter，行为不变）；`ignore rules` 改用单次 `LoadIgnoreLayers` 读取全局+本地规则，不再重复读文件，保持输出（含 repo 规则与来源）一致。
3. `ignore rules`/`ignore path`/`ignore check` 以及 `doctor` 在新 API 上继续报告错误：全局文件不可读仍报错；本地文件不可读报错并指明本地路径（现有 `errors.Join` 文本保留关键子串）。

## What Changes

- `internal/diff/ignore.go`：新增 `RepoIgnoreTemplate()`（本地模板文本，含 `# diffwalk repository ignore rules` 头、语法说明与 `!pattern` 覆盖示例）、`WriteRepoIgnoreFile(repoDir)`（创建 `.diffwalkignore`，`O_EXCL` 不覆盖，错误 wrap `os.ErrExist`）；新增 `IgnoreLayers` 结构与 `LoadIgnoreLayers(globalPath, repoDir)`，返回全局规则集、本地规则集（有本地文件时非 nil）、合并后的有效规则与 error；`LoadEffectiveIgnoreRules` 改为调用 `LoadIgnoreLayers` 返回合并结果与原错误。
- `cmd/diffwalk/ignore.go`：
  - `ignoreUsage` 增加 `ignore init [--repo]`，说明 `--repo` 在仓库根写 `.diffwalkignore`，非仓库退出 2，已存在退出 1。
  - `cmdInit` 解析 `--repo` 布尔标志；有 `--repo` 时 `discoverFromDir(c.dir)`，非仓库报错退出 2；调用 `diff.WriteRepoIgnoreFile(repo.Dir)`；已存在 `ignore repo config already exists: <path>` 退出 1；成功 `wrote <path>` 退出 0。未知标志/多余参数退出 2。
  - `cmdRules` 改用 `diff.LoadIgnoreLayers(src.Path, repoDir)` 单次读取；`repoRules` 从 layers 的本地规则集取得（源 `repo`）；`rules` 数组为合并后的规则；来源/路径/存在字段不变；全局或本地读取错误保持退出 1 与原错误文本（含 `directory`/permission 子串）。
  - `cmdCheck` 保持调用 `LoadEffectiveIgnoreRules`（等价于新层 API）。
- completion：`ignore init` 支持 `--repo`（bash/zsh/fish 的 subFlags `init` 加 `--repo`）。
- README Ignore CLI 段与 spec delta（`ignore-config`）更新。
- 测试：`internal/diff/ignore_layers_test.go`（模板可解析、`WriteRepoIgnoreFile` 创建/不覆盖/权限、`LoadIgnoreLayers` 各层与错误、`LoadEffectiveIgnoreRules` 兼容）、`cmd/diffwalk/ignore_repo_init_test.go`（`init --repo` 成功/二次失败/非仓库退出 2/模板不含默认规则生效为仅本地规则/`rules --json` 单次读取仍正确/全局与本地不可读错误）。

## Assumptions

- `init --repo` 的模板只含注释与示例规则（不复制全局默认规则），因为本地文件是“追加”层；模板本身解析为空规则集，写入后不影响现有行为（除注释外不改变低关注判定）。
- 保持 `LoadEffectiveIgnoreRules` 公开签名不变，避免破坏现有调用方与测试；新增 API 供新代码使用。
- `--repo` 与位置参数/未知标志组合按现有 usage 错误规则退出 2。
