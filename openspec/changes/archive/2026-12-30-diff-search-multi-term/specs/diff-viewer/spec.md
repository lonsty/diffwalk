# Spec Delta

## ADDED Requirements

### Requirement: diff 页搜索多词 AND

diff 页 `/` 搜索 SHALL 将查询按空白切分为多个不区分大小写的词并执行 AND：仅当同一行包含全部词时该行计为命中；单词查询 MUST 与既有子串搜索等价；仅空白查询 MUST 等同无搜索（清除命中、不占 Esc 步骤、页脚不显示搜索段）。命中高亮 MUST 标记每个词的非重叠匹配区间并合并重叠或相邻区间；`n`/`N` 按命中行循环，页脚计数为命中行序号/命中行数；diff 内无命中时的整文件回退计数 MUST 只统计同时包含全部词的文件行。

#### Scenario: 多词同行命中
- **WHEN** diff 含 `func main() {`、`func other()`、`main only` 三行，搜索 `func main`
- **THEN** 只有第一行命中并高亮 `func` 与 `main` 两个词，页脚显示 `1/1`

#### Scenario: 单词与空白查询
- **WHEN** 搜索单词 `main` 或仅输入空白后 Enter
- **THEN** 单词命中集合与高亮位置同旧实现；空白查询等同无搜索且 Esc 直接执行返回

#### Scenario: 整文件回退多词
- **WHEN** diff 内无匹配但整文件某行同时含 `alpha beta`，搜索 `alpha beta`
- **THEN** 页脚提示整文件命中行数且只统计同时含两个词的行
