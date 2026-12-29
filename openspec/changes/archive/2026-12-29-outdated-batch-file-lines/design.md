# Design

## Context

`comment.ComputeOutdated` 的 `readLines(rev, path)` 按 (rev,path) 缓存调用 `repo.FileLines(rev,path)`：`rev==""` 时读工作树文件，`rev!=""` 时 `git show rev:path` 每文件一个进程。

## Goals / Non-Goals

**Goals:**

- rev 非空的锚定文件以一次 `git cat-file --batch` 批量取回内容并切分为与 `FileLines` 相同的行语义（去尾部换行、每行去尾部 `\r`、空文件零行）。
- rev 为空（工作树）仍按文件读盘。
- 结果与原 `FileLines` 逐字节一致；缺失/失败返回 ok=false。

**Non-Goals:**

- 不改 outdated 判定规则、不重定位注释、不改 store。

## Decisions

- `git.Repository` 新增 `FileLinesBatch(revs []string, paths []string) []([]string, bool)` 或更简单的 `FileLinesAt(rev string, paths []string) map[string][]string`（只返回成功读取的路径，缺失从 map 缺席）——按单个 rev 批量，调用方按 rev 分组（通常只有 head rev 与 baseRev 两个 rev）。
  - `git cat-file --batch` 输入每行 `rev:path`，输出 `<sha> <type> <size>\n<content>\n` 或 `<input> missing\n`；逐条解析，content 按 `FileLines` 规则切行。
  - 备选：`git show rev:path rev:path2 ...` 输出无分隔难以解析 → 用 cat-file --batch。
  - 路径含换行时无法放入 --batch 行协议（罕见）：退回逐文件 `FileLines`。
- `ComputeOutdated` 入口预扫描所有 comments 的 (rev, path) 需求（仅 inRange 且 blob 匹配且行号>0 且 line<=? 的才真的需要读取），按 rev 分组批量取回为 cache，再执行现有循环，`readLines` 先查 cache。
  - 注意：仍需 `FileLines` 兜底（比如单测直接调用 readLines 的场景不会出现；cache miss 时调用 repo.FileLines 保底）。
- 保留 `FileLines` 方法及行为。

## Risks / Trade-offs

- [cat-file 解析与 FileLines 切行不一致] → 测试覆盖 CRLF、空文件、无尾换行、非 ASCII、缺失文件、多文件混合。
- [注释数很多时一次全部预取大文件内存] → 只预取 quote 校验确实需要的 (rev,path)；已有按文件缓存，规模与逐文件一致。
