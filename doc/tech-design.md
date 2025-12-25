# 企业微信与云信IM智能互通平台技术文档

## 文档版本控制

| 版本号 | 修订日期 | 修订内容 | 修订人 |
|--------|----------|----------|--------|
| 1.0 | 2024-12-25 | 初始版本 | AI Assistant |

## 技术概述

### 项目背景

为解决企业在客户沟通中面临的个人微信难以管理、聊天记录无法合规存档、跨部门协作效率低下以及希望引入AI智能助理提升服务品质等核心痛点，特设计本平台。本平台通过企业微信官方API与云信IM服务的合规对接，构建安全、稳定、智能的企业内外统一通信枢纽。

### 技术架构

本项目采用微服务架构，基于go-zero框架开发，主要技术栈包括：

- **语言**: Go 1.22.7
- **框架**: go-zero (微服务框架)
- **数据库**: MySQL 8.0+
- **缓存**: Redis 6.0+
- **消息队列**: Kafka
- **API协议**: REST API + gRPC
- **第三方集成**: 企业微信API + 云信IM API

### 系统架构图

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

## 核心模块设计

### 1. 消息网关服务 (Message Gateway)

#### 功能职责
- 企业微信消息回调处理
- 消息格式转换 (XML ↔ JSON)
- 消息路由决策
- 状态同步管理

#### API接口设计

```api
// 企业微信回调接口
@server (
    group: gateway
    prefix: api/gateway
)
service gateway {
    // 企业微信消息回调
    @doc "企业微信消息回调处理"
    @handler wechatCallback
    post /wechat/callback (WechatCallbackReq) returns (WechatCallbackResp)

    // 内部IM消息转发
    @doc "内部IM消息转发到企业微信"
    @handler sendToWechat
    post /internal/send (InternalMessageReq) returns (CommonResp)
}

// 消息类型定义
type (
    WechatCallbackReq {
        MsgSignature string `json:"msg_signature"`
        Timestamp    string `json:"timestamp"`
        Nonce        string `json:"nonce"`
        Echostr      string `json:"echostr,optional"`
        EncryptType  string `json:"encrypt_type,optional"`
        MsgEncrypt   string `json:"msg_encrypt,optional"`
    }

    WechatCallbackResp {
        Content string `json:"content"`
    }

    InternalMessageReq {
        ConversationId string `json:"conversation_id"`
        FromUserId     string `json:"from_user_id"`
        ToUserId       string `json:"to_user_id"`
        Content        string `json:"content"`
        MsgType        string `json:"msg_type"`
    }
)
```

#### 核心逻辑实现

```go
// 消息路由逻辑
func (l *MessageRouteLogic) RouteMessage(msg *types.Message) error {
    // 1. 检查是否符合数字人触发规则
    if l.isAiTrigger(msg) {
        return l.routeToAI(msg)
    }

    // 2. 根据路由规则分配客服
    employeeId, err := l.findAvailableEmployee(msg.CustomerId)
    if err != nil {
        return err
    }

    // 3. 创建内部IM会话
    return l.createInternalConversation(msg, employeeId)
}
```

### 2. 数字人服务 (AI Service)

#### 功能职责
- AI回复生成
- 知识库管理
- 触发规则配置

#### RPC接口设计

```protobuf
syntax = "proto3";
package ai;
option go_package = "./ai";

message GenerateReplyReq {
    string conversation_id = 1;
    string customer_id = 2;
    string message_content = 3;
    repeated string history = 4;
}

message GenerateReplyResp {
    string reply_content = 1;
    string reply_type = 2;
    bool need_transfer = 3;
}

service AIService {
    rpc GenerateReply(GenerateReplyReq) returns (GenerateReplyResp);
}
```

#### AI服务实现

```go
func (l *GenerateReplyLogic) GenerateReply(req *ai.GenerateReplyReq) (*ai.GenerateReplyResp, error) {
    // 1. 构建AI提示词
    prompt := l.buildPrompt(req)

    // 2. 调用AI模型
    reply, err := l.aiClient.GenerateText(prompt)
    if err != nil {
        return nil, err
    }

    // 3. 检查是否需要转人工
    needTransfer := l.shouldTransferToHuman(reply, req)

    return &ai.GenerateReplyResp{
        ReplyContent: reply,
        ReplyType:    "text",
        NeedTransfer: needTransfer,
    }, nil
}
```

