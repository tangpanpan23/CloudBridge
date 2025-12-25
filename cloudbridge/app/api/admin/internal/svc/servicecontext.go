package svc

import (
	"cloudbridge/app/api/admin/internal/config"
	"cloudbridge/app/model"

	"github.com/zeromicro/go-zero/core/stores/redis"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config
	DB     *gorm.DB
	Redis  *redis.Redis

	// 数据模型
	ConversationModel model.ImConversationModel
	MessageModel      model.ImMessageModel
	RouteRuleModel    model.CfgRouteRuleModel
	KnowledgeBaseModel model.AiKnowledgeBaseModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 初始化数据库
	db, err := gorm.Open(mysql.Open(c.DB.DataSource), &gorm.Config{})
	if err != nil {
		panic("数据库连接失败: " + err.Error())
	}

	// 初始化Redis
	redisClient := redis.New(c.Redis.Host, redis.WithPass(c.Redis.Pass))

	return &ServiceContext{
		Config: c,
		DB:     db,
		Redis:  redisClient,

		ConversationModel:  model.NewImConversationModel(db, c.Cache),
		MessageModel:       model.NewImMessageModel(db, c.Cache),
		RouteRuleModel:     model.NewCfgRouteRuleModel(db, c.Cache),
		KnowledgeBaseModel: model.NewAiKnowledgeBaseModel(db, c.Cache),
	}
}
