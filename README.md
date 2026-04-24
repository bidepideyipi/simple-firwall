# 简易防火墙系统

本项目实现了一个简易防火墙系统，通过采集 Nginx 访问日志，分析并识别疑似攻击行为，将可疑 IP 纳入布隆过滤器进行管理，并提供 Web 接口进行查询、删除和白名单管理。

## 系统架构

- **Filebeat**：日志采集工具，负责从 Nginx 日志文件中读取数据并发送到 Redis
- **Redis**：数据存储，用于存储原始日志数据和布隆过滤器
- **Golang 消费者**：解析日志、分析攻击行为、管理布隆过滤器
- **Gin Web 服务**：提供 HTTP 接口，用于查询和管理 IP 信息
- **Nginx + Lua**：在请求到达时查询 Redis 布隆过滤器，阻止可疑 IP

## 部署步骤

### 1. 安装依赖

- **Redis 5.0+**：用于存储日志数据和布隆过滤器
- **Filebeat 7.0+**：用于采集 Nginx 访问日志
- **Golang 1.16+**：用于运行消费者和 Web 服务
- **Nginx**：启用 Lua 模块

### 2. 配置 Filebeat

修改 `filebeat.yml` 文件，设置 Nginx 日志路径：

```yaml
filebeat.inputs:
- type: log
  enabled: true
  paths:
    - /var/log/nginx/access.log
  fields:
    log_type: nginx_access
```

### 3. 配置 Nginx

在 Nginx 配置文件中添加以下内容，启用 Lua 模块并添加访问控制：

```nginx
http {
    # 启用 Lua 模块
    lua_package_path "/usr/local/openresty/lualib/?.lua;;";
    lua_package_cpath "/usr/local/openresty/lualib/?.so;;";

    server {
        listen 80;
        server_name example.com;

        # 在每次请求到达时执行 Lua 脚本
        access_by_lua_file /path/to/simple-firewall/nginx/block_suspicious_ip.lua;

        location / {
            root /usr/share/nginx/html;
            index index.html index.htm;
        }
    }
}
```

### 4. 配置防火墙

修改 `firewall.yml` 文件，设置 Redis 连接信息、服务器端口和白名单：

```yaml
# Redis 配置
redis:
  addr: "localhost:6379"
  password: ""
  db: 0

# 服务器配置
server:
  port: "8080"

# 白名单配置
whitelist:
  - "127.0.0.1"
  - "192.168.1.1"

# 布隆过滤器配置
bloom_filter:
  capacity: 100000  # 布隆过滤器容量
  fp_rate: 0.01     # 误判率
```

### 5. 启动服务

运行启动脚本：

```bash
chmod +x start.sh
./start.sh
```

## 使用说明

### Web 接口

- **健康检查**：`GET http://localhost:8080/health`
- **检查 IP**：`GET http://localhost:8080/api/ip/check?ip={ip}`
- **删除 IP**：`DELETE http://localhost:8080/api/ip/{ip}`
- **添加白名单**：`POST http://localhost:8080/api/whitelist`，请求体：`{"ip": "192.168.1.100"}`
- **获取白名单**：`GET http://localhost:8080/api/whitelist`

### 攻击检测规则

- 短时间内多次请求（1 分钟内超过 100 次）
- 连续返回 404 状态码
- 异常请求路径（包含敏感目录，如 /admin、/wp-admin 等）

## 目录结构

```
simple-firewall/
├── PRD.md              # 产品需求文档
├── README.md           # 部署文档
├── start.sh            # 启动脚本
├── main.go             # 应用入口文件
├── filebeat.yml        # Filebeat 配置文件
├── firewall.yml        # 防火墙配置文件
├── internal/
│   ├── bloom/          # 布隆过滤器实现
│   │   └── bloom.go    # 布隆过滤器代码
│   ├── parser/         # 日志解析器
│   │   └── parser.go   # 日志解析和消费者代码
│   ├── consumer/       # 消费者服务
│   │   └── consumer.go # 消费者实现
│   └── server/         # Web 服务
│       └── server.go   # 服务器实现
├── config/             # 配置管理
│   └── config.go       # 配置加载和保存
├── pkg/
│   └── utils/          # 工具函数
│       └── utils.go    # 通用工具函数
└── nginx/              # Nginx Lua 脚本
    └── block_suspicious_ip.lua  # 阻止可疑 IP 的 Lua 脚本
```

## 注意事项

- 确保 Redis 服务正常运行
- 确保 Filebeat 有权限读取 Nginx 日志文件
- 确保 Nginx 已安装 Lua 模块（如 openresty）
- 定期监控 Redis 内存使用情况，避免布隆过滤器过大
- 根据实际情况调整攻击检测规则和布隆过滤器参数
