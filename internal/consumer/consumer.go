package consumer

import (
	"context"
	"log"
	"os"
	"os/signal"
	"simple-firewall/config"
	"simple-firewall/internal/bloom"
	"simple-firewall/internal/parser"
	"syscall"

	"github.com/go-redis/redis/v8"
)

// Start 启动消费者服务
func Start() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化 Redis 客户端
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	// 初始化布谷鸟过滤器
	cf := bloom.NewRedisCuckooFilter(rdb, "firewall:cuckoo", cfg.CuckooFilter.Capacity, cfg.CuckooFilter.FPRate, cfg.CuckooFilter.BucketSize)

	// 初始化日志解析器
	logParser := parser.NewNginxLogParser()

	// 初始化消费者
	consumer := parser.NewLogConsumer(rdb, logParser, cf, cfg.Whitelist)

	// 启动消费者
	ctx, cancel := context.WithCancel(context.Background())
	go consumer.Start(ctx)

	// 如果启用了TTL，启动清理器
	if cfg.TTL.Enabled {
		cleaner := bloom.NewCleaner(rdb, cf, int64(cfg.TTL.Duration), int64(cfg.TTL.CleanupInterval))
		go cleaner.Start()
		defer cleaner.Stop()
	}

	// 等待信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// 停止消费者
	cancel()
	log.Println("Consumer stopped")
}
