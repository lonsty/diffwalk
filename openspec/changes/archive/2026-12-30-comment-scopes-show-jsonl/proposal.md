# Proposal: comment scopes 与 show 支持 --jsonl 逐条输出

## 目标

为 `diffwalk comment scopes` 与 `diffwalk comment show` 增加 `--jsonl`：
- `scopes --jsonl`：把分页/排序/过滤后的已存范围按列表顺序逐条输出为紧凑 JSON 对象（字段与 `--json` 数组元素一致：`key/mode/kind/base/comments/updatedAt`），空结果输出 0 行；互斥 `--json` 与 `--prune`（退出 2）。
- `show --jsonl`：把指定评论（一个或多个 id）按输入顺序逐条输出为紧凑 `cliComment` 对象（与 `show --json` 的对象逐字段一致，含 outdated/outdatedUnknown），即使只有一个 id 也打印一行对象而非单个对象；缺失任一 id 仍先整体校验失败（退出 1）且不产生部分输出。

## 背景

`list`/`export`/`summary`/`review`/`stats` 与 `mark list` 都支持 `--jsonl` 供流式消费；`scopes` 与 `show` 目前只有 `--json`，脚本要解析整个数组或单对象包装。补齐后 comment CLI 的读取侧全部支持逐行管道。

## 范围

- `cmdScopes`：解析 `--jsonl` 布尔；与 `--json` 冲突（`--jsonl cannot be combined with --json`）、与 `--prune` 冲突（`--jsonl only applies when listing (not with --prune)`）；列表路径逐条 encode `cliScope`。
- `cmdShow`：解析 `--jsonl` 布尔；与 `--json` 冲突（`--jsonl cannot be combined with --json`）；复用现有 outdated 推导，逐条 encode `cliComment`（单 id 也是 1 行，不再包成单对象）。
- completion 为 scopes/show 加 `--jsonl`；usage 与 README 同步。

## 非目标

- 不改 `--json` 输出形态与排序/分页逻辑。
