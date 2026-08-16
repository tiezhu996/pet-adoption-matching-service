# BUG_REPRO

## Bug 是什么
宠物筛选返回与原始切片共享底层数组的子切片，排序污染原列表；年龄排序反了；匹配时命中后不跳出导致同一只宠物被重复分配；库存宠物按年龄倒序；已认领统计错用宠物数量。

## 如何触发
`go test ./...`

## 错误信息
- model.TestFilterBySpeciesDoesNotMutateOriginal / TestSortByAgeAsc 失败（顺序被污染、排序反向）。
- service.TestMatchYoungestAndDedup 失败（同一只狗被重复匹配）。
- store.TestPetsSortedByAge 失败（年龄倒序）。
- worker.TestRun 失败（认领数统计错误）。
