# Spec Delta

## ADDED Requirements

### Requirement: --debug-diff 诊断输出可测试且错误写标准错误

`diffwalk --debug-diff [--compare MODE] [base] [head]` 的诊断逻辑 MUST 可注入标准输出、标准错误、工作目录与仓库发现函数（不直接调用 `os.Exit`），以便测试覆盖；输出字段与行格式 MUST 与旧实现一致（`repo root`/`compare`/`merge-base`/`base`/`head`/`git diff`/`ignore`/`files` 及每文件行含 low-attention `h` 标记、状态字母、`+N -M` 与重命名 `<- old`）；未知 `--compare` 值与变更列表失败 MUST 返回退出码 1 并将错误写到标准错误（不再写标准输出）；不在 git 工作树内时 SHOULD 输出 `repo root : (none …)` 与 `repos` 计数并返回 0。

#### Scenario: 仓库内诊断输出
- **WHEN** 在含变更（含 low-attention 与重命名）的临时仓库中运行 `diffwalk --debug-diff`
- **THEN** 退出码 0，标准输出包含 `repo root`、`compare   : two-dot`、`merge-base`、`files     : N (M low-attention)` 及每个文件行，low-attention 行带 `h` 标记，重命名行带 `<- old`

#### Scenario: compare 模式与错误
- **WHEN** 运行 `diffwalk --debug-diff --compare three-dot` 或 `diffwalk --debug-diff --compare bogus`
- **THEN** 前者输出 `compare   : three-dot` 且退出码 0；后者退出码 1，标准错误含 `unknown compare mode`，标准输出无该文本

#### Scenario: 仓库外与引用失败
- **WHEN** 在非 git 目录运行 `--debug-diff`，或在仓库内传入不存在的 base 引用
- **THEN** 前者输出 `repo root : (none …)` 与 `repos     : 0` 并退出码 0；后者退出码 1 且标准错误非空
