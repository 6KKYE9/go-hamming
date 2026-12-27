# go-hamming

两个字符串差了几位？肉眼一个个对，对到眼花还容易数漏。

## 用法

```bash
go-hamming karolin kathrin   # 输出 3
```

两个串等长时，输出对应位置字符不同的个数；不等长会报错。
库函数 `Distance(a, b string) (int, error)` 可直接调用。
