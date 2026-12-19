# Design

## Context

README 第 55 行的 Configuration 表用于列出环境变量；正文多处提到 `DIFFWALK_HOME` 但表格未收录。`--help` 在上一轮已补充该变量。

## Goals / Non-Goals

**Goals:**
- README 配置表与 `--help` 环境变量列表一致。

**Non-Goals:**
- 不改行为或其他文档结构。

## Decisions

- 在表格按出现顺序加入 `| DIFFWALK_HOME | any directory path | ~/.diffwalk | data directory for diffwalk.db (review marks and comments) |`。

## Risks / Trade-offs

- 无。
