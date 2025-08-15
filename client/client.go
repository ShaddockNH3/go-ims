package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
)

type Client struct {
	ServerIp   string
	ServerPort int
	Name       string
	conn       net.Conn
	flag       int
}

func NewClient(serverIp string, serverPort int) *Client {
	client := &Client{
		ServerIp:   serverIp,
		ServerPort: serverPort,
		flag:       999,
	}

	addr := net.JoinHostPort(serverIp, strconv.Itoa(serverPort))
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		fmt.Println("net.Dial error:", err)
		return nil
	}

	client.conn = conn
	return client
}

// DealResponse 负责处理服务器回复的消息，并直接标准输出
func (client *Client) DealResponse() {
	// 一旦client.conn有数据，就直接copy到stdout标准输出上, 永久阻塞监听
	io.Copy(os.Stdout, client.conn)
}

func (client *Client) UpdateName() bool {
	fmt.Println(">>>>>>请输入用户名:")
	fmt.Scanln(&client.Name)

	msg := "rename|" + client.Name + "\n"
	_, err := client.conn.Write([]byte(msg))
	return err == nil
}

func (client *Client) PublicChat() {
	var chatMsg string
	
	fmt.Println("请输入聊天内容，exit退出")
	fmt.Scanln(&chatMsg)
	
	for chatMsg != "exit" {
		if len(chatMsg) != 0 {
			chatMsg = chatMsg + "\n"
			_, err := client.conn.Write([]byte(chatMsg))
			if err != nil {
				fmt.Println("conn.Write err:", err)
				break
			}
		}

		fmt.Println("请输入聊天内容，exit退出")
		fmt.Scanln(&chatMsg)
	}
}	

func (client *Client) SelectUsers() {
	msg := "who\n"
	_, err := client.conn.Write([]byte(msg))
	if err != nil {
		fmt.Println("conn.Write err:", err)
		return
	}
}

func (client *Client) PrivateChat() {
	client.SelectUsers()

	var remoteName string

	for remoteName != "exit" {
		fmt.Println("请输入聊天对象[用户名]，exit退出")

		fmt.Scanln(&remoteName)
		if remoteName == "exit" {
			break
		}

		var chatMsg string
		for chatMsg != "exit" {
			if len(chatMsg) != 0 {
				chatMsg = "to|" + remoteName + "|" + chatMsg + "\n"
				_, err := client.conn.Write([]byte(chatMsg))
				if err != nil {
					fmt.Println("conn.Write err:", err)
					break
				}
			}

			chatMsg = ""
			fmt.Println("请输入聊天内容，exit退出")
			fmt.Scanln(&chatMsg)
		}
	}
}

// Run 启动客户端，让它开始工作
func (client *Client) Run() {
	for client.flag != 0 {
		for !client.menu() {}

		switch client.flag {
		case 1:
			//公聊模式
			fmt.Println("公聊模式选择...")
			client.PublicChat()
		case 2:
			//私聊模式
			fmt.Println("私聊模式选择...")
			client.PrivateChat()
		case 3:
			//更新用户名
			for !client.UpdateName() {}
		case 0:
			//退出
			fmt.Println("退出聊天室")
			return
		}
	}
}

func (client *Client) menu() bool {
	var flag int
	fmt.Println("请选择聊天模式:")
	fmt.Println("1. 公聊模式")
	fmt.Println("2. 私聊模式")
	fmt.Println("3. 更新用户名")
	fmt.Println("0. 退出")

	fmt.Scanln(&flag)
	if flag >= 0 && flag <= 3 {
		client.flag = flag
		return true
	} else {
		fmt.Println(">>>>>>请输入合法范围内的数字<<<<<<")
		return false
	}
}

// ---- 您新添加的 flag 部分，非常棒！----
var serverIp string // 把大写的变量名改成了小写，这是Go的习惯哦
var serverPort int

// init 函数会在 main 函数之前被自动调用
func init() {
	flag.StringVar(&serverIp, "ip", "127.0.0.1", "设置服务器IP地址(默认是127.0.0.1)")
	flag.IntVar(&serverPort, "port", 8888, "设置服务器端口(默认是8888)")
}