package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

type ChatServer struct {
	clients   map[net.Conn]string
	broadcast chan string
	mu        sync.Mutex
	logger    *log.Logger
}

func NewChatServer(logFile string) *ChatServer {
	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Fatalln("Failed to open log-file:", err)
	}

	return &ChatServer{
		clients:   make(map[net.Conn]string),
		broadcast: make(chan string),
		logger:    log.New(f, "", log.LstdFlags),
	}
}

func (s *ChatServer) Start(addr string) {
	li, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalln(err)
	}
	defer li.Close()

	go func() {
		for msg := range s.broadcast {
			s.mu.Lock()
			for conn := range s.clients {
				fmt.Fprintln(conn, msg)
			}
			s.mu.Unlock()
		}
	}()

	log.Println("Server start on", addr)

	for {
		conn, err := li.Accept()
		if err != nil {
			log.Println(err)
			continue
		}
		go s.handle(conn)
	}
}

func (s *ChatServer) handle(conn net.Conn) {
	defer conn.Close()

	s.mu.Lock()
	s.clients[conn] = conn.RemoteAddr().String()
	s.mu.Unlock()

	fmt.Fprintf(conn, "WELCOME! Your nickname: %s\n", s.clients[conn])
	s.broadcast <- fmt.Sprintf("%s connected", s.clients[conn])
	s.logger.Println(s.clients[conn], "connected to")

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		ln := scanner.Text()

		// --- Смена ника ---
		if strings.HasPrefix(ln, "/nick ") {
			newNick := strings.TrimSpace(strings.TrimPrefix(ln, "/nick "))
			s.mu.Lock()
			s.clients[conn] = newNick
			s.mu.Unlock()
			s.broadcast <- fmt.Sprintf("User changed nickname on %s", newNick)
			s.logger.Println("Change  nick:", newNick)
			continue
		}

		// --- Приватные сообщения ---
		if strings.HasPrefix(ln, "/msg ") {
			parts := strings.SplitN(strings.TrimPrefix(ln, "/msg "), " ", 2)
			if len(parts) < 2 {
				fmt.Fprintln(conn, "USE: /msg <nickname> <message>")
				continue
			}
			targetNick := parts[0]
			message := parts[1]
			s.sendPrivate(conn, targetNick, message)
			continue
		}

		// --- Публичное сообщение ---
		encoded := string(rot13([]byte(strings.ToLower(ln))))
		msg := fmt.Sprintf("[%s] %s: %s", time.Now().Format("15:04:05"), s.clients[conn], encoded)
		s.logger.Println(msg)
		s.broadcast <- msg
	}

	// --- Отключение клиента ---
	s.mu.Lock()
	name := s.clients[conn]
	delete(s.clients, conn)
	s.mu.Unlock()
	s.broadcast <- fmt.Sprintf("%s lost connection", name)
	s.logger.Println(name, "connection drops")
}

func (s *ChatServer) sendPrivate(sender net.Conn, targetNick, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var targetConn net.Conn
	for conn, nick := range s.clients {
		if nick == targetNick {
			targetConn = conn
			break
		}
	}

	if targetConn != nil {
		fromNick := s.clients[sender]
		privateMsg := fmt.Sprintf("[INFO from %s] %s", fromNick, message)
		fmt.Fprintln(targetConn, privateMsg)
		fmt.Fprintln(sender, "[INFO for "+targetNick+"] "+message)
		s.logger.Printf("ЛС: %s -> %s: %s\n", fromNick, targetNick, message)
	} else {
		fmt.Fprintln(sender, "User is not found:", targetNick)
	}
}

// --- ROT13 ---
func rot13(bs []byte) []byte {
	r13 := make([]byte, len(bs))
	for i, v := range bs {
		switch {
		case v >= 'a' && v <= 'z':
			r13[i] = 'a' + (v-'a'+13)%26
		case v >= 'A' && v <= 'Z':
			r13[i] = 'A' + (v-'A'+13)%26
		default:
			r13[i] = v
		}
	}
	return r13
}

func main() {
	server := NewChatServer("chat.log")
	server.Start(":8080")
}
