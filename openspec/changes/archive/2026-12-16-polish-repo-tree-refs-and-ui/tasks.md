# Tasks

## 1. 低关注文件忽略规则（internal/diff + internal/git）

- [x] 1.1 在 `internal/diff` 实现类 `.gitignore` 的规则解析与匹配（`IgnoreRules`、`ParseIgnoreRules`、`Match`）：空行/`#` 注释、`!` 否定、尾 `/` 目录规则、含 `/` 锚定、无 `/` 任意层级、`*`/`?`/`**` 通配、后规则覆盖先规则；实现 `DefaultIgnoreRules()`（等价于现有默认列表）与带注释的 `DefaultIgnoreFile()`；实现 `IgnoreConfigPath()`（`$XDG_CONFIG_HOME/diffwalk/ignore`，回退 `~/.config/diffwalk/ignore`）与 `LoadIgnoreRules(path)`（不存在→默认规则+nil；存在→替换默认；不可读→默认+错误）与 `WriteDefaultIgnoreFile(path)`（父目录创建、已存在返回 `os.ErrExist` 不覆盖）。验证：新增 `internal/diff/ignore_test.go` 覆盖默认规则等价、否定、目录、锚定、通配、替换语义、路径环境变量、写入/已存在/权限错误
- [x] 1.2 `git.ListChanged` 改为接收过滤函数（nil 不过滤）并据此标记条目，不再硬编码调用 `diff.IsNoisy`；`FileEntry.IsNoisy` 与主题/文案术语若改名（`LowAttention`）则全仓库同步；验证：`internal/git/git_test.go` 现有用例适配，新增自定义过滤器影响标记的用例；`internal/diff/diff_test.go` 改测默认规则

## 2. UI 接入忽略配置（internal/ui）

- [x] 2.1 `model` 在 `New`/`NewRepoPicker`/`openRepo` 加载忽略规则到 `m.ignore` 与 `m.ignoreErr`（加载失败显示提示但继续回退默认），`reload`/`reloadCmd` 用 `m.ignore` 过滤标记；`rebuild`/`counts`/`emptyTreeLines`/帮助/统计/`--debug-diff` 术语统一为“低关注文件”；验证：新增模型测试覆盖规则加载（用临时 XDG 配置）、自定义规则影响树、低关注空状态文案、配置不可读提示
- [x] 2.2 文件树页新增快捷键（`i`）按需生成默认忽略配置文件：写入成功/已存在分别给出可见提示（含文件路径），失败显示错误；不覆盖已有文件；`a` 仍切换显示；更新帮助页与 `--help`/README 中的 `a` 描述与新增 `i` 键描述；验证：新增模型测试覆盖生成成功、已存在不覆盖、失败提示与 `usage`/帮助文本

## 3. 顶部 ref chip 与相对位置（internal/git + internal/ui）

- [x] 3.1 `git.Ref` 增加 `Behind int`，`Resolved` 在分支+提交时用 `git rev-list --count Commit..Branch` 解析相对分支最新提交落后数（失败/非祖先保持 0），并能判断提交是否为分支最新提交（如 `Short` 与分支 tip 短 hash 相同）；补充 `Label`/chip 显示所需的稳定访问方法；验证：`internal/git` 新增临时仓库测试（分支 tip、落后 1/2 个提交、非祖先/未知提交、分离 HEAD）
- [x] 3.2 重写 `layout.go` 的 `refChip`/`refChipText` 显示语义：仅分支→`‹main›`；固定提交→`‹main@1c13fce›`，落后时追加 ` ~N`，即分支 tip 时省略后缀；仅提交→`‹1c13fce›`；工作区→`‹working tree›`；`refChipZones` 与渲染列保持一致；更新 `emptyTreeLines` 与 `--debug-diff` 相关输出；验证：新增/更新模型与 `viewport_test`（chip 区域与渲染列一致、各显示场景），`go test ./internal/ui` 通过

## 4. Ref 选择器默认焦点与滚轮按列（internal/ui）

