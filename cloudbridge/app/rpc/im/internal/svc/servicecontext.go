package svc

import (
	"cloudbridge/app/model"
	"cloudbridge/app/rpc/im/internal/config"
	"cloudbridge/third/wechat"
	"cloudbridge/third/yunxin"

	"github.com/zeromicro/go-zero/core/stores/redis"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config
	DB     *gorm.DB
	Redis  *redis.Redis

	// 第三方客户端
	YunXinClient *yunxin.YunXinClient
	WechatClient *wechat.WechatClient

	// 数据模型
	ConversationModel model.ImConversationModel
	MessageModel      model.ImMessageModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 初始化数据库
	db, err := gorm.Open(mysql.Open(c.DB.DataSource), &gorm.Config{})
	if err != nil {
		panic("数据库连接失败: " + err.Error())
	}

	// 初始化Redis
	redisClient := redis.New(c.Redis.Host, redis.WithPass(c.Redis.Pass))

	// 初始化云信IM客户端
	yunxinConfig := &yunxin.YunXinConfig{
		AppKey:     c.YunXin.AppKey,
		AppSecret:  c.YunXin.AppSecret,
		BaseUrl:    c.YunXin.BaseUrl,
		RetryTimes: c.YunXin.RetryTimes,
	}
	yunxinClient := yunxin.NewYunXinClient(yunxinConfig)

	// 初始化企业微信客户端
	wechatConfig := &wechat.WechatConfig{
		CorpId:         c.Wechat.CorpId,
		CorpSecret:     c.Wechat.CorpSecret,
		Token:          c.Wechat.Token,
		EncodingAesKey: c.Wechat.EncodingAesKey,
	}
	wechatClient := wechat.NewWechatClient(wechatConfig)

	return &ServiceContext{
		Config: c,
		DB:     db,
		Redis:  redisClient,

		YunXinClient: yunxinClient,
		WechatClient: wechatClient,

		ConversationModel: model.NewImConversationModel(db, c.Cache),
		MessageModel:      model.NewImMessageModel(db, c.Cache),
	}
}
