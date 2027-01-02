# Design

## 决策

- 参考：同项目 `comment <sub> --help` 的独立结构化文档（`USAGE` / `OPTIONS` / `NOTES`），clap/gh 的选项表和分节风格。
- `ignoreDoc()`、`ignoreCheckDoc()`、`ignoreRulesDoc()`、`ignorePathDoc()`、`ignoreInitDoc()` 返回 `usageDoc`；`ignoreUsage = ignoreDoc().render()`，`ignoreSubDoc(sub)` 直接返回对应 `usageDoc`（`helpCLI` 与 `ignoreCLI` 都用 `usageDocTextFor` 渲染）。
- `OPTIONS` 用 `usageDef(key, desc)` 对齐；各子命令文档的 `OPTIONS` 只列自己接受的 flag（按实际 parseFlags 结果核对：check = json/jsonl/quiet/stdin/null；rules = json/jsonl/count/source；path = json/jsonl；init = repo）。
- `NOTES` 保留行为说明（退出码 0/1/2、`--json`/`--jsonl` 形状与互斥、全局与仓库 ignore 文件的层级、只读保证/init 不覆盖现有文件）。
- 保留 `ignoreCLI` 现有错误文案与退出码；帮助文档文本尽量沿用旧的段落与说明，仅重组为分区结构。

## 边界

- 不改 ignore 检查/规则/路径/init 的实现、输出与退出码。
- 不改其它命令组帮助、帮助渲染/配色/换行管线。
