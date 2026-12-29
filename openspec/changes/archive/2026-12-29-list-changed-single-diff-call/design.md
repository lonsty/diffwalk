# Design

## Context

`ListChanged` 当前两次 `RawOut`：`diff --name-status -M -z`（parseNameStatusZ 建 entries）与 `diff --numstat -M -z`（parseNumstatZ 填 Added/Deleted/IsBinary）。注意：实测 `git diff --name-status --numstat -M -z` 只输出 name-status（后者覆盖前者），不能直接组合。可行的单次调用是 `git diff --raw --numstat -M -z`：raw 记录含状态字母与 old/new 对象/路径（`:<modes> <oldsha> <newsha> <status>\0<path>\0`，重命名带两个路径），numstat 记录含 added/deleted/path/oldpath。

## Goals / Non-Goals

**Goals:**

- 单次 git diff 调用得到 name-status 与 numstat 两段记录，结果 `[]diff.FileEntry` 与旧实现完全一致。
- 解析异常时回退旧的两调用路径。

## Non-Goals:**

- 不改 untracked 处理、匹配过滤、排序或 DiffRange。

## Decisions

- 新增 `parseDiffCombinedZ(out string, entries map[string]diff.FileEntry)`：先顺序解析 name-status 记录直到遇到 numstat 形态记录（含 `\t` 的 token）或结尾；剩余 token 按 numstat 解析规则填充 entries。更稳妥：分别按 token 特征识别——name-status 首 token 是状态码（单字母或 `R\d+`/`C\d+`），numstat 首 token 含 `\t`（`add\tdel\tpath`）或为 `add\tdel\t`。两段输出顺序固定为 name-status 在前，解析在首个含 `\t` 的 token 处切换到 numstat。
- 如果合并输出未解析出任何有效记录或与预期不符（例如某文件出现在一处却缺失另一处），回退到原有的两个独立调用（`diff --name-status -M -z` + `diff --numstat -M -z`）以保证兼容旧 git 与异常输出。
- 备选：`git diff --raw --numstat` 不包含状态字母以外的 rename score 语义；name-status 组合已足够。

## Risks / Trade-offs

- [git 版本行为差异] → 回退路径保留；测试覆盖新增/修改/删除/重命名/二进制/特殊路径，并校验只调用一次 diff。
- [解析复杂度] → name-status 与 numstat 解析器已有，复用并增加分段定位。
