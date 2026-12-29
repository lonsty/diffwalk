# Proposal: 并行汇总仓库选择页状态

## Why

`scanRepos` 对每个发现的仓库串行执行一次 `git status --porcelain=v2 --branch -z`（`git.StatusSummary`）。扫描根下仓库较多时总耗时为 O(仓库数 × 单仓库 git 进程耗时)，选择页首次加载与手动刷新明显变慢。成熟工具（starship、lazygit 等）并发查询多仓库状态以隐藏子进程延迟。

## What Changes

- 仓库选择页扫描在发现仓库后并发获取各仓库状态摘要（限制并发度上限），结果按发现顺序组装后返回 `reposScannedMsg`。
- 单个仓库状态读取失败仍映射为 `RepoStatus{Err: true}`，不影响其他仓库，也不改变发现顺序或错误区分。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `repo-picker`: 扫描结果安装前的状态汇总并发执行，结果与串行一致且顺序稳定。
