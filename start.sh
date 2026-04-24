#!/bin/bash

# 启动 Redis 服务
echo "Starting Redis service..."
sudo service redis-server start

# 等待 Redis 启动
sleep 2

# 启动 Filebeat
echo "Starting Filebeat..."
sudo filebeat -c filebeat.yml -e &

# 等待 Filebeat 启动
sleep 2

# 启动 Golang 消费者程序
echo "Starting Golang consumer..."
go run main.go consumer &

# 等待消费者启动
sleep 2

# 启动 Gin Web 服务
echo "Starting Gin web server..."
go run main.go server &

echo "All services started successfully!"
echo "Web server is running on http://localhost:8080"
echo "Health check: http://localhost:8080/health"
