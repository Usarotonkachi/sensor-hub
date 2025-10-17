package tcp

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"

	"github.com/Usarotonkachi/sensor-hub/internal/storage"
	"github.com/jackc/pgx/v5/pgxpool"
)

func StartTCPServer(db *pgxpool.Pool) {
	listener, err := net.Listen("tcp", ":8082")
	if err != nil {
		log.Fatal("TCP listen error:", err)
	}
	log.Println("📡 TCP server started on :8082")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("accept error:", err)
			continue
		}
		go handleConn(conn, db)
	}
}

func handleConn(conn net.Conn, db *pgxpool.Pool) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			log.Println("read error:", err)
			return
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.Split(line, ",")
		if len(parts) != 2 {
			conn.Write([]byte("invalid format, expected device,temp\n"))
			continue
		}

		device := parts[0]
		var temp float64
		fmt.Sscanf(parts[1], "%f", &temp)

		storage.InsertMetric(db, &storage.Metric{Device: device, Temp: temp})
		conn.Write([]byte("metric saved\n"))
	}
}
