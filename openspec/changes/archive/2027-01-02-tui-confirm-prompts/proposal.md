# Proposal

## Why

TUI 的二次确认提示（删除评论、批量删除、生成 ignore 配置、编辑器丢弃/退出确认）：目前都挤在状态栏主区的一句纯文本里（`delete comment? d confirm · any other key cancel`），键位提示不是键帽样式、没有任何警示色、没有左侧模式徽章；跟页脚其它模式的键帽式上下文提示（如 json/outdated/搜索）风格不一致，确认这一步是最危险的操作却最不醒目。

成熟应用背书：GitHub / VS Code / lazygit / k9s 的危险操作确认都是"醒目的警示色提示 + 明确的高亮确认键 + 取消键"（如 lazygit 的红色确认条、k9s 的 `! DANGER` 确认框、gh 的 `y/n` 提示）。本项目的统一模式徽章 + 键帽提示体系已存在，确认态应接入该体系：左侧红色 `[confirm]` 徽章、左侧警示色问句、确认键粗体、取消键弱化，而不是一句朴素文本。

## What Changes

- 状态栏确认提示拆分为"徽章 + 主区键帽提示"：
  - 左侧模式徽章在确认态显示 `[confirm]`（危险操作用 `theme.Deleted` 红色徽章，普通确认用 `theme.Modified` 琥珀色徽章），与现有模式徽章同位置；
  - 主区为警示色问句 + 键帽式动作（确认键粗体 Body，`confirm · <取消/继续说明>` 弱化 Faint，纯文本与既有提示逐字一致）：如 `delete comment? d confirm · any other key cancel`、`write default ignore config? I confirm · any other key cancel`、`delete 3 comments? d confirm · any other key cancel`；
  - 编辑器丢弃/退出确认同样接入：`discard unsaved comment? Esc confirm · any other key keep editing`，`quit diffwalk? Ctrl+C confirm · any other key keep editing`；
  - 保持状态栏三段式布局与窄终端裁剪行为不变，徽章与右侧 tail 仍优先保留。
- 保持确认状态机、可确认键、取消键（任意其它键取消并消耗）和取消后的 notice 完全不变。
- 新增 `internal/ui/confirm_prompt_test.go`：各确认态徽章颜色/文案、键帽样式、取消/确认行为、窄宽不溢出、mono 无颜色 SGR。
- 更新 `terminal-ui` spec（统一底部状态栏反馈/确认态呈现）与 README 说明。

## Impact

仅确认提示的呈现；确认/取消的行为、键位、回退语义、notice 文案、页面与帮助键表不变。
