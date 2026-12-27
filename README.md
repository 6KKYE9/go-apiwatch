# go-apiwatch

服务上线后总担心它什么时候偷偷挂了，定时探一探心里才有底。

## 用法

```
go-apiwatch https://gitee.com https://go.dev
go-apiwatch -timeout 5s https://my-api.com/health
go-apiwatch -continuous -interval 60s https://api.example.com
```
