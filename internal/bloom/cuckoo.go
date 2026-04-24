package bloom

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

// RedisCuckooFilter 基于 Redis 的布谷鸟过滤器
type RedisCuckooFilter struct {
	rdb       *redis.Client
	key       string
	capacity  uint
	fpRate    float64
	bucketSize int
	ctx       context.Context
}

// NewRedisCuckooFilter 创建新的布谷鸟过滤器
func NewRedisCuckooFilter(rdb *redis.Client, key string, capacity uint, fpRate float64, bucketSize int) *RedisCuckooFilter {
	return &RedisCuckooFilter{
		rdb:        rdb,
		key:        key,
		capacity:   capacity,
		fpRate:     fpRate,
		bucketSize: bucketSize,
		ctx:        context.Background(),
	}
}

// Add 添加元素到布谷鸟过滤器
func (cf *RedisCuckooFilter) Add(item string) error {
	hash1, hash2 := cf.hash(item)
	
	// 尝试将元素放入第一个桶
	if cf.tryInsert(hash1, item) {
		cf.recordTimestamp(item)
		return nil
	}
	
	// 尝试将元素放入第二个桶
	if cf.tryInsert(hash2, item) {
		cf.recordTimestamp(item)
		return nil
	}
	
	// 如果两个桶都满了，进行踢出操作
	return cf.kickout(hash1, item)
}

// tryInsert 尝试将元素插入到指定桶中
func (cf *RedisCuckooFilter) tryInsert(hash uint, item string) bool {
	bucketKey := fmt.Sprintf("%s:bucket:%d", cf.key, hash%uint(cf.capacity))
	
	// 检查桶中是否有空位
	for i := 0; i < cf.bucketSize; i++ {
		field := fmt.Sprintf("slot:%d", i)
		exists, _ := cf.rdb.HExists(cf.ctx, bucketKey, field).Result()
		if !exists {
			cf.rdb.HSet(cf.ctx, bucketKey, field, item)
			return true
		}
	}
	
	return false
}

// kickout 踢出操作
func (cf *RedisCuckooFilter) kickout(hash uint, item string) error {
	maxKicks := 500
	currentHash := hash
	currentItem := item
	
	for i := 0; i < maxKicks; i++ {
		bucketKey := fmt.Sprintf("%s:bucket:%d", cf.key, currentHash%uint(cf.capacity))
		
		// 随机选择一个槽位进行踢出
		slot := i % cf.bucketSize
		field := fmt.Sprintf("slot:%d", slot)
		
		// 获取当前槽位的元素
		existingItem, _ := cf.rdb.HGet(cf.ctx, bucketKey, field).Result()
		if existingItem == "" {
			cf.rdb.HSet(cf.ctx, bucketKey, field, currentItem)
			cf.recordTimestamp(currentItem)
			return nil
		}
		
		// 踢出当前元素
		cf.rdb.HSet(cf.ctx, bucketKey, field, currentItem)
		
		// 计算被踢出元素的另一个哈希位置
		hash1, hash2 := cf.hash(existingItem)
		if currentHash == hash1 {
			currentHash = hash2
		} else {
			currentHash = hash1
		}
		currentItem = existingItem
	}
	
	// 如果踢出失败，返回错误
	return fmt.Errorf("cuckoo filter is full")
}

// Exists 检查元素是否在布谷鸟过滤器中
func (cf *RedisCuckooFilter) Exists(item string) (bool, error) {
	hash1, hash2 := cf.hash(item)
	
	// 检查第一个桶
	if cf.checkBucket(hash1, item) {
		return true, nil
	}
	
	// 检查第二个桶
	if cf.checkBucket(hash2, item) {
		return true, nil
	}
	
	return false, nil
}

// checkBucket 检查元素是否在指定桶中
func (cf *RedisCuckooFilter) checkBucket(hash uint, item string) bool {
	bucketKey := fmt.Sprintf("%s:bucket:%d", cf.key, hash%uint(cf.capacity))
	
	for i := 0; i < cf.bucketSize; i++ {
		field := fmt.Sprintf("slot:%d", i)
		existingItem, _ := cf.rdb.HGet(cf.ctx, bucketKey, field).Result()
		if existingItem == item {
			return true
		}
	}
	
	return false
}

