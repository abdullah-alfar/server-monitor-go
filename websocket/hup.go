// Copyright 2013 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package websocket

import (
	"encoding/json"
	"fmt"
	"time"
)

// Hub maintains the set of active clients and broadcasts messages to the
// clients.
type Hub struct {
	// Registered clients.
	clients map[*Client]bool

	// Inbound messages from the clients.
	broadcast chan []byte

	// Register requests from the clients.
	register chan *Client

	// Unregister requests from clients.
	unregister chan *Client
}

func (h *Hub) Broadcast(data []byte) {
	h.broadcast <- data
}

// أو إذا بدك تبعت struct مباشرة:
func (h *Hub) BroadcastJSON(v interface{}) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	h.broadcast <- data
	return nil
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// func (h *Hub) Run() {
// 	for {
// 		select {
// 		case client := <-h.register:
// 			h.clients[client] = true
// 		case client := <-h.unregister:
// 			if _, ok := h.clients[client]; ok {
// 				delete(h.clients, client)
// 				close(client.send)
// 			}
// 		case message := <-h.broadcast:
// 			for client := range h.clients {
// 				select {
// 				case client.send <- message:
// 				default:
// 					close(client.send)
// 					delete(h.clients, client)
// 				}
// 			}
// 		}
// 	}
// }

func (h *Hub) Run() {
	fmt.Println("🎯 WebSocket Hub started...")

	for {
		select {
		case client := <-h.register:
			// ✅ خزّن العميل في الماب
			h.clients[client] = true
			fmt.Printf("👤 عميل متصل - إجمالي العملاء: %d\n", len(h.clients))

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				fmt.Printf("👋 عميل مغادر - إجمالي العملاء: %d\n", len(h.clients))
			}

		case message := <-h.broadcast:
			fmt.Printf("📤 بث رسالة لـ %d عميل\n", len(h.clients))

			for client := range h.clients {
				select {
				case client.send <- message:
					fmt.Printf("   ✅ أرسلت لعميل\n")
				default:
					fmt.Printf("   ❌ فشل إرسال لعميل\n")
					close(client.send)
					delete(h.clients, client)
				}
			}

		case <-time.After(1 * time.Second):
			fmt.Printf("💓 Hub heartbeat - عملاء: %d\n", len(h.clients))
		}
	}
}
