package bloom

import (
	"context"
	"log"
	"time"

	"github.com/go-redis/redis/v8"
)

// Cleaner 定期清理过期IP的清理器
type Cleaner struct {
	rdb              *redis.Client
	cuckooFilter     *RedisCuckooFilter
	ttl              int64
	cleanupInterval   int64
	ctx              context.Context
	cancel           context.CancelFunc
}

// NewCleaner 创建新的清理器
func NewCleaner(rdb *redis.Client, cuckooFilter *RedisCuckooFilter, ttl int64, cleanupInterval int64) *Cleaner {
	ctx, cancel := context.WithCancel(context.Background())
	return &Cleaner{
		rdb:            rdb,
		cuckooFilter:   cuckooFilter,
		ttl:            ttl,
		cleanupInterval: cleanupInterval,
		ctx:            ctx,
		cancel:         cancel,
	}
}

// Start 启动清理器
func (c *Cleaner) Start() {
	ticker := time.NewTicker(time.Duration(c.cleanupInterval) * time.Second)
	defer ticker.Stop()

	log.Printf("Cleaner started, TTL: %d seconds, Cleanup interval: %d seconds", c.ttl, c.cleanupInterval)

	for {
		select {
		case <-c.ctx.Done():
			log.Println("Cleaner stopped")
			return
		case <-ticker.C:
			c.cleanup()
		}
	}
}

// Stop 停止清理器
func (c *Cleaner) Stop() {
	c.cancel()
}

// cleanup 执行清理操作
func (c *Cleaner) cleanup() {
	log.Println("Starting cleanup of expired IPs...")
	
	expiredIPs, err := c.cuckooFilter.GetExpiredIPs(c.ttl)
	if err != nil {
		log.Printf("Error getting expired IPs: %v", err)
		return
	}
	
	if len(expiredIPs) == 0 {
		log.Println("No expired IPs found")
		return
	}
	
	log.Printf("Found %d expired IPs, removing them...", len(expiredIPs))
	
	for _, ip := range expiredIPs {
		err := c.cuckooFilter.Remove(ip)
		if err != nil {
			log.Printf("Error removing expired IP %s: %v", ip, err)
		} else {
			log.Printf("Removed expired IP: %s", ip)
		}
	}
	
	log.Printf("Cleanup completed, removed %d expired IPs", len(expiredIPs))
}