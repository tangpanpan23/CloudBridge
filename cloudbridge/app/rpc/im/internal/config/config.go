package config

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	zrpc.RpcServerConf

	// 数据库配置
	DB struct {
		DataSource string
	}

	// Redis配置
	Redis struct {
		Host string
		Type string
		Pass string
	}

	// 缓存配置
	Cache cache.CacheConf

	// 云信IM配置
	YunXin struct {
		AppKey      string
		AppSecret   string
		BaseUrl     string
		Timeout     string
		RetryTimes  int
		RetryDelay  string
	}

	// 企业微信配置
	Wechat struct {
		CorpId         string
		CorpSecret     string
		Token          string
		EncodingAesKey string
	}

	// 会话配置
	Conversation struct {
		MaxIdleTime       int // 最大空闲时间(秒)
		MaxMessages       int // 最大消息数
		CacheExpire       int // 缓存过期时间(秒)
	}
}
