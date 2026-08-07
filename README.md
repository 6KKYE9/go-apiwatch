# go-apiwatch

HTTP API 健康检查工具。并发请求多个 URL，报告状态码和响应时间。支持持续监控模式。

## 用法

```
go-apiwatch https://gitee.com https://go.dev
go-apiwatch -timeout 5s https://my-api.com/health
go-apiwatch -continuous -interval 60s https://api.example.com
```
