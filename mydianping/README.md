# mydianping

面向 Go 1.25.3 + Gin + Gorm + MySQL 8.0.42 + Redis 6.0.16 的「小众点评」实战项目。文档参考自 CSDN 文章《从零搭建小众点评》，结合实际环境整理为可落地的步骤说明。

## 技术栈
- **后端**：Go 1.25.3、Gin、Gorm、Viper、Redis GO 客户端
- **基础服务**：MySQL 8.0.42、Redis 6.0.16、可选 SMTP（订单告警）
- **前端**：原生 HTML / CSS / JavaScript

> Go 1.25.3 尚处于早期适配阶段，若第三方库出现编译错误，可在容器/虚拟环境内切回 Go 1.22.6 完成开发，再择机升级。

## 快速开始
- 克隆项目后执行 `go mod tidy`
- 修改 `configs/config.yaml`，填入本地 MySQL / Redis 信息
- 初始化数据库：`mysql -u root -p < review.sql`
- 启动服务：`go run ./cmd/server --config configs/config.yaml`
- 打开前端静态页面或使用 Postman 调试 `/api/v1` 接口

## 开发步骤（对照 CSDN 教程）

1. **环境搭建**
    - 安装 Go、MySQL、Redis；配置 GOPROXY；准备 IDE 插件。
    - 文章第 1~2 章着重介绍工具链，建议严格执行环境验证命令（`go version`、`mysql --version`、`redis-cli INFO`）。

2. **数据库初始化**
    - 参考文章提供的建表语句，或直接执行仓库内 `review.sql`。
    - 核对用户、商铺、秒杀券等样例数据，便于后续联调。

3. **项目骨架**
    - 执行 `go mod init mydianping` 建立模块。
    - 创建以下目录：
      - `cmd/server`：程序入口（解析配置、初始化资源、启动 Gin）。
      - `configs`：多环境 YAML 配置。
      - `internal/config`：Viper 装载与热更新。
      - `internal/db`：MySQL / Redis 客户端。
      - `internal/middleware`：JWT、请求日志、panic 恢复。
      - `internal/handler`：业务分包（user、shop、blog、order、mq）。
      - `internal/service`：可选层，封装业务逻辑便于测试。
      - `pkg`：日志、响应、工具函数、常量定义等通用能力。
      - `web`：前端静态资源。
    - 章节参考：文章第 3 章「搭建项目框架」。

4. **配置与日志**
    - 文章第 4 章介绍 Viper + pflag；实现 `--config` 覆盖与日志热更新。
    - 使用 `slog` + `lumberjack` 输出 JSON 日志到 `logs/` 目录。

5. **数据库访问层**
    - 第 5 章演示 Gorm + gorm-gen：编写 `scripts/generate.go` 读取配置→初始化 DB→生成 `internal/dal/model`、`internal/dal/query`。
    - 采用连接池、超时和慢查询日志，方便排查性能问题。

6. **核心业务模块**
    - **用户体系**（文章第 6 章）：验证码/密码登录、JWT 鉴权、新用户注册、关注/取关、共同关注。
    - **商铺服务**（第 7 章）：缓存空值、防击穿、singleflight、GEO 距离查询。
    - **探店笔记**（第 8 章）：图片上传、发布博客、粉丝时间线、点赞列表、游标分页。
    - **秒杀券与订单**（第 9 章）：券发放、Lua 脚本、一人一单、Redis Stream 异步落库、邮件告警。
    - 在 `internal/handler` 中按照 `router/router.go` 的分组组织接口，保证公共和鉴权接口分离。

7. **前端页面**
    - 第 10 章提供了静态页面示例：登录页、首页、商铺详情、秒杀页面等。
    - 使用 Fetch API 调用后端；处理 Token 存储、错误提示、加载状态。

8. **测试与验证**
    - 单元测试：对 service 层使用 testify/mock 伪造 Redis、MySQL。
    - 接口测试：Postman 集合或 VS Code REST Client，对登录、商铺、秒杀流程做回归。
    - 压测：可套用文章第 11 章的 wrk / vegeta 脚本，验证秒杀接口的稳定性。

9. **部署与迭代**
    - 准备 Dockerfile、docker-compose，逐步引入 CI/CD。
    - 监控与告警（Prometheus、Grafana 或云监控）。
    - 后续可扩展评论系统、排行榜、后台运营等功能。

## 目录规划（建议）

```
mydianping
├─ cmd/
│  └─ server/main.go              # 程序入口
├─ configs/
│  └─ config.yaml                 # 默认配置
├─ internal/
│  ├─ config/                     # Viper 相关逻辑
│  ├─ db/                         # MySQL、Redis 连接
│  ├─ handler/                    # HTTP 接口实现
│  ├─ middleware/                 # Gin 中间件
│  ├─ service/                    # 业务封装（可选）
│  └─ dal/                        # gorm-gen 生成代码
├─ pkg/                           # 日志、响应、工具等通用库
├─ scripts/                       # 代码生成或运维脚本
├─ web/                           # 前端静态资源
└─ review.sql                     # 数据库脚本
```

## 下一步
1. 按照「开发步骤」逐个章节完成功能，并在 README 勾选或记录进度。
2. 实现最小可运行版本（用户登录 + 商铺查询），快速验证环境与架构。
3. 逐步补齐高级能力（粉丝 Feed、秒杀券、异步下单、告警）。
4. 前端联调，完善交互与异常提示。

如需深入某个子模块（例如 Redis Stream 消费、JWT 刷新策略），建议在 `docs/` 目录单独记录设计与测试过程，确保团队成员能够复用经验。
