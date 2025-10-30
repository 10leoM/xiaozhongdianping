# 小众点评 (PublicReview) 服务端

## 项目介绍

小众点评是一个基于 Go 的本地生活服务后端，提供用户登录、商铺查询、探店笔记、关注关系以及秒杀下单等核心能力。项目围绕高并发场景设计，结合 MySQL 与 Redis 的混合存储、Redis Stream 异步下单、JWT 鉴权和结构化日志，适合用于学习或构建中小型点评类业务。

## 功能实现

### 鉴权与用户体系
- 手机验证码与密码双模式登录，验证码存储在 Redis 并设置过期时间，支持新用户自动注册 (`handler/user/login.go`).
- JWT 令牌签发与可选/必选认证中间件，公共接口与需登录接口分流 (`middleware/jwt.go`).
- 关注/取关/共同关注查询使用 MySQL + Redis Set 组合缓存 (`handler/user/follow.go`).
- 连续签到与独立访客统计使用 Redis HyperLogLog (`handler/user/uniquevisitor.go`).

### 商铺与地理服务
- 单体商铺缓存：基于 Go singleflight 避免缓存击穿，支持缓存空值及互斥更新 (`handler/shopservice/shop_helper.go`).
- 商铺类型列表缓存 Redis List 并设置 TTL，命中失败时回源 MySQL (`handler/shopservice/shopservice.go`).
- 距离排序查询通过 Redis GEO 索引 + MySQL 回查详情，支持分页与距离过滤 (`handler/shopservice/location.go`).
- 商铺增删改同步清理缓存，保障数据一致性。

### 探店笔记 (博客)
- 图片上传限制大小/格式并按照日期归档保存，本地路径返回可直接用于前端展示 (`handler/blog/blog.go`).
- 笔记发布后异步推送到粉丝时间线，粉丝流使用 Redis ZSet 存储时间戳游标。
- 点赞列表采用 Redis ZSet 维护点赞顺序，并支持最近点赞用户前五名查询。
- 用户主页游标分页接口，支持增量拉取 (`handler/blog/blog.go`).

### 秒杀券与订单
- 普通券/秒杀券分别入库，秒杀券同时写入 Redis 库存 (`handler/order/voucher.go`).
- Lua 脚本在 Redis 内完成库存校验与一人一单控制，并将成功订单写入 Redis Stream (`handler/order/lua.go`).
- Stream 消费端多协程监听，失败重试两次，最终将失败记录通过邮件告警 (`handler/mq/mq.go`).
- 订单落库使用 GORM 事务完成库存扣减与订单生成 (`handler/order/order.go`).

### 配置、数据与基础设施
- `configs/config.yaml` 提供服务、数据库、Redis、JWT、日志、邮件等统一配置，支持 `--config` 命令行覆盖 (`main.go`).
- 配置热更新依靠 Viper 监听，仅对日志级别进行在线调整 (`config/config.go`).
- MySQL & Redis 客户端封装连接池，绑定到全局句柄供各模块复用 (`db/mysql.go`, `db/redis.go`).
- 结构化日志通过 `slog` + `lumberjack` 输出 JSON 日志，支持滚动切割 (`pkg/logger/log.go`).

## 文件目录

```
.
|-- main.go                     # 程序入口：初始化配置、资源、HTTP 服务
|-- README.md
|-- review.sql                  # MySQL 建库与示例数据脚本
|-- configs/
|   `-- config.yaml             # 默认运行配置，可被命令行覆盖
|-- config/
|   `-- config.go               # Viper 装载配置并支持热更新
|-- db/
|   |-- mysql.go                # GORM 数据库初始化与连接池配置
|   `-- redis.go                # Redis 客户端与 redsync 初始化
|-- handler/
|   |-- blog/                   # 探店笔记上传、点赞、粉丝推送接口
|   |-- mq/                     # Redis Stream 消费并发处理器
|   |-- order/                  # 秒杀券发放、Lua 校验、订单落库逻辑
|   |-- shopservice/            # 商铺缓存、GEO 查询、类型列表接口
|   `-- user/                   # 登录、关注关系、签到与 UV 统计接口
|-- middleware/
|   `-- jwt.go                  # 可选与强制鉴权中间件
|-- pkg/
|   |-- consts/                 # 统一常量定义
|   |-- logger/                 # slog + lumberjack 日志封装
|   |-- mail/                   # SMTP 邮件发送工具
|   |-- redislock/              # Redis 分布式锁封装
|   |-- response/               # HTTP 返回格式与错误码封装
|   `-- util/                   # 工具函数：文件处理、校验等
|-- router/
|   `-- router.go               # Gin 路由注册与分组
|-- dal/
|   |-- model/                  # gorm-gen 生成的实体模型
|   `-- query/                  # gorm-gen 生成的查询构造器
`-- scripts/
    `-- generate.go             # 重新生成 DAL 代码的脚本
```

## 运行配置与工具链

### 环境要求
- Go 1.21+（见 `go.mod`）
- MySQL 8.x（或兼容版本）
- Redis 6.x 或以上，需开启 Stream、GEO、HyperLogLog 支持
- 可选：SMTP 邮箱（用于异常订单告警）

### 数据库与缓存准备
1. 创建数据库并导入 `review.sql`，其中包含示例商铺、用户等基础数据。
2. 根据需要预热 Redis：
   - 秒杀券库存由 `AddVoucher` 接口写入。
   - 使用 `shopservice.LoadShopListToCache()` 可批量加载 GEO 坐标数据。

### 配置文件
1. 复制或修改 `configs/config.yaml`，配置数据库、Redis、JWT、日志文件路径等信息。
2. 启动时可使用 `go run main.go --config configs/config.yaml` 指定自定义路径。
3. 日志级别支持热更新，修改 `config.yaml` 后 Viper 会自动调整。

### 启动服务
```powershell
# 安装依赖
go mod tidy

# 启动 HTTP 服务（默认端口 8080）
go run . --config configs/config.yaml
```
服务启动后暴露 `/api/v1` 路径下的接口，具体请参考 `router/router.go`。

### 工具链说明
- ORM 代码使用 `gorm.io/gen` 生成：运行 `go run scripts/generate.go --config configs/config.yaml` 重新生成查询层代码。
- Redis 分布式锁封装于 `pkg/redislock`，目前主要服务于订单并发控制。
- `pkg/response` 统一封装 HTTP 返回结构与错误码，便于前后端协作。

> 提示：生产部署时请结合反向代理或 API Gateway，并将静态图片目录和日志目录映射到持久化存储。
