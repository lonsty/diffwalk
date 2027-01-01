# Spec Delta

## ADDED Requirements

### Requirement: 评论概览排序结果按渲染帧缓存

comments overview 的可见行（排序 + 文本/状态过滤结果）SHALL 在模型内缓存，渲染一帧时 `commentsVisible()` MUST NOT 重复排序或重复过滤：标题段、正文视口与尾部行号在同一帧内复用同一份可见行快照。缓存 MUST 在评论数据、排序模式、文本过滤、状态过滤或外部重读（`rereadComments`）改变时失效，保证 `o`/`O` 排序、`s`/`S` 状态过滤、`/` 文本过滤与 CLI 写入后的重读行为与未缓存时逐字节一致。

#### Scenario: 渲染与行为一致
- **WHEN** 概览有 3 条评论，用户依次按 `o`、`s`、`/` 输入过滤词，并在外部修改评论后重读
- **THEN** 标题计数与状态分布、可见行顺序、光标位置与未缓存前完全一致，且每次渲染只计算一次可见行集合

#### Scenario: 缓存失效
- **WHEN** 评论被新增、删除、解决或重读替换后
- **THEN** 下一次 `commentsVisible()` 返回更新后的行集合，不残留旧缓存
