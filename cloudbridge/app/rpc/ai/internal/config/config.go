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

	// AI模型配置
	AI struct {
		Provider    string  // openai, azure, local
		ApiKey      string
		BaseUrl     string
		Model       string
		MaxTokens   int
		Temperature float64
		Timeout     string
	}

	// 知识库配置
	KnowledgeBase struct {
		CacheExpire int // 缓存过期时间(秒)
		MaxHistory  int // 最大历史消息数
	}
}
