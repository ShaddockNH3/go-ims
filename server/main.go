package main

import (
	"fmt"	
)

func main() {
	server := NewServer("127.0.0.1", 8888)
	fmt.Println("服务器启动成功")
	server.Start()
}