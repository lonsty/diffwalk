# Spec Delta

## ADDED Requirements

### Requirement: comment --path 支持 glob 与目录前缀
comment 子命令的 `--path` MUST 同时支持既有目录/文件前缀匹配（不含 `*`、`?` 且不含
带闭合 `]` 的 `[...]` 字符类的值，`dir` 匹配 `dir` 与 `dir/...`，字面前缀匹配优先）
与 gitignore 风格 glob（语义与 `mark add --path`、`stats --path` 一致：`*`/`?`/`[...]`
单段、`**` 跨段、区分大小写；glob 值每条 flag 是一个整体模式，不按逗号拆分；普通值
仍可按逗号拆分）；多个 `--path` 取并集；非法 glob MUST 在参数校验阶段以退出码 2 失败。

#### Scenario: glob 匹配测试文件
- **WHEN** 存在 `pkg/x_test.go` 与 `pkg/x.go` 的评论，运行 `diffwalk comment list --path '**/*_test.go' --json`
- **THEN** 只返回 `pkg/x_test.go` 的评论

#### Scenario: 前缀匹配保持不变
- **WHEN** 运行 `diffwalk comment list --path pkg --json`
- **THEN** 仍返回 `pkg/` 下全部文件的评论（含 `pkg/x_test.go` 与 `pkg/x.go`）

#### Scenario: 字面方括号目录仍按前缀匹配
- **WHEN** 存在 `app/[slug]/page.tsx` 的评论，运行 `diffwalk comment list --path 'app/[slug]' --json`
- **THEN** 返回该文件的评论（字面前缀优先于字符类解释）

#### Scenario: 非法 glob
- **WHEN** 运行 `diffwalk comment list --path 'pkg/*.go/'`
- **THEN** 退出码 2，stderr 说明非法 --path pattern
