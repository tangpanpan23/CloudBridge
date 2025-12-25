package config

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/rest"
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
}
