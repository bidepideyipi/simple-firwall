package parser

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
)

// Filter 过滤器接口
type Filter interface {
	Add(item string) error
	Exists(item string) (bool, error)
	Remove(item string) error
}

// NginxLogEntry 表示 Nginx 日志条目
type NginxLogEntry struct {
	IP        string
	Time      string
	Method    string
	Path      string
	Status    int
	UserAgent string
}

// NginxLogParser Nginx 日志解析器
type NginxLogParser struct {
	regex *regexp.Regexp
}

// NewNginxLogParser 创建新的 Nginx 日志解析器
func NewNginxLogParser() *NginxLogParser {
	// 匹配 Nginx 默认日志格式
	regex := regexp.MustCompile(`^(\S+) - - \[(.*?)\] "(\S+) (\S+) \S+" (\d+) \d+ "(.*?)" "(.*?)"`)
	return &NginxLogParser{regex: regex}
}

// Parse 解析 Nginx 日志行
func (p *NginxLogParser) Parse(line string) (*NginxLogEntry, error) {
	matches := p.regex.FindStringSubmatch(line)
	if len(matches) != 8 {
		return nil, fmt.Errorf("invalid log format: %s", line)
	}

	status := 0
	fmt.Sscanf(matches[5], "%d", &status)

	return &NginxLogEntry{
		IP:        matches[1],
		Time:      matches[2],
		Method:    matches[3],
		Path:      matches[4],
		Status:    status,
		UserAgent: matches[7],
	}, nil
}

// LogConsumer 日志消费者
type LogConsumer struct {
	rdb       *redis.Client
	parser    *NginxLogParser
	filter    Filter
	whitelist []string
	ipCounter map[string]int
	mutex     sync.Mutex
}

// NewLogConsumer 创建新的日志消费者
func NewLogConsumer(rdb *redis.Client, parser *NginxLogParser, filter Filter, whitelist []string) *LogConsumer {
	return &LogConsumer{
		rdb:       rdb,
		parser:    parser,
		filter:    filter,
		whitelist: whitelist,
		ipCounter: make(map[string]int),
	}
}

// Start 启动消费者
func (c *LogConsumer) Start(ctx context.Context) {
	// 启动 IP 计数器清理任务
	go c.cleanupIPCounter()

	for {
		select {
		case <-ctx.Done():
			return
		default:
			// 从 Redis List 中读取日志
			logEntry, err := c.rdb.LPop(ctx, "nginx:logs").Result()
			if err == redis.Nil {
				// 列表为空，等待一段时间
				time.Sleep(100 * time.Millisecond)
				continue
			} else if err != nil {
				log.Printf("Error reading from Redis: %v", err)
				continue
			}

			// 解析日志
			entry, err := c.parser.Parse(logEntry)
			if err != nil {
				log.Printf("Error parsing log: %v", err)
				continue
			}

			// 检查是否在白名单
			if c.isWhitelisted(entry.IP) {
				continue
			}

			// 检查是否为可疑 IP
			if c.isSuspicious(entry) {
				// 添加到过滤器
				if err := c.filter.Add(entry.IP); err != nil {
					log.Printf("Error adding IP to filter: %v", err)
				}
				log.Printf("Added suspicious IP: %s", entry.IP)
			}
		}
	}
}

// isWhitelisted 检查 IP 是否在白名单中
func (c *LogConsumer) isWhitelisted(ip string) bool {
	for _, whitelistIP := range c.whitelist {
		if ip == whitelistIP {
			return true
		}
	}
	return false
}

// isSuspicious 检查是否为可疑 IP
func (c *LogConsumer) isSuspicious(entry *NginxLogEntry) bool {
	// 检查状态码
	if entry.Status == 404 {
		return true
	}

	// 检查请求频率
	c.mutex.Lock()
	c.ipCounter[entry.IP]++
	count := c.ipCounter[entry.IP]
	c.mutex.Unlock()

	// 1 分钟内超过 100 次请求
	if count > 100 {
		return true
	}

	// 检查异常请求路径
	suspiciousPaths := []string{"/admin", "/wp-admin", "/phpmyadmin", "/cgi-bin"}
	for _, path := range suspiciousPaths {
		if strings.Contains(entry.Path, path) {
			return true
		}
	}

	return false
}

// cleanupIPCounter 清理 IP 计数器
func (c *LogConsumer) cleanupIPCounter() {
	for {
		time.Sleep(1 * time.Minute)
		c.mutex.Lock()
		c.ipCounter = make(map[string]int)
		c.mutex.Unlock()
	}
}