# Spec Delta

## ADDED Requirements

### Requirement: ref picker 列宽裁剪补齐单次测量且字节一致

ref picker 的列行与列头排版 MUST 通过单次宽度测量的 `fillClip(s, width)` 完成“超宽截断加省略号、不足补空格、等宽原样”，MUST NOT 依次执行 `fill(clip(s,w),w)` 两次完整宽度扫描；输出 MUST 与旧 `fill(clip(s,w),w)` 逐字节一致（含 width<=0、空串、非 ASCII/宽字符/emoji/组合字符以及截断边界），且不改变左右列宽、分隔符位置与 hover/选中背景结果。

#### Scenario: 单次测量输出一致
- **WHEN** 对短、等宽、超宽、空串、宽字符、emoji 与组合字符输入在 0–80 宽度下调用 `fillClip` 并与旧 `fill(clip(...))` 比较
- **THEN** 两者输出逐字节相同

#### Scenario: picker 视图不变
- **WHEN** 运行 picker 相关测试与 `BenchmarkFillClip`
- **THEN** 视图输出不变且分配不增加
