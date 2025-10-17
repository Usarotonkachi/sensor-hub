package ws

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/Usarotonkachi/sensor-hub/internal/storage"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

var (
	clients   = make(map[*websocket.Conn]bool)
	clientsMu sync.Mutex
)

func Broadcast(m *storage.Metric) {
	clientsMu.Lock()
	defer clientsMu.Unlock()

	data, err := json.Marshal(m)
	if err != nil {
		log.Println("json error:", err)
		return
	}

	for c := range clients {
		err := c.WriteMessage(websocket.TextMessage, data)
		if err != nil {
			log.Println("ws send error:", err)
			c.Close()
			delete(clients, c)
		}
	}
}

func StartWSServer() {
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Println("upgrade error:", err)
			return
		}
		defer conn.Close()

		clientsMu.Lock()
		clients[conn] = true
		clientsMu.Unlock()

		log.Println("🔌 WebSocket client connected")

		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				log.Println("read error:", err)
				clientsMu.Lock()
				delete(clients, conn)
				clientsMu.Unlock()
				break
			}
			log.Println("📨 got from client:", string(msg))
		}
	})

	go func() {
		log.Println("🌐 WebSocket server running on :8081/ws")
		http.ListenAndServe(":8081", nil)
	}()
}
