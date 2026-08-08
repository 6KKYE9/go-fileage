# go-fileage

系统里那些零碎查询（文件大小、环境变量、随机串），终端里顺手就查了。

按文件修改时间筛选目录下的文件。扫子目录，结果按最新排前。

## 用法

```
go-fileage -d ./logs -older 24h           # 24 小时以前的旧文件
go-fileage -d ./data -newer 1h            # 1 小时内的新文件
go-fileage -d ./backups -between 24h,72h  # 24-72 小时前的文件
go-fileage -d . -older 7d -min-size 1MB   # 超过一周且大于 1MB
go-fileage -d . -newer 30m -json          # JSON 输出
```

## 参数

| 参数 | 说明 |
|------|------|
| `-d` | 扫描目录，默认当前目录 |
| `-older` | 修改时间早于多久（如 24h/7d/30m） |
| `-newer` | 修改时间晚于多久 |
| `-between` | 时间范围，FROM,TO 格式 |
| `-min-size` | 最小文件大小（字节） |
| `-json` | JSON 输出 |
