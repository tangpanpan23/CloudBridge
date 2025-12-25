package config

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf

	// JWT配置
	JwtAuth struct {
		AccessSecret string
		AccessExpire int64
	}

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

	// 企业微信配置
	Wechat struct {
		CorpId         string
		CorpSecret     string
		Token          string
		EncodingAesKey string
		CallbackUrl    string
	}

	// 云信IM配置
	YunXin struct {
		AppKey    string
		AppSecret string
		BaseUrl   string
	}

	// AI服务配置
	AI struct {
		ServiceUrl string
		Timeout    string
	}

	// IM服务配置
	IM struct {
		ServiceUrl string
		Timeout    string
	}
}
