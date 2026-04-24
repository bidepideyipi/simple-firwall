package server

import (
	"log"
	"simple-firewall/config"
	"simple-firewall/internal/bloom"
	"simple-firewall/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

// Start 启动服务器服务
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

	// 设置 Gin 模式
	gin.SetMode(gin.ReleaseMode)

	// 创建 Gin 路由
	r := gin.Default()

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// IP 检查接口
	r.GET("/api/ip/check", func(c *gin.Context) {
		ip := c.Query("ip")
		if ip == "" {
			c.JSON(400, gin.H{"error": "IP parameter is required"})
			return
		}

		// 检查是否在白名单
		if utils.Contains(cfg.Whitelist, ip) {
			c.JSON(200, gin.H{"ip": ip, "is_suspicious": false, "reason": "whitelisted"})
			return
		}

		// 检查是否在布谷鸟过滤器中
		isSuspicious, err := cf.Exists(ip)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to check IP"})
			return
		}

		c.JSON(200, gin.H{"ip": ip, "is_suspicious": isSuspicious})
	})

	// IP 删除接口
	r.DELETE("/api/ip/:ip", func(c *gin.Context) {
		ip := c.Param("ip")
		if ip == "" {
			c.JSON(400, gin.H{"error": "IP parameter is required"})
			return
		}

		// 从布谷鸟过滤器中删除
		err := cf.Remove(ip)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to remove IP"})
			return
		}

		c.JSON(200, gin.H{"ip": ip, "status": "removed"})
	})

	// 白名单管理接口
	r.GET("/api/whitelist", func(c *gin.Context) {
		c.JSON(200, gin.H{"whitelist": cfg.Whitelist})
	})

	r.POST("/api/whitelist", func(c *gin.Context) {
		var req struct {
			IP string `json:"ip" binding:"required"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "Invalid request"})
			return
		}

		// 添加到白名单
		if !utils.Contains(cfg.Whitelist, req.IP) {
			cfg.Whitelist = append(cfg.Whitelist, req.IP)
			if err := config.SaveWhitelist(cfg.Whitelist); err != nil {
				c.JSON(500, gin.H{"error": "Failed to save whitelist"})
				return
			}
		}

		c.JSON(200, gin.H{"ip": req.IP, "status": "added"})
	})

	// 启动服务
	log.Printf("Server starting on port %s", cfg.Server.Port)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}