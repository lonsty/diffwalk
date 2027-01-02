# Proposal: 二级子命令 -h/--help 统一输出对应 usage

## 背景

顶层 `diffwalk --help` 与 `<group> --help`（comment、ignore、mark、config、doctor、
stats）均已输出帮助，但二级子命令如 `diffwalk comment list --help`、
`diffwalk mark list --help`、`diffwalk ignore rules --help` 会报 `unknown flag --help`
并以 exit 2 失败；用户无法就地查看子命令参数，脚本也无法自省。

## 目标

- comment / ignore / mark 的全部子命令以及 config 的 path/show/init/set/unset（stats 已支持）
  接受 `-h`/`--help`（任意位置，包括位置参数之后）并输出该组 usage（stdout、exit 0），
  不执行任何读写或仓库发现。
- `help` 作为首参仍按原行为；位置参数语义不变，只处理 flag 形式。
- 文档：各组 usage 的 `--help` 说明保持单行；README Comment CLI / Mark CLI /
  Ignore CLI / Config CLI 段落补充子命令 `--help` 说明；spec delta 放入 `cli-completion`。

## 非目标

- 不改任何子命令的选项解析结果；未加 `--help` 时行为不变。