// Remove 从布谷鸟过滤器中删除元素
func (cf *RedisCuckooFilter) Remove(item string) error {
	hash1, hash2 := cf.hash(item)
	
	// 尝试从第一个桶中删除
	if cf.removeFromBucket(hash1, item) {
		cf.removeTimestamp(item)
		return nil
	}
	
	// 尝试从第二个桶中删除
	if cf.removeFromBucket(hash2, item) {
		cf.removeTimestamp(item)
		return nil
	}
	
	return fmt.Errorf("item not found in cuckoo filter")
}

// removeFromBucket 从指定桶中删除元素
func (cf *RedisCuckooFilter) removeFromBucket(hash uint, item string) bool {
	bucketKey := fmt.Sprintf("%s:bucket:%d", cf.key, hash%uint(cf.capacity))
	
	for i := 0; i < cf.bucketSize; i++ {
		field := fmt.Sprintf("slot:%d", i)
		existingItem, _ := cf.rdb.HGet(cf.ctx, bucketKey, field).Result()
		if existingItem == item {
			cf.rdb.HDel(cf.ctx, bucketKey, field)
			return true
		}
	}
	
	return false
}

// recordTimestamp 记录IP的时间戳
func (cf *RedisCuckooFilter) recordTimestamp(ip string) {
	timestampKey := fmt.Sprintf("%s:timestamp", cf.key)
	timestamp := time.Now().Unix()
	cf.rdb.HSet(cf.ctx, timestampKey, ip, timestamp)
}

// removeTimestamp 删除IP的时间戳
func (cf *RedisCuckooFilter) removeTimestamp(ip string) {
	timestampKey := fmt.Sprintf("%s:timestamp", cf.key)
	cf.rdb.HDel(cf.ctx, timestampKey, ip)
}

// GetTimestamp 获取IP的时间戳
func (cf *RedisCuckooFilter) GetTimestamp(ip string) (int64, error) {
	timestampKey := fmt.Sprintf("%s:timestamp", cf.key)
	timestamp, err := cf.rdb.HGet(cf.ctx, timestampKey, ip).Result()
	if err != nil {
		return 0, err
	}
	
	var ts int64
	fmt.Sscanf(timestamp, "%d", &ts)
	return ts, nil
}

// hash 计算哈希值
func (cf *RedisCuckooFilter) hash(item string) (uint, uint) {
	// 使用 FNV 哈希算法
	hash1 := cf.fnvHash(item)
	hash2 := hash1 ^ cf.fnvHash(fmt.Sprintf("%x", hash1))
	return hash1, hash2
}

// fnvHash FNV 哈希算法
func (cf *RedisCuckooFilter) fnvHash(item string) uint {
	const (
		prime64  = 1099511628211
		offset64 = 14695981039346656037
	)
	
	hash := uint64(offset64)
	for _, c := range item {
		hash ^= uint64(c)
		hash *= prime64
	}
	
	return uint(hash)
}

// GetExpiredIPs 获取过期的IP列表
func (cf *RedisCuckooFilter) GetExpiredIPs(ttl int64) ([]string, error) {
	timestampKey := fmt.Sprintf("%s:timestamp", cf.key)
	now := time.Now().Unix()
	
	// 获取所有IP的时间戳
	timestamps, err := cf.rdb.HGetAll(cf.ctx, timestampKey).Result()
	if err != nil {
		return nil, err
	}
	
	var expiredIPs []string
	for ip, timestampStr := range timestamps {
		var timestamp int64
		fmt.Sscanf(timestampStr, "%d", &timestamp)
		
		if now-timestamp > ttl {
			expiredIPs = append(expiredIPs, ip)
		}
	}
	
	return expiredIPs, nil
}

// CleanupExpired 清理过期的IP
func (cf *RedisCuckooFilter) CleanupExpired(ttl int64) error {
	expiredIPs, err := cf.GetExpiredIPs(ttl)
	if err != nil {
		return err
	}
	
	for _, ip := range expiredIPs {
		cf.Remove(ip)
	}
	
	return nil
}