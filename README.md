# go-snippet-run

从 Markdown 文件中提取并执行代码块。支持 sh/bash/go/cmd/powershell。

## 用法

```
go-snippet-run -f README.md               # 执行所有代码块
go-snippet-run -f README.md -lang go      # 只执行 Go 代码块
go-snippet-run -f README.md -dry          # 只看不跑
cat README.md | go-snippet-run            # 管道输入
```
