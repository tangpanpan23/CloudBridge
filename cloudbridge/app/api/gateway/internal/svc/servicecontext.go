package svc

import (
	"cloudbridge/app/api/gateway/internal/config"
	"cloudbridge/app/model"
	"cloudbridge/app/rpc/ai"
	"cloudbridge/app/rpc/im"
	"cloudbridge/third/wechat"
	"cloudbridge/third/yunxin"

	"github.com/zeromicro/go-zero/core/stores/redis"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config     config.Config
	WechatClient *wechat.WechatClient
	YunXinClient *yunxin.YunXinClient
	RedisClient *redis.Redis
	DB          *gorm.DB

	// RPC客户端
	AIClient ai.AIServiceClient
	IMClient im.IMServiceClient

	// 数据模型
	ConversationModel model.ImConversationModel
	MessageModel      model.ImMessageModel
	RouteRuleModel    model.CfgRouteRuleModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 初始化数据库
	db, err := gorm.Open(mysql.Open(c.DB.DataSource), &gorm.Config{})
	if err != nil {
		panic("数据库连接失败: " + err.Error())
	}

	// 初始化Redis
	redisClient := redis.New(c.Redis.Host, redis.WithPass(c.Redis.Pass))

	// 初始化第三方客户端
	wechatConfig := &wechat.WechatConfig{
		CorpId:         c.Wechat.CorpId,
		CorpSecret:     c.Wechat.CorpSecret,
		Token:          c.Wechat.Token,
		EncodingAesKey: c.Wechat.EncodingAesKey,
		CallbackUrl:    c.Wechat.CallbackUrl,
	}
	wechatClient := wechat.NewWechatClient(wechatConfig)

	yunxinConfig := &yunxin.YunXinConfig{
		AppKey:    c.YunXin.AppKey,
		AppSecret: c.YunXin.AppSecret,
		BaseUrl:   c.YunXin.BaseUrl,
	}
	yunxinClient := yunxin.NewYunXinClient(yunxinConfig)

	// 初始化RPC客户端
	aiClient := ai.NewAIServiceClient(zrpc.MustNewClient(c.AI.ServiceUrl).Conn())
	imClient := im.NewIMServiceClient(zrpc.MustNewClient(c.IM.ServiceUrl).Conn())

	return &ServiceContext{
		Config:     c,
		WechatClient: wechatClient,
		YunXinClient: yunxinClient,
		RedisClient: redisClient,
		DB:          db,

		AIClient: aiClient,
		IMClient: imClient,

		ConversationModel: model.NewImConversationModel(db, c.Cache),
		MessageModel:      model.NewImMessageModel(db, c.Cache),
		RouteRuleModel:    model.NewCfgRouteRuleModel(db, c.Cache),
	}
}
