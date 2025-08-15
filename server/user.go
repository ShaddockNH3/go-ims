package main

import (
	"fmt"
	"net"
	"strings"
)

type User struct {
	Name   string
	Addr   string
	C      chan string
	conn   net.Conn
	server *Server
}

func NewUser(conn net.Conn, server *Server) *User {
	userAddr := conn.RemoteAddr().String()
	user := &User{
		Name:   userAddr,
		Addr:   userAddr,
		C:      make(chan string),
		conn:   conn,
		server: server,
	}
	go user.ListenMessage()
	return user
}

// 用户上线
func (u *User) Online() {
	u.server.mapLock.Lock()
	u.server.OnlineMap[u.Name] = u
	u.server.mapLock.Unlock()
	u.server.BroadCast(u, "已上线")
}

// 用户下线
func (u *User) Offline() {
	u.server.mapLock.Lock()
	delete(u.server.OnlineMap, u.Name)
	u.server.mapLock.Unlock()
	u.server.BroadCast(u, "下线")
}

// 给当前User对应的客户端发送消息
func (u *User) SendMsg(msg string) {
	u.conn.Write([]byte(msg))
}

// 用户处理消息的业务【终极版】
func (u *User) DoMessage(msg string) {
	// 【最强侦探放大镜】
	fmt.Printf("--- DoMessage 收到消息: '%s', 字节: %v\n", msg, []byte(msg))

	// 使用 strings.SplitN 分割指令，更健壮！
	parts := strings.SplitN(msg, "|", 2)
	command := parts[0]

	switch command {
	case "who":
		var userInfos []string
		u.server.mapLock.Lock()
		for _, user := range u.server.OnlineMap {
			userInfos = append(userInfos, "["+user.Name+"]:"+user.Addr+":在线")
		}
		u.server.mapLock.Unlock()
		for _, info := range userInfos {
			u.SendMsg(info + "\n")
		}

	case "rename":
		if len(parts) < 2 || parts[1] == "" {
			u.SendMsg("格式错误, 请使用 `rename|新名字`\n")
			return
		}
		newName := parts[1]
		_, ok := u.server.OnlineMap[newName]
		if ok {
			u.SendMsg("当前用户名已被使用\n")
		} else {
			u.server.mapLock.Lock()
			delete(u.server.OnlineMap, u.Name)
			u.server.OnlineMap[newName] = u
			u.Name = newName
			u.server.mapLock.Unlock()
			u.SendMsg("您已更新用户名为: " + newName + "\n")
		}

	case "to":
		if len(parts) < 2 {
			u.SendMsg("格式错误, 请使用 `to|对方名字|内容`\n")
			return
		}
		// 再次分割后面的内容
		toParts := strings.SplitN(parts[1], "|", 2)
		if len(toParts) < 2 {
			u.SendMsg("格式错误, 请使用 `to|对方名字|内容`\n")
			return
		}
		remoteName := toParts[0]
		content := toParts[1]
		if remoteName == "" || content == "" {
			u.SendMsg("对方名字或内容不能为空\n")
			return
		}
		remoteUser, ok := u.server.OnlineMap[remoteName]
		if !ok {
			u.SendMsg("该用户不存在或不在线\n")
			return
		}
		remoteUser.SendMsg(u.Name + " 对您说: " + content + "\n")

	default:
		u.server.BroadCast(u, msg)
	}
}

// 监听当前User的channel, 一旦有消息, 就直接发送给客户端
func (u *User) ListenMessage() {
	for {
		msg, ok := <-u.C
		if !ok {
			break
		}
		u.conn.Write([]byte(msg + "\n"))
	}
}