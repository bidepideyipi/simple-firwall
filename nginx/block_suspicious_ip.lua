-- 加载 Redis 模块
local redis = require "resty.redis"

-- 创建 Redis 客户端
local red = redis:new()
red:set_timeout(1000) -- 1 秒超时

-- 连接 Redis
local ok, err = red:connect("127.0.0.1", 6379)
if not ok then
    ngx.log(ngx.ERR, "Failed to connect to Redis: ", err)
    return
end

-- 获取客户端 IP
local client_ip = ngx.var.remote_addr

-- 布隆过滤器参数
local bloom_key = "firewall:bloom"
local bit_size = 1000000
local n_hashes = 7

-- 计算哈希值并检查布隆过滤器
local is_suspicious = true
for i = 1, n_hashes do
    -- 简单的哈希函数
    local hash = 0
    for j = 1, #client_ip do
        hash = hash * 31 + string.byte(client_ip, j) + i
    end
    local bit_pos = hash % bit_size
    
    -- 检查位图
    local val, err = red:getbit(bloom_key, bit_pos)
    if not val or val == 0 then
        is_suspicious = false
        break
    end
end

-- 如果是可疑 IP，返回 403
if is_suspicious then
    ngx.status = ngx.HTTP_FORBIDDEN
    ngx.say("Forbidden: Suspicious IP")
    ngx.exit(ngx.HTTP_FORBIDDEN)
end

-- 关闭 Redis 连接
local ok, err = red:close()
if not ok then
    ngx.log(ngx.ERR, "Failed to close Redis connection: ", err)
end