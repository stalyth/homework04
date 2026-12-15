# homework04

个人博客后端项目，使用 Go、Gin、GORM 和 SQLite。项目目前已实现用户注册、登录、JWT 认证中间件、文章管理和评论接口。

## 运行

需要安装 Go、C 编译器（SQLite 驱动需要 CGO）及项目依赖：

```sh
go mod download
go run .
```

默认监听 `:8080`，并在当前工作目录创建 `blog.db`。可以通过环境变量调整：

```sh
SERVER_ADDRESS=:8081 DATABASE_PATH=blog.db go run .
```

服务会记录每个请求的方法、路径、响应状态码和处理耗时。JWT 签名密钥暂时在配置中固定为 `123456`，仅适用于本地学习。启动时会自动创建或更新用户、文章和评论表。访问 `/` 返回 404。

## 用户接口

```sh
curl -X POST http://localhost:8080/register -H "Content-Type: application/json" -d '{"username":"alice","email":"alice@example.com","password":"secret123"}'
curl -X POST http://localhost:8080/login -H "Content-Type: application/json" -d '{"username":"alice","password":"secret123"}'
```

注册成功返回 201 和用户信息，不自动登录；用户名或邮箱重复返回 409。登录成功返回 200、用户信息及 24 小时有效的 JWT；账号或密码错误返回 401。输入无效返回 400；用户名和密码不能为空，邮箱须为有效格式，密码最长 72 字节。文章写入接口通过认证中间件从 `Authorization: Bearer <token>` 中读取令牌，验证通过后可从 Gin 上下文的 `middleware.UserIDKey` 获取 `uint` 类型的用户 ID。

## 项目结构

- `main.go`：加载配置、初始化数据库并启动服务。
- `router/`：创建 Gin 引擎，注册路由和中间件。
- `handlers/`：处理 HTTP 请求和响应。
- `services/`：实现业务逻辑。
- `models/`、`config/`、`auth/`：分别定义数据模型、配置和 JWT 签发。
- `middleware/`：存放认证等中间件。

## 文章接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/article` | 公开获取文章列表（按 ID 倒序） |
| GET | `/article/:id` | 公开获取文章详情 |
| POST | `/article` | 登录用户创建文章 |
| PUT | `/article/:id` | 作者更新标题和内容 |
| DELETE | `/article/:id` | 作者删除文章及其评论 |

写操作需携带 `Authorization: Bearer <token>`。创建和更新时 JSON 必须包含非空白的 `title`、`content`，作者由登录身份确定。列表以 `{"posts": [...]}` 返回，详情、创建和更新以 `{"post": {...}}` 返回；创建返回 201，删除成功返回 204。无效输入返回 400，认证失败返回 401，非作者返回 403，文章不存在返回 404。

### curl 示例

先启动服务，按上面的用户接口示例注册并登录，然后将登录响应中的 `token` 填入下面的变量：

```sh
TOKEN='替换为登录返回的 token'

# 创建文章，记下响应中 post.id 的值
curl -X POST http://localhost:8080/article \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"我的第一篇文章","content":"文章正文"}'

# 将 1 替换为创建文章时返回的 post.id
ARTICLE_ID=1

# 查询文章列表和详情（无需登录）
curl http://localhost:8080/article
curl "http://localhost:8080/article/$ARTICLE_ID"

# 更新文章：必须同时提交标题和内容
curl -X PUT "http://localhost:8080/article/$ARTICLE_ID" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"更新后的标题","content":"更新后的正文"}'

# 删除文章（成功时返回 204，无响应体）
curl -i -X DELETE "http://localhost:8080/article/$ARTICLE_ID" \
  -H "Authorization: Bearer $TOKEN"
```

## 评论接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/article/:id/comments` | 公开获取文章的评论，按 ID 升序 |
| POST | `/article/:id/comments` | 登录用户发表评论 |

评论内容通过 JSON 的 `content` 字段提交，不能为空或全为空白字符；作者由 JWT 决定。列表返回 `{"comments": [...]}`（没有评论时为空数组）；创建成功返回 201 和 `{"comment": {...}}`。文章 ID 或内容无效时返回 400，认证失败返回 401，文章不存在返回 404。

```sh
# 先在文章接口示例中设置 TOKEN 和 ARTICLE_ID，文章须尚未删除
curl -X POST "http://localhost:8080/article/$ARTICLE_ID/comments" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"content":"写一条评论"}'

# 公开查看这篇文章的评论
curl "http://localhost:8080/article/$ARTICLE_ID/comments"
```
