# go-snippet-run

想临时起个服务、查个 IP、探个端口，还要装一堆东西？没必要。

## 用法

```
go-snippet-run -f README.md               # 执行所有代码块
go-snippet-run -f README.md -lang go      # 只执行 Go 代码块
go-snippet-run -f README.md -dry          # 只看不跑
cat README.md | go-snippet-run            # 管道输入
```
