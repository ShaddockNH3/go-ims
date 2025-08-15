// 在 client/main.go 文件里

package main

import (
	"flag"
	"fmt"
)

func main() {
	// 解析命令行参数
	flag.Parse()

	// 使用解析到的 serverIp 和 serverPort 来创建客户端
	client := NewClient(serverIp, serverPort)
	if client == nil {
		fmt.Println(">>>>> 连接服务器失败 <<<<<")
		return
	}

	go client.DealResponse()

	fmt.Println(">>>>> 连接服务器成功 <<<<<")

	// 解除定身咒！让客户端跑起来！
	client.Run()
}