# bgm - Bangumi CLI

基于官方 Bangumi API（api.bgm.tv）的命令行工具，Go + Cobra 实现。

支持每日放送、条目/角色/人物搜索、条目与章节详情、用户收藏管理、目录（收藏单）、编辑记录等查询与操作。

## 构建与安装

```bash
# 构建到当前目录
go build -o bgm .

# 安装到 PATH
go install .

# 验证
bgm --help
```

## 命令一览

| 命令 | 说明 |
|------|------|
| `bgm calendar [-d 1-7]` | 每日放送表 |
| `bgm browse --type <type>` | 按类型/年份/月份/排序浏览条目 |
| `bgm search <关键词>` | 搜索条目/角色/人物 |
| `bgm subject <ID>` | 条目详情 |
| `bgm episode <ID>` | 条目章节列表 |
| `bgm episode-detail <ID>` | 章节详情 |
| `bgm character <ID>` | 角色详情 |
| `bgm person <ID>` | 人物详情 |
| `bgm user <用户名>` | 用户信息与收藏 |
| `bgm me` | 当前登录用户（需 token） |
| `bgm index <目录ID>` | 目录（收藏单） |
| `bgm collect <kind> <ID>` | 收藏/修改收藏（需 token） |
| `bgm revision <kind> <ID>` | 编辑记录 |

所有命令都支持全局 `--json` 标志输出原始 JSON。

## 查询命令

### calendar - 每日放送

```bash
bgm calendar          # 当季在播动画的每日放送表
bgm calendar -d 1     # 只看周一（1=周一 ... 7=周日）
```

### browse - 浏览条目

按类型/年份/月份/排序浏览条目（GET /v0/subjects），`--type` 必填。

```bash
bgm browse --type anime --year 2026 --sort rank
bgm browse --type book --cat novel --series
bgm browse --type game --platform PC --limit 50 --offset 20
```

| 参数 | 说明 |
|------|------|
| `--type` | 条目类型（必填）：book \| anime \| music \| game \| real |
| `--cat` | 条目分类：tv \| ova \| movie \| web（动画）、novel \| comic（书籍） |
| `--year` / `--month` | 年份 / 月份过滤 |
| `--sort` | 排序：date \| rank |
| `--platform` | 平台（游戏） |
| `--series` | 仅系列（书籍） |
| `--limit` / `--offset` | 返回数量 (1-100，默认 20) / 跳过前 N 条 |

### search - 搜索

```bash
bgm search 水星的魔女               # 搜索条目（默认）
bgm search 水星的魔女 --type anime  # 限定条目类型
bgm search 林原惠 --kind person     # 搜索人物
bgm search 明日香 --kind character  # 搜索角色
bgm search 关键字 --limit 20        # 返回数量 (1-100，默认 10)
```

### subject - 条目详情

```bash
bgm subject 349441
bgm subject 349441 --persons     # 列出参与人物
bgm subject 349441 --characters  # 列出角色
bgm subject 349441 --relations   # 列出关联条目
bgm subject 349441 --image cover.jpg    # 下载封面到文件
bgm subject 349441 --image-url small    # 打印封面 URL（small/grid/large/medium/common）
```

### episode / episode-detail - 章节

```bash
bgm episode 349441               # 章节列表
bgm episode 349441 --type 0      # 只列本篇（0=本篇 1=特别篇 2=OP 3=ED）
bgm episode 349441 --limit 50    # 返回数量 (1-100，默认 30)
bgm episode-detail 123456        # 单个章节详情（标题/放送日期/时长/简介）
```

### character / person - 角色与人物

```bash
bgm character 111918
bgm character 111918 --subjects  # 列出相关条目
bgm character 111918 --image avatar.jpg   # 下载头像
bgm person 389
bgm person 389 --characters      # 列出相关角色
bgm person 389 --image avatar.jpg
```

## 用户与收藏

### user - 查看用户

```bash
bgm user shiokou                          # 用户资料
bgm user shiokou --collections            # 条目收藏
bgm user shiokou --collections --subject-type 2 --type 2   # 只看动画且已看过
bgm user shiokou --collection 349441      # 查看某个条目的收藏状态
bgm user shiokou --characters             # 角色收藏
bgm user shiokou --persons                # 人物收藏
bgm user shiokou --avatar                 # 头像 URL
```

| 参数 | 说明 |
|------|------|
| `--subject-type` | 条目类型：1=书籍 2=动画 3=音乐 4=游戏 6=三次元 |
| `--type` | 收藏状态：1=想看 2=看过 3=在看 4=搁置 5=抛弃 |
| `--limit` / `--offset` | 分页（默认 20） |

### me - 当前登录用户（需 token）

```bash
export BANGUMI_ACCESS_TOKEN=你的token
bgm me                              # 当前登录用户信息
bgm me --subject 349441 --episodes  # 自己在该条目的章节收藏列表
bgm me --episode 123456             # 单个章节的收藏状态
```

### collect - 修改收藏（需 token）

```bash
# 角色/人物/目录收藏（加 --remove 取消）
bgm collect character 111918
bgm collect character 111918 --remove
bgm collect person 389
bgm collect index 123

# 修改条目收藏
bgm collect subject 349441 --type 2 --rate 9 --comment "好看" --tags 高达,科幻
bgm collect subject 349441 --private              # 仅自己可见
bgm collect subject 1 --ep-status 12 --vol-status 3   # 书籍：看到第 12 话 / 第 3 卷

# 章节收藏
bgm collect episode 123456 --type 2
bgm collect episodes 349441 --ids 1,2,3 --type 2  # 批量设置章节收藏
```

### index - 目录（收藏单）

```bash
bgm index 123                  # 查看目录
bgm index 123 --subjects       # 列出目录条目

# 管理操作（需 token）
bgm index create --title "我的收藏" --desc "简介"
bgm index edit 123 --title "新标题" --desc "新简介"
bgm index add 123 --subject 349441 --comment "备注" --sort 1
bgm index update 123 --subject 349441 --comment "新备注"
bgm index remove 123 --subject 349441
```

### revision - 编辑记录

```bash
bgm revision subject 349441               # 条目的编辑历史
bgm revision subject 349441 --detail 987  # 查看单条修订详情
bgm revision episode 123456               # kind: subject|character|person|episode
bgm revision subject 349441 --limit 50    # 返回数量 (1-100，默认 20)
```

## 收藏状态说明

| 范围 | 状态 |
|------|------|
| 条目收藏 | 1=想看 2=看过 3=在看 4=搁置 5=抛弃 |
| 章节收藏 | 0=未收藏 1=想看 2=看过 3=抛弃 |

所有修改收藏的操作（`collect`、`me` 的章节收藏、`index` 管理子命令）都需要设置 `BANGUMI_ACCESS_TOKEN`。

## --json 输出

所有命令都支持全局 `--json` 标志，输出原始 JSON，便于与 jq 等工具配合：

```bash
bgm subject 349441 --json | jq '.rating.score'
bgm calendar --json
bgm user shiokou --collections --json | jq '.data[0].subject.name'
```

## 环境变量

| 变量 | 说明 |
|------|------|
| `BANGUMI_ACCESS_TOKEN` | 访问令牌，设置后可提升限流配额（约 30 req/min，匿名约 10 req/min） |
| `BANGUMI_USER_AGENT` | 自定义 User-Agent（默认：`bgm-cli/0.1.0`） |
| `BANGUMI_BASE_URL` | 自定义 API 地址（一般不需要） |

## 已知限制（API 行为）

- `/v0/search/subjects` 实验性接口固定返回前 10 条，忽略 `limit`/`offset` 参数
- 搜索接口返回的条目字段较少，详情请用 `bgm subject <ID>`
- 匿名限流约 10 次/分钟，客户端已内置 6 秒请求间隔与 429/5xx 重试

## License

[MIT](LICENSE) © 2026 yurika0211