- [x] 4.1 `newPicker` 默认 `p.col = 1`（高亮提交列，`wantCommit` 命中时定位到该提交；target 端默认光标落在 working tree 行；分支列 `bcursor` 仍定位当前/检出分支以加载提交）；搜索键 `/` 仍进入分支搜索并按既有行为处理；验证：新增测试断言打开选择器默认列、光标与 working tree 行位置，既有 picker 测试适配
- [x] 4.2 `handleMouse` 选择器滚轮按 `msg.X` 相对分支列宽判定指针列：分支列滚轮移动 `bcursor` 并触发 `loadCommits`（异步/缓存），提交列滚轮移动 `ccursor`；滚轮不改变键盘焦点 `p.col` 与另一列光标，两列视口偏移独立同步；验证：新增鼠标滚轮测试覆盖两列分别滚动、焦点不变、指针所在列与渲染列匹配（用 `pickerColumns` 与 `listIndexAt`）

## 5. 鼠标悬停与两级高亮（internal/ui + cmd）

- [x] 5.1 主题新增 `HoverBg`（dark/light 两套、与 `SelBg` 及既有颜色互不相同），保持每行宽度稳定；`cmd/diffwalk/main.go` 改用 `tea.WithMouseAllMotion()`；`model` 增加 hover 状态（树行/仓库行/选择器列行/chip），`handleMouse` 处理 `MouseActionMotion` 计算悬停目标（不触发点击），按键/点击/切页/离开时清除或重算；验证：新增模型测试覆盖运动事件更新 hover、悬停行渲染含 `HoverBg`、选中行仍为 `SelBg`、移动离开后清除、chip 悬停
- [x] 5.2 树、仓库树、选择器两列与标题栏 chip 渲染接入悬停轻高亮与选中深高亮（选择器按列分别处理，只有焦点列选中行用 `SelBg`，悬停行用 `HoverBg`）；`dev_preview.go` 支持 `hover:X,Y` 模拟运动事件；帮助页/README 更新鼠标交互说明（悬停提示、Shift 文本选择）；验证：模型渲染测试 + `preview` 构建下用 `hover:` 验证各页面输出

## 6. 仓库树图标（internal/ui）

- [x] 6.1 `style.go` 增加 `iconRepo`（仓库专用 Nerd Font 字形，``，nf-cod-repo），`renderRepoRow` 对仓库叶子使用它而不是 `iconFor(path)`；`DIFFWALK_ICONS=0` 时占位宽度保持不变；验证：新增仓库选择页渲染测试断言仓库行图标为 `iconRepo`（非 `iconDefault`/扩展名图标），关闭图标时不产生 PUA 字形且列宽对齐

## 7. 集成验证与文档

- [x] 7.1 更新 README（低关注文件规则与全局配置位置/格式/快捷键、ref chip 语义与示例、选择器默认焦点与滚轮、悬停/选中两级高亮、仓库图标与 `i` 键、`--debug-diff` 术语）与帮助页内容保持一致；运行 `gofmt -l .`、`go vet ./...`、`go vet -tags preview ./...`、`go test -race ./...`、`go build -trimpath ./cmd/diffwalk` 与 `-tags preview` 构建全部通过
- [x] 7.2 用构建产物与 `dev_preview` 验证：仓库选择页仓库图标渲染、顶部 chip 的分支/固定提交/相对位置/工作区显示、选择器默认高亮提交列与两列滚轮、悬停轻高亮与选中深高亮、`i` 生成配置文件与自定义规则覆盖默认规则；运行 `openspec validate --strict` 通过

## 8. 后续追加：比较模式与体验修正

- [x] 8.1 新增 `git.CompareMode`（two-dot 默认直接比较两端、three-dot 从 merge-base 比较目标端），`DiffRange`/`ListChanged`/`FileDiff` 支持模式；新增 `--compare` 启动参数、`[target-ref]` 位置参数与 `DIFFWALK_COMPARE` 环境变量；测试覆盖两种模式在分叉分支上的差异
- [x] 8.2 界面新增 `c` 键切换比较模式（diff 页切回文件树并提示），页面标题显示 `2-dot`/`3-dot`；审阅标记存储按模式隔离；更新帮助页、`--help`、README 与 `--debug-diff`
- [x] 8.3 保持 delta 真彩色输出（不传 `--true-color=never`）；仓库树叶子改用通用仓库图标 `nf-cod-repo`；`scaffold` 仅裁剪不补空白，减少 SSH 下帧字节数

## Workflow follow-up

- 完成实现后按项目流程审查、更新归档并合并到 master。