### 3. 云信IM集成服务 (IM Integration)

#### 功能职责
- 云信IM API封装
- 会话管理
- 消息发送接收

#### 第三方客户端设计

```go
// 云信IM客户端
type YunXinClient struct {
    config     *YunXinConfig
    httpClient *http.Client
    logger     logx.Logger
}

type YunXinConfig struct {
    AppKey    string
    AppSecret string
    BaseURL   string
}

// 发送消息
func (c *YunXinClient) SendMessage(req *SendMessageReq) (*SendMessageResp, error) {
    // 构建请求
    data := map[string]interface{}{
        "from": req.FromAccid,
        "ope":  0, // 个人消息
        "to":   req.ToAccid,
        "type": req.MsgType,
        "body": req.MsgBody,
    }

    // 发送请求
    resp, err := c.doRequest("msg/sendMsg.action", data)
    if err != nil {
        return nil, err
    }

    return &SendMessageResp{
        Msgid:    resp["msgid"].(string),
        Timetag:  resp["timetag"].(int64),
    }, nil
}
```

### 4. 管理后台服务 (Admin Backend)

#### 功能职责
- 路由规则配置
- 数字人知识库管理
- 客户会话监控
- 系统统计报表

#### API接口设计

```api
@server (
    group: admin
    prefix: api/admin
    middleware: JwtAuthMiddleware
)
service admin {
    // 路由规则管理
    @doc "获取路由规则列表"
    @handler getRouteRules
    get /route/rules returns (RouteRuleListResp)

    @doc "创建路由规则"
    @handler createRouteRule
    post /route/rule (CreateRouteRuleReq) returns (CommonResp)

    // 数字人配置
    @doc "获取知识库列表"
    @handler getKnowledgeBase
    get /ai/knowledge returns (KnowledgeBaseListResp)

    @doc "添加知识条目"
    @handler addKnowledge
    post /ai/knowledge (AddKnowledgeReq) returns (CommonResp)

    // 客户管理
    @doc "获取客户列表"
    @handler getCustomers
    post /customers (CustomerListReq) returns (CustomerListResp)

    // 统计报表
    @doc "获取系统统计"
    @handler getStatistics
    get /statistics returns (StatisticsResp)
}
```

## 数据库设计

### 核心数据表

#### 会话表 (im_conversation)
```sql
CREATE TABLE im_conversation (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    conversation_id VARCHAR(64) NOT NULL COMMENT '会话唯一ID',
    customer_id VARCHAR(64) NOT NULL COMMENT '客户ID',
    customer_name VARCHAR(128) COMMENT '客户昵称',
    employee_id VARCHAR(64) COMMENT '客服员工ID',
    status ENUM('active', 'closed', 'transferred') DEFAULT 'active' COMMENT '会话状态',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_conversation_id (conversation_id)
);
```

#### 消息表 (im_message)
```sql
CREATE TABLE im_message (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    message_id VARCHAR(128) NOT NULL COMMENT '消息全局唯一ID',
    conversation_id VARCHAR(64) NOT NULL COMMENT '会话ID',
    direction ENUM('in', 'out') NOT NULL COMMENT '消息方向',
    msg_type VARCHAR(32) NOT NULL COMMENT '消息类型',
    content TEXT COMMENT '消息内容',
    sender_id VARCHAR(64) NOT NULL COMMENT '发送者ID',
    sender_type ENUM('customer', 'employee', 'ai') NOT NULL COMMENT '发送者类型',
    status ENUM('sent', 'delivered', 'read') DEFAULT 'sent' COMMENT '消息状态',
    wechat_msg_id VARCHAR(128) COMMENT '企业微信消息ID',
    yunxin_msg_id VARCHAR(128) COMMENT '云信消息ID',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_conversation_time (conversation_id, created_at),
    INDEX idx_sender (sender_id)
);
```

#### 路由规则表 (cfg_route_rule)
```sql
CREATE TABLE cfg_route_rule (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    rule_name VARCHAR(128) NOT NULL COMMENT '规则名称',
    priority INT DEFAULT 0 COMMENT '优先级',
    conditions JSON COMMENT '匹配条件',
    actions JSON COMMENT '执行动作',
    status ENUM('enabled', 'disabled') DEFAULT 'enabled' COMMENT '状态',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_priority_status (priority, status)
);
```

