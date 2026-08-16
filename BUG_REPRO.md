# BUG_REPRO

## Bug 是什么
配置读取返回空；筛选不再按物种过滤而复制全部；匹配不再去重导致同一宠物重复匹配；宠物列表不再按年龄排序；认领统计翻倍。

## 如何触发
`go test ./...`

## 错误信息
- config.TestLoad 失败（AppName 为空）。
- model.TestFilterBySpeciesDoesNotMutateOriginal 失败（过滤失效）。
- service.TestMatchYoungestAndDedup / TestMatchNoDuplicatePet 失败（重复匹配）。
- store.TestPetsSortedByAge 失败（未排序）。
- worker.TestRun 失败（统计翻倍）。
