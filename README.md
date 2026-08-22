# bgm - Bangumi CLI

基于官方 Bangumi API（api.bgm.tv）的命令行工具，Go + Cobra 实现。

## 功能

| 命令 | 说明 |
|------|------|
| `bgm calendar [-d 1-7]` | 每日放送表（可只看某天） |
| `bgm search <关键词> [--type book\|anime\|music\|game\|real]` | 搜索条目 |
| `bgm subject <ID>` | 条目详情（评分/排名/收藏/标签/简介） |
| `bgm episode <ID> [--type 0\|1\|2\|3] [--limit N]` | 章节列表 |
| `bgm character <ID>` | 角色详情 |
| `bgm person <ID>` | 人物详情 |

所有命令都支持 `--json` 输出原始 JSON。

## 构建

```bash
go build -o bgm .
# 或安装到 PATH
go install .
```

## 环境变量

- `BANGUMI_ACCESS_TOKEN`：访问令牌，设置后限流从 ~10 req/min 提升到 ~30 req/min
- `BANGUMI_USER_AGENT`：自定义 User-Agent
- `BANGUMI_BASE_URL`：自定义 API 地址（一般不需要）

## 示例

```bash
bgm calendar
bgm calendar -d 1
bgm search 水星的魔女 --type anime
bgm subject 349441
bgm episode 349441 --limit 5
bgm character 111918
bgm person 389
```

## 已知限制（API 行为）

- `/v0/search/subjects` 实验性接口固定返回前 10 条，忽略 `limit`/`offset` 参数
- 搜索接口返回的条目字段较少，详情请用 `bgm subject <ID>`
- 匿名限流约 10 次/分钟，客户端已内置 6 秒请求间隔与 429/5xx 重试
