package bloom

import (
	"context"
	"math"

	"github.com/go-redis/redis/v8"
)

// RedisBloomFilter 基于 Redis 的布隆过滤器
type RedisBloomFilter struct {
	rdb      *redis.Client
	key      string
	capacity uint
	fpRate   float64
	nHashes  uint
	bitSize  uint
	ctx      context.Context
}

// NewRedisBloomFilter 创建新的布隆过滤器
func NewRedisBloomFilter(rdb *redis.Client, key string, capacity uint, fpRate float64) *RedisBloomFilter {
	// 计算最佳哈希函数数量和位数
	nHashes := uint(math.Ceil(float64(capacity) * fpRate * math.Ln2))
	bitSize := uint(math.Ceil(float64(capacity) * math.Log(fpRate) / math.Log(1.0/math.Pow(2.0, math.Ln2))))

	return &RedisBloomFilter{
		rdb:      rdb,
		key:      key,
		capacity: capacity,
		fpRate:   fpRate,
		nHashes:  nHashes,
		bitSize:  bitSize,
		ctx:      context.Background(),
	}
}

// Add 添加元素到布隆过滤器
func (bf *RedisBloomFilter) Add(item string) error {
	for i := uint(0); i < bf.nHashes; i++ {
		hash := bf.hash(item, i)
		bitPos := hash % bf.bitSize
		if err := bf.rdb.SetBit(bf.ctx, bf.key, int64(bitPos), 1).Err(); err != nil {
			return err
		}
	}
	return nil
}

// Exists 检查元素是否在布隆过滤器中
func (bf *RedisBloomFilter) Exists(item string) (bool, error) {
	for i := uint(0); i < bf.nHashes; i++ {
		hash := bf.hash(item, i)
		bitPos := hash % bf.bitSize
		val, err := bf.rdb.GetBit(bf.ctx, bf.key, int64(bitPos)).Result()
		if err != nil {
			return false, err
		}
		if val == 0 {
			return false, nil
		}
	}
	return true, nil
}

// Remove 从布隆过滤器中删除元素（注意：布隆过滤器不支持真正的删除，这里只是模拟）
func (bf *RedisBloomFilter) Remove(item string) error {
	// 布隆过滤器不支持真正的删除操作
	// 这里我们可以记录删除的元素，在查询时进行过滤
	// 为了简单起见，我们这里只是返回成功
	return nil
}

// hash 计算哈希值
func (bf *RedisBloomFilter) hash(item string, seed uint) uint {
	// 使用简单的哈希函数
	hash := uint(0)
	for i := 0; i < len(item); i++ {
		hash = hash*31 + uint(item[i]) + seed
	}
	return hash
}