#### 数字人知识库表 (ai_knowledge_base)
```sql
CREATE TABLE ai_knowledge_base (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    question TEXT NOT NULL COMMENT '问题',
    answer TEXT NOT NULL COMMENT '答案',
    keywords TEXT COMMENT '关键词',
    category VARCHAR(64) COMMENT '分类',
    trigger_words TEXT COMMENT '触发词',
    priority INT DEFAULT 0 COMMENT '优先级',
    status ENUM('enabled', 'disabled') DEFAULT 'enabled' COMMENT '状态',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FULLTEXT idx_keywords (keywords),
    INDEX idx_category_status (category, status)
);
```

## 部署架构

### 生产环境部署图

```
[Load Balancer - Nginx]
           |
    +------+------+------+
    |      |      |      |
[Gateway API] [Admin API] [AI Service]
    |      |      |
    +------+------+
         |
    [RPC Services]
         |
    +----+----+----+
    |    |    |    |
[MySQL] [Redis] [Kafka]
```

### 容器化部署

```yaml
# docker-compose.yml
version: '3.8'
services:
  gateway-api:
    image: cloudbridge/gateway:latest
    ports:
      - "8080:8080"
    environment:
      - DB_DSN=mysql://user:pass@mysql:3306/cloudbridge
      - REDIS_ADDR=redis:6379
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

## 监控和告警

### 核心监控指标

1. **消息处理延迟**: 端到端消息延迟 < 2秒 (95分位)
2. **API调用成功率**: 第三方API调用成功率 > 99.5%
3. **系统可用性**: 整体服务可用性 > 99.95%
4. **消息队列积压**: 消息队列长度监控

### 告警规则配置

```yaml
# 告警配置示例
alerts:
  - name: HighMessageLatency
    condition: message_latency > 5000  # 5秒
    severity: critical

  - name: LowAPISuccessRate
    condition: api_success_rate < 0.995  # 99.5%
    severity: warning

  - name: QueueBacklog
    condition: queue_length > 1000
    severity: major
```

## 安全设计

### 通信安全
- 所有API调用使用HTTPS (TLS 1.2+)
- 企业微信回调IP白名单验证
- API请求签名验证

### 数据安全
- 敏感信息加密存储
- 数据库字段级加密
- 会话记录合规存档 (至少3年)

### 访问控制
- JWT认证机制
- 基于角色的权限控制
- 部门级别数据隔离

## 性能优化

### 缓存策略
- 路由规则缓存 (Redis, 过期时间: 5分钟)
- 客户信息缓存 (Redis, 过期时间: 1小时)
- 知识库缓存 (Redis, 过期时间: 10分钟)

### 消息队列优化
- Kafka分区策略: 按客户ID哈希分区
- 消费者组配置: 支持水平扩展
- 消息去重: 基于消息ID的布隆过滤器

### 数据库优化
- 读写分离部署
- 消息表按时间分区
- 索引优化: 复合索引 + 覆盖索引

## 实施路线图

### 第一阶段: 基础消息互通 (4周)
- [ ] 消息网关服务基础框架
- [ ] 企业微信回调接口实现
- [ ] 云信IM消息发送封装
- [ ] 基础数据库表结构
- [ ] 单元测试和集成测试

### 第二阶段: 数字人集成 (3周)
- [ ] AI服务RPC接口实现
- [ ] 知识库管理功能
- [ ] 触发规则配置
- [ ] 消息路由逻辑优化
- [ ] AI回复生成测试

### 第三阶段: 管理后台和优化 (3周)
- [ ] 管理后台API开发
- [ ] 路由规则可视化配置
- [ ] 客户会话监控面板
- [ ] 系统统计报表
- [ ] 性能压测和优化

## 风险控制

### 技术风险
1. **企业微信API限流**: 实现分布式限流和重试机制
2. **消息丢失**: 双重确认机制 + 消息持久化
3. **AI服务异常**: 降级策略 + 人工转接

### 业务风险
1. **客户体验**: 完善的错误处理和用户提示
2. **合规要求**: 消息审计和数据加密
3. **扩展性**: 微服务架构支持业务扩展

### 运维风险
1. **监控覆盖**: 全链路监控和告警体系
2. **备份恢复**: 数据备份和灾难恢复方案
3. **容量规划**: 基于业务增长的资源规划
