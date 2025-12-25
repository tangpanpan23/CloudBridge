package svc

import (
	"cloudbridge/app/model"
	"cloudbridge/app/rpc/ai/internal/config"
	"cloudbridge/pkg/ai"

	"github.com/zeromicro/go-zero/core/stores/redis"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config
	DB     *gorm.DB
	Redis  *redis.Redis

	// 数据模型
	KnowledgeBaseModel model.AiKnowledgeBaseModel

	// AI客户端
	AIClient ai.AIClient
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 初始化数据库
	db, err := gorm.Open(mysql.Open(c.DB.DataSource), &gorm.Config{})
	if err != nil {
		panic("数据库连接失败: " + err.Error())
	}

	// 初始化Redis
	redisClient := redis.New(c.Redis.Host, redis.WithPass(c.Redis.Pass))

	// 初始化AI客户端
	aiConfig := &ai.AIConfig{
		Provider:    c.AI.Provider,
		ApiKey:      c.AI.ApiKey,
		BaseUrl:     c.AI.BaseUrl,
		Model:       c.AI.Model,
		MaxTokens:   c.AI.MaxTokens,
		Temperature: c.AI.Temperature,
		Timeout:     c.AI.Timeout,
	}
	aiClient := ai.NewAIClient(aiConfig)

	return &ServiceContext{
		Config: c,
		DB:     db,
		Redis:  redisClient,

		KnowledgeBaseModel: model.NewAiKnowledgeBaseModel(db, c.Cache),
		AIClient:           aiClient,
	}
}
