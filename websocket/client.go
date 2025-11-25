// Copyright 2013 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package websocket

import (
	//	"bytes"
	"fmt"
	//"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

const (
	// Time allowed to write a message to the peer.
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer.
	pongWait = 60 * time.Second

	// Send pings to peer with this period. Must be less than pongWait.
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer.
	maxMessageSize = 512
)

var (
	newline = []byte{'\n'}
	space   = []byte{' '}
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

// Client is a middleman between the websocket connection and the hub.
type Client struct {
	hub *Hub

	// The websocket connection.
	conn *websocket.Conn

	// Buffered channel of outbound messages.
	send chan []byte
}

// في نفس الملف، تأكد من وجود هذه الدوال
func (c *Client) readPump() {
	fmt.Println("📖 Starting readPump for client")
	defer func() {
		fmt.Println("📖 Ending readPump")
		c.hub.unregister <- c
		c.conn.Close()
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			fmt.Println("📖 ❌ Read error:", err)
			break
		}
		fmt.Printf("📖 📨 Received message: %s\n", message)
	}
}

func (c *Client) writePump() {
	fmt.Println("📝 Starting writePump for client")
	defer func() {
		fmt.Println("📝 Ending writePump")
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				fmt.Println("📝 🔌 Channel closed, sending close message")
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			fmt.Printf("📝 📤 Sending message to client: %s\n", string(message))
			err := c.conn.WriteMessage(websocket.TextMessage, message)
			if err != nil {
				fmt.Println("📝 ❌ Write error:", err)
				return
			}
		}
	}
}

// serveWs handles websocket requests from the peer.

func ServeWs(hub *Hub, w http.ResponseWriter, r *http.Request) {
	fmt.Println("🔌 🎯 ServeWs called - Starting WebSocket upgrade")

	if hub == nil {
		fmt.Println("❌ 🚨 Hub is nil in ServeWs!")
		http.Error(w, "WebSocket hub not available", http.StatusInternalServerError)
		return
	}

	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			fmt.Println("🔌 🔍 Checking origin:", r.Header.Get("Origin"))
			// ✅ اسمح بكل الـ origins لل development
			return true
		},
		// 👇 أضف هذه الإعدادات الإضافية
		HandshakeTimeout: 10 * time.Second,
		ReadBufferSize:   1024,
		WriteBufferSize:  1024,
	}

	fmt.Println("🔌 🔄 Attempting WebSocket upgrade...")

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("❌ 🔌 WebSocket upgrade FAILED:", err)

		// 👇 أضف تفاصيل أكثر عن الخطأ
		fmt.Printf("❌ 🔍 Request Headers: %v\n", r.Header)
		fmt.Printf("❌ 🔍 Response Writer: %T\n", w)

		// حاول ترجع error response
		if httpWriter, ok := w.(http.ResponseWriter); ok {
			http.Error(httpWriter, "WebSocket upgrade failed: "+err.Error(), http.StatusBadRequest)
		}
		return
	}

	fmt.Println("🔌 ✅ WebSocket upgrade successful!")
	fmt.Printf("🔌 🔍 Connection details: %+v\n", conn)

	// إنشاء العميل
	client := &Client{
		hub:  hub,
		conn: conn,
		send: make(chan []byte, 256),
	}

	//client.send <- []byte(`{"type":"test","message":"hello from Go WebSocket"}`)

	fmt.Printf("🔌 👤 Created client - Hub: %p\n", hub)

	// التسجيل في الـ Hub
	fmt.Println("🔌 📝 Registering client in hub...")

	// 👇 استخدم goroutine للتسجيل إذا فيه channel blocking
	go func() {
		hub.register <- client
		fmt.Println("🔌 ✅ Client registered in hub")
	}()

	// بدء العمليات
	go client.writePump()
	go client.readPump()

	fmt.Println("🔌 🎉 WebSocket connection fully established")
}
