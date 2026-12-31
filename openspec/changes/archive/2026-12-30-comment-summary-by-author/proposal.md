# Proposal: comment summary --by-author 按作者汇总

## 背景

`comment summary` 目前只能按路径或目录（`--by-dir [--depth N]`）汇总评论计数，而团队评审时常见问题"每位审阅者/代理还剩多少 open 评论、谁提的最多"只能靠外部脚本过滤 `comment list --json` 再统计。`comment list` 已能按 `--author` 过滤，汇总侧缺一个对应的分组维度。

## 目标

`diffwalk comment summary --by-author` 按根消息作者（`RootAuthor`，空作者归为 `unknown`）聚合 `total`/`open`/`resolved`/`outdated`：
- 文本、`--json`（新增 `byAuthor: true` 与 `authors` 数组，`paths` 保持 `[]`）、`--jsonl`（每行一个作者对象）同步输出；
- 复用现有 `--sort`/`--reverse`（按作者名字符串排序与计数排序）、`--limit`/`--offset` 分页与 `--status`/`--path`/`--author`/`--text`/`--since`/`--until` 过滤；
- 与 `--by-dir` 互斥（退出 2）；`--sort updated` 与 `--by-dir` 一样只适用于无分组模式（退出 2）。

## 非目标

- 不按回复作者（非根消息）拆分统计
- 不改 `comment list`/`scopes`/`stats`
