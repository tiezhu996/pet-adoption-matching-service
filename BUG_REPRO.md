# BUG_REPRO

## Bug 是什么
宠物筛选不再按物种过滤而是原样返回全部；已认领统计多 1；匹配时从后往前选导致顺序反向；认领统计再额外加 1。

## 如何触发
`go test ./...`

## 错误信息
- model.TestFilterBySpeciesDoesNotMutateOriginal 失败（过滤失效）。
- store.TestClaimDedup 失败（claimed=2 期望 1）。
- service.TestMatchYoungestAndDedup 失败（匹配顺序反向）。
- worker.TestRun 失败（claimed=2 期望 1）。
