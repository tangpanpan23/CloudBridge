-- CloudBridge 数据库初始化脚本
-- 版本: 1.0
-- 创建时间: 2024-12-25

-- 会话表
CREATE TABLE IF NOT EXISTS `im_conversation` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    `conversation_id` VARCHAR(64) NOT NULL COMMENT '会话唯一ID',
    `customer_id` VARCHAR(64) NOT NULL COMMENT '客户ID',
    `customer_name` VARCHAR(128) COMMENT '客户昵称',
    `customer_avatar` VARCHAR(255) COMMENT '客户头像',
    `employee_id` VARCHAR(64) COMMENT '客服员工ID',
    `employee_name` VARCHAR(128) COMMENT '客服姓名',
    `channel` VARCHAR(32) DEFAULT 'wechat' COMMENT '渠道类型: wechat/im',
    `status` ENUM('active', 'closed', 'transferred') DEFAULT 'active' COMMENT '会话状态',
    `priority` INT DEFAULT 0 COMMENT '优先级',
    `tags` JSON COMMENT '标签信息',
    `metadata` JSON COMMENT '扩展元数据',
    `last_message_at` TIMESTAMP NULL COMMENT '最后消息时间',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',

    UNIQUE KEY `uk_conversation_id` (`conversation_id`),
    INDEX `idx_customer_id` (`customer_id`),
    INDEX `idx_employee_id` (`employee_id`),
    INDEX `idx_status` (`status`),
    INDEX `idx_channel` (`channel`),
    INDEX `idx_created_at` (`created_at`),
    INDEX `idx_last_message_at` (`last_message_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='IM会话表';

-- 消息表
CREATE TABLE IF NOT EXISTS `im_message` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    `message_id` VARCHAR(128) NOT NULL COMMENT '消息全局唯一ID',
    `conversation_id` VARCHAR(64) NOT NULL COMMENT '会话ID',
    `direction` ENUM('in', 'out') NOT NULL COMMENT '消息方向: in(客户发来)/out(客服发出)',
    `msg_type` VARCHAR(32) NOT NULL DEFAULT 'text' COMMENT '消息类型: text/image/file/voice/video/link',
    `content` TEXT COMMENT '消息内容',
    `attachment_url` VARCHAR(500) COMMENT '附件URL',
    `attachment_name` VARCHAR(255) COMMENT '附件名称',
    `attachment_size` BIGINT COMMENT '附件大小(字节)',
    `sender_id` VARCHAR(64) NOT NULL COMMENT '发送者ID',
    `sender_type` ENUM('customer', 'employee', 'ai', 'system') NOT NULL COMMENT '发送者类型',
    `sender_name` VARCHAR(128) COMMENT '发送者姓名',
    `receiver_id` VARCHAR(64) COMMENT '接收者ID',
    `receiver_type` ENUM('customer', 'employee', 'ai', 'system') COMMENT '接收者类型',
    `status` ENUM('sent', 'delivered', 'read', 'failed') DEFAULT 'sent' COMMENT '消息状态',
    `wechat_msg_id` VARCHAR(128) COMMENT '企业微信消息ID',
    `yunxin_msg_id` VARCHAR(128) COMMENT '云信消息ID',
    `reply_to_msg_id` VARCHAR(128) COMMENT '回复的消息ID',
    `metadata` JSON COMMENT '扩展元数据',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',

    UNIQUE KEY `uk_message_id` (`message_id`),
    INDEX `idx_conversation_time` (`conversation_id`, `created_at`),
    INDEX `idx_sender` (`sender_id`, `sender_type`),
    INDEX `idx_receiver` (`receiver_id`, `receiver_type`),
    INDEX `idx_status` (`status`),
    INDEX `idx_msg_type` (`msg_type`),
    INDEX `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='IM消息表';

-- 路由规则表
CREATE TABLE IF NOT EXISTS `cfg_route_rule` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    `rule_name` VARCHAR(128) NOT NULL COMMENT '规则名称',
    `rule_type` ENUM('keyword', 'time', 'customer', 'priority') DEFAULT 'keyword' COMMENT '规则类型',
    `priority` INT DEFAULT 0 COMMENT '优先级(数字越大优先级越高)',
    `conditions` JSON NOT NULL COMMENT '匹配条件(JSON格式)',
    `actions` JSON NOT NULL COMMENT '执行动作(JSON格式)',
    `status` ENUM('enabled', 'disabled') DEFAULT 'enabled' COMMENT '状态',
    `description` TEXT COMMENT '规则描述',
    `created_by` VARCHAR(64) COMMENT '创建者ID',
    `updated_by` VARCHAR(64) COMMENT '更新者ID',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',

    INDEX `idx_priority_status` (`priority`, `status`),
    INDEX `idx_rule_type` (`rule_type`),
    INDEX `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='路由规则配置表';

-- 数字人知识库表
CREATE TABLE IF NOT EXISTS `ai_knowledge_base` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    `question` TEXT NOT NULL COMMENT '问题/触发关键词',
    `answer` TEXT NOT NULL COMMENT '答案回复',
    `keywords` TEXT COMMENT '关键词(用于搜索)',
    `category` VARCHAR(64) COMMENT '分类',
    `trigger_words` TEXT COMMENT '触发词(逗号分隔)',
    `similar_questions` TEXT COMMENT '相似问题',
    `priority` INT DEFAULT 0 COMMENT '优先级',
    `status` ENUM('enabled', 'disabled') DEFAULT 'enabled' COMMENT '状态',
    `hit_count` INT DEFAULT 0 COMMENT '命中次数',
    `success_count` INT DEFAULT 0 COMMENT '成功回复次数',
    `feedback_score` DECIMAL(3,2) DEFAULT 0.00 COMMENT '反馈评分',
    `created_by` VARCHAR(64) COMMENT '创建者ID',
    `updated_by` VARCHAR(64) COMMENT '更新者ID',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',

    FULLTEXT INDEX `idx_keywords` (`keywords`),
    FULLTEXT INDEX `idx_question` (`question`),
    INDEX `idx_category_status` (`category`, `status`),
    INDEX `idx_priority` (`priority`),
    INDEX `idx_hit_count` (`hit_count`),
    INDEX `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='数字人知识库表';

-- 客户信息表
CREATE TABLE IF NOT EXISTS `im_customer` (
    `id` VARCHAR(64) PRIMARY KEY COMMENT '客户ID(使用微信openId)',
    `name` VARCHAR(128) COMMENT '客户姓名',
    `avatar` VARCHAR(500) COMMENT '头像URL',
    `phone` VARCHAR(32) COMMENT '手机号(加密存储)',
    `email` VARCHAR(128) COMMENT '邮箱',
    `gender` ENUM('male', 'female', 'unknown') DEFAULT 'unknown' COMMENT '性别',
    `tags` JSON COMMENT '标签',
    `source` VARCHAR(32) DEFAULT 'wechat' COMMENT '来源渠道',
    `level` ENUM('normal', 'vip', 'blacklist') DEFAULT 'normal' COMMENT '客户等级',
    `first_contact_at` TIMESTAMP NULL COMMENT '首次接触时间',
    `last_contact_at` TIMESTAMP NULL COMMENT '最后接触时间',
    `total_conversations` INT DEFAULT 0 COMMENT '总会话数',
    `total_messages` INT DEFAULT 0 COMMENT '总消息数',
    `avg_response_time` INT DEFAULT 0 COMMENT '平均响应时间(秒)',
    `satisfaction_score` DECIMAL(3,2) DEFAULT 0.00 COMMENT '满意度评分',
    `metadata` JSON COMMENT '扩展信息',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',

    INDEX `idx_name` (`name`),
    INDEX `idx_phone` (`phone`),
    INDEX `idx_level` (`level`),
    INDEX `idx_source` (`source`),
    INDEX `idx_last_contact_at` (`last_contact_at`),
    INDEX `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='客户信息表';

-- 客服员工表
CREATE TABLE IF NOT EXISTS `im_employee` (
    `id` VARCHAR(64) PRIMARY KEY COMMENT '员工ID',
    `name` VARCHAR(128) NOT NULL COMMENT '员工姓名',
    `avatar` VARCHAR(500) COMMENT '头像URL',
    `department` VARCHAR(128) COMMENT '部门',
    `position` VARCHAR(64) COMMENT '职位',
    `phone` VARCHAR(32) COMMENT '手机号',
    `email` VARCHAR(128) COMMENT '邮箱',
    `status` ENUM('online', 'offline', 'busy') DEFAULT 'offline' COMMENT '在线状态',
    `max_concurrent` INT DEFAULT 5 COMMENT '最大并发会话数',
    `current_conversations` INT DEFAULT 0 COMMENT '当前会话数',
    `total_conversations` INT DEFAULT 0 COMMENT '总处理会话数',
    `avg_response_time` INT DEFAULT 0 COMMENT '平均响应时间(秒)',
    `satisfaction_score` DECIMAL(3,2) DEFAULT 0.00 COMMENT '满意度评分',
    `skills` JSON COMMENT '技能标签',
    `metadata` JSON COMMENT '扩展信息',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',

    INDEX `idx_department` (`department`),
    INDEX `idx_status` (`status`),
    INDEX `idx_current_conversations` (`current_conversations`),
    INDEX `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='客服员工表';

-- 系统统计表
CREATE TABLE IF NOT EXISTS `sys_statistics` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    `stat_date` DATE NOT NULL COMMENT '统计日期',
    `stat_type` VARCHAR(32) NOT NULL COMMENT '统计类型',
    `stat_key` VARCHAR(128) NOT NULL COMMENT '统计键',
    `stat_value` BIGINT DEFAULT 0 COMMENT '统计值',
    `metadata` JSON COMMENT '扩展数据',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',

    UNIQUE KEY `uk_date_type_key` (`stat_date`, `stat_type`, `stat_key`),
    INDEX `idx_stat_date` (`stat_date`),
    INDEX `idx_stat_type` (`stat_type`),
    INDEX `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='系统统计表';
