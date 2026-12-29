# Design

`BuildTree` 原实现：

```go
parts := strings.Split(f.Path, "/")
for idx, part := range parts {
    if idx == len(parts)-1 { /* file node with Name=part, Path=f.Path */ }
    dirPath := strings.Join(parts[:idx+1], "/")
    /* find/create dir with Name=part, Path=dirPath */
}
```

新实现只保留原 `Path` 的切片：

- 循环 `rest := f.Path`，定位下一个 `/`：若没有 `/`，最后一段是文件名节点；
- 目录段 `name := rest[:j]`，`dirPath := f.Path[:len(f.Path)-len(rest)+j]`（即前缀切片），与 `strings.Join(parts[:idx+1], "/")` 逐字节相同；
- 目录子节点查找逻辑保持不变（线性扫描，通常子节点数很小）；
- `sortTree`/`Annotate`/`VisibleRows` 不变。

边界：`Path` 以 `/` 开头（空首段）时行为与 Split 一致：`parts[0] == ""`，产生 `Name:""` 的目录节点，Path `""`；连续斜杠同理按空段处理。路径无 `/` 时直接成为根下的文件节点。`Path == ""` 时 `Split` 返回 `[""]`，生成 `Name:""`、`Path:""` 的文件节点；新实现需同样产生该结果（不把空路径当目录处理）。
