package main

import (
	"fmt"
	"os"
	"simple-firewall/internal/consumer"
	"simple-firewall/internal/server"
)

func main() {
	// 检查命令行参数
	if len(os.Args) < 2 {
		fmt.Println("Usage: simple-firewall [consumer|server]")
		os.Exit(1)
	}

	// 根据命令行参数启动不同的服务
	switch os.Args[1] {
	case "consumer":
		consumer.Start()
	case "server":
		server.Start()
	default:
		fmt.Println("Invalid command. Usage: simple-firewall [consumer|server]")
		os.Exit(1)
	}
}