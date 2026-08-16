# petadopt

宠物领养匹配核心服务（纯 Go、内存存储），覆盖宠物检索、按偏好排序与去重匹配。

## 目录结构
```
cmd/petadopt/        程序入口
internal/config/     环境配置
internal/model/      宠物与申请模型
internal/store/      内存宠物存储与认领去重
internal/service/    领养匹配业务
internal/worker/     匹配结果统计 worker
```

## 运行与测试
```bash
go build ./...
go test ./...
```
