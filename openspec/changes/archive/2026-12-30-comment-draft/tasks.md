# Tasks: comment review 与 mark list 增强

- [x] 1. 抽取 mark.go 的只读变更文件/指纹加载 helper 供 mark 与 review 复用
- [x] 2. 实现 `diffwalk comment review`（cmd/diffwalk/comment_review.go + comment.go 分派 + usage）
- [x] 3. 实现 `mark list --stale` 与 `mark list --scope KEY`，更新互斥校验
- [x] 4. 测试：comment_review_test.go + mark_test.go 增量用例 + 只读不建库
- [x] 5. README 更新 `## Comment CLI` / `## Mark CLI`
- [x] 6. 同步 spec 并归档，门禁通过
