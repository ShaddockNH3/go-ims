package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"time"
)
type Server struct {
	Ip   string
	Port int
	OnlineMap map[string]*User
	mapLock sync.RWMutex

	Message chan string
}

// 创建一个server的接口
func NewServer(ip string, port int) *Server {
	server := &Server{
		Ip:   ip,
		Port: port,
		OnlineMap:make(map[string]*User),
		mapLock:sync.RWMutex{},
		Message:make(chan string),
	}
	return server
}

func (s *Server) ListenMessage() {
	for {
		msg:=<-s.Message
		s.mapLock.Lock()
		for _,cli:=range s.OnlineMap{
			cli.C<-msg
		}
		s.mapLock.Unlock()
	}
}

func (s *Server) BroadCast(user *User,msg string) {
	sendMsg:=fmt.Sprintf("[%s]%s:%s",user.Addr,user.Name,msg)
	s.Message<-sendMsg
}

// 在 server.go 文件里

// 处理业务逻辑
func (s *Server) Handler(conn net.Conn) {
    user := NewUser(conn, s)

    user.Online()

    // 监听用户是否活跃的channel
    isLive := make(chan bool)

    // 接受客户端发送的消息
    go func() {
        reader := bufio.NewReader(conn)
        for {
            msg, err := reader.ReadString('\n')

            if err != nil || err == io.EOF {
                user.Offline()
                return
            }

            // 去掉消息末尾的换行符，得到干净的指令
            msg = strings.TrimSpace(msg)
            
            // 【唯一的处理入口！】只调用DoMessage，由它决定如何处理
            // 千万不要在这里再调用 s.BroadCast(user, msg)
            if msg != "" {
                user.DoMessage(msg)
            }

            // 用户的任意消息，代表当前用户是一个活跃的
            isLive <- true
        }
    }()

    // 阻塞当前handler，并处理超时
    for {
        select {
        case <-isLive:
            // 重置定时器，不做任何事，继续等待下一次活跃
        case <-time.After(time.Minute * 10): // 超时时间可以自己调整
            // 超时了
            user.SendMsg("由于您长时间未活跃，已被请出房间\n")
            // 销毁资源
            close(user.C)
            conn.Close()
            // 退出当前的Handler
            return
        }
    }
}

// 启动服务器的接口
func (s *Server) Start() {
	//socket listen
	listener,err:=net.Listen("tcp",fmt.Sprintf("%s:%d",s.Ip,s.Port))
	if err!=nil{
		fmt.Println("net.Listen:err:",err)
		return 
	}

	//close listen socket
	defer listener.Close()

	//启动监听Message的goroutine
	go s.ListenMessage()
	
	for {
		//accept
		conn,err:=listener.Accept()
		if err!=nil{
			fmt.Println("listener.Accept:err:",err)
			continue
		}
		//do handler
		go s.Handler(conn)
	}

}