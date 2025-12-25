# CloudBridge - 企业微信与云信IM智能互通平台

## 项目概述

CloudBridge 是基于 go-zero 框架开发的的企业微信与云信IM智能互通平台，为企业提供统一的客户沟通解决方案。通过企业微信官方API与云信IM服务的合规对接，构建安全、稳定、智能的企业内外统一通信枢纽。

## 核心功能

### 1. 消息网关服务 (Message Gateway)
- ✅ 企业微信消息回调处理
- ✅ 消息格式转换 (XML ↔ JSON)
- ✅ 消息路由决策和分发
- ✅ 状态同步管理

### 2. 数字人服务 (AI Service)
- ✅ AI回复生成 (集成OpenAI)
- ✅ 知识库管理
- ✅ 触发规则配置
- ✅ 智能转人工逻辑

### 3. 云信IM集成 (IM Integration)
- ✅ 云信IM API封装
- ✅ 会话管理
- ✅ 消息发送接收
- ✅ 员工端集成

### 4. 管理后台 (Admin Backend)
- ✅ 路由规则配置
- ✅ 数字人知识库管理
- ✅ 客户会话监控
- ✅ 系统统计报表

### 5. 数据模型 (Database Models)
- ✅ 会话表 (im_conversation)
- ✅ 消息表 (im_message)
- ✅ 路由规则表 (cfg_route_rule)
- ✅ 数字人知识库表 (ai_knowledge_base)
- ✅ 客户信息表 (im_customer)
- ✅ 员工表 (im_employee)
- ✅ 系统统计表 (sys_statistics)

### 6. 第三方集成 (Third Party Clients)
- ✅ 企业微信API客户端
- ✅ 云信IM API客户端

## 技术架构

```
[企业微信客户端] <-> [企业微信API] <-> [消息网关API服务]
                                              |
                                              v
[云信IM客户端] <-> [云信IM API] <-> [内部IM RPC服务]
                                              |
                                              v
                                    [数字人AI服务] <-> [管理后台API服务]
                                              |
                                              v
                                    [MySQL] + [Redis] + [Kafka]
```

## 技术栈

- **语言**: Go 1.22.7
- **框架**: go-zero (微服务框架)
- **数据库**: MySQL 8.0+
- **缓存**: Redis 6.0+
- **消息队列**: Kafka
- **API协议**: REST API + gRPC
- **AI**: OpenAI API
- **监控**: 内置监控指标

## 项目结构

```
cloudbridge/
├── app/
│   ├── api/                    # REST API 服务
│   │   ├── gateway/           # 消息网关API服务
│   │   └── admin/             # 管理后台API服务
│   ├── rpc/                   # RPC 服务
│   │   ├── ai/                # AI服务RPC
│   │   └── im/                # IM集成RPC
│   ├── model/                 # 数据模型层
│   └── command/               # 命令行工具
├── common/                    # 通用工具包
├── pkg/                       # 通用业务包
├── third/                     # 第三方服务集成
│   ├── wechat/               # 企业微信API
│   └── yunxin/               # 云信IM API
├── database/                  # 数据库迁移
├── doc/                       # 项目文档
├── deploy/                    # 部署配置
└── go.mod                     # Go模块文件
```

## 快速开始

### 环境要求

- Go 1.22.7+
- MySQL 8.0+
- Redis 6.0+

### 配置数据库

1. 创建数据库：
```sql
CREATE DATABASE cloudbridge DEFAULT CHARACTER SET utf8mb4;
```

2. 执行数据库迁移：
```bash
# 导入初始化SQL
mysql -u root -p cloudbridge < database/migrations/001_initial_schema.sql
```

### 配置服务

1. 复制配置文件：
```bash
cp app/api/gateway/etc/gateway.yaml.example app/api/gateway/etc/gateway.yaml
cp app/api/admin/etc/admin.yaml.example app/api/admin/etc/admin.yaml
cp app/rpc/ai/etc/ai.yaml.example app/rpc/ai/etc/ai.yaml
cp app/rpc/im/etc/im.yaml.example app/rpc/im/etc/im.yaml
```

2. 修改配置文件中的数据库连接、API密钥等信息

### 启动服务

1. 启动AI服务：
```bash
cd app/rpc/ai && go run ai.go -f etc/ai.yaml
```

2. 启动IM服务：
```bash
cd app/rpc/im && go run im.go -f etc/im.yaml
```

3. 启动消息网关：
```bash
cd app/api/gateway && go run gateway.go -f etc/gateway.yaml
```

4. 启动管理后台：
```bash
cd app/api/admin && go run admin.go -f etc/admin.yaml
```

## API文档

### 消息网关API

- `POST /api/gateway/wechat/callback` - 企业微信消息回调
- `POST /api/gateway/internal/send` - 发送消息到企业微信

### 管理后台API

- `GET /api/admin/route/rules` - 获取路由规则列表
- `POST /api/admin/route/rule` - 创建路由规则
- `PUT /api/admin/route/rule` - 更新路由规则
- `DELETE /api/admin/route/rule` - 删除路由规则

### AI服务RPC

- `GenerateReply` - 生成AI回复
- `CheckTrigger` - 检查触发条件

### IM服务RPC

- `SendMessage` - 发送消息
- `CreateConversation` - 创建会话

## 部署说明

### Docker部署

```yaml
# docker-compose.yml
version: '3.8'
services:
  gateway-api:
    build: .
    ports:
      - "8080:8080"
    environment:
      - DB_DSN=root:password@tcp(mysql:3306)/cloudbridge
    depends_on:
      - mysql
      - redis

  mysql:
    image: mysql:8.0
    environment:
      MYSQL_DATABASE: cloudbridge
      MYSQL_USER: cloudbridge
      MYSQL_PASSWORD: password
    volumes:
      - mysql_data:/var/lib/mysql

  redis:
    image: redis:6.0-alpine
    volumes:
      - redis_data:/data
```

### Kubernetes部署

项目包含完整的Kubernetes部署配置，支持：
- 服务发现
- 配置管理
- 健康检查
- 自动扩缩容

## 监控和告警

### 核心监控指标

1. **消息处理延迟**: 端到端消息延迟监控
2. **API调用成功率**: 第三方API调用成功率统计
3. **系统可用性**: 服务可用性监控
4. **消息队列积压**: 队列长度监控

### 告警配置

- 消息延迟 > 5秒触发告警
- API成功率 < 99.5% 触发告警
- 服务不可用时自动告警

## 安全说明

### 数据安全
- 敏感数据加密存储
- HTTPS传输加密
- JWT身份认证

### 合规要求
- 消息记录完整保存3年
- 支持数据审计和追溯
- 符合金融行业监管要求

## 开发规范

项目遵循以下开发规范：
- [项目基础规范](./doc/basic-rules.md)
- [API接口规范](./doc/api-rules.md)
- [第三方集成规范](./doc/third-party-rules.md)

## 贡献指南

1. Fork 项目
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 创建 Pull Request

## 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 联系我们

项目维护者: AI Assistant
邮箱: assistant@cloudbridge.com

---

**注意**: 这是一个企业级生产系统，请在生产环境部署前仔细阅读技术文档并进行充分测试。
