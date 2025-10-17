package main

import (
	"log"

	"github.com/Usarotonkachi/sensor-hub/internal/http"
	"github.com/Usarotonkachi/sensor-hub/internal/storage"
	"github.com/Usarotonkachi/sensor-hub/internal/tcp"
	"github.com/Usarotonkachi/sensor-hub/internal/ws"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	db, err := storage.Connect()
	if err != nil {
		log.Fatal("DB connection error:", err)
	}
	defer db.Close()

	go http.StartHTTPServer(db)
	go ws.StartWSServer()
	go tcp.StartTCPServer(db)

	select {}
}
