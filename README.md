# go-snippet-run

README 里的示例代码写完就没人跑过，复制出来手工验证又嫌麻烦。

## 用法

```
go-snippet-run -f README.md               # 执行所有代码块
go-snippet-run -f README.md -lang go      # 只执行 Go 代码块
go-snippet-run -f README.md -dry          # 只看不跑
cat README.md | go-snippet-run            # 管道输入
```
