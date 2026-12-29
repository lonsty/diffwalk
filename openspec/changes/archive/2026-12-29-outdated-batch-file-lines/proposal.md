# Proposal: 过期注释行读取批量获取

## Why

`comment.ComputeOutdated` 对每个锚定注释按 (side rev, path) 调用 `repo.FileLines`：rev 非空的每次触发一个 `git show rev:path` 进程，多个注释在同一文件时虽有按 (rev,path) 缓存，但不同文件仍逐一 spawn。成熟工具（如 git 自身、lazygit）批量读取对象避免 O(注释数) 进程。基线/头部文件 blob 的指纹（blob hash）已在 `AnchorBlobs` 中，行文本只需一次批量 `git cat-file --batch` 或 `git show` 批量。

## What Changes

- 为 `git.Repository` 增加批量读取多个 (rev, path) 文件内容的接口，使用单个 `git cat-file --batch` 进程；工作树（rev 为空）按文件直接读盘。
- `ComputeOutdated` 先收集需要校验的 (rev, path)，批量预取文件行后再逐个注释判定；失败/缺失语义与逐文件 `FileLines` 一致（文件不存在或读取失败按缺失处理，空文件为 0 行）。
- 保持 `ComputeOutdated` 函数签名与结果语义不变。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `comment-storage`: 过期注释推导批量读取锚定文件行，减少 git 进程数量且结果语义不变。
