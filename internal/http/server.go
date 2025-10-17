package http

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/Usarotonkachi/sensor-hub/internal/storage"
	"github.com/jackc/pgx/v5/pgxpool"
)

func StartHTTPServer(db *pgxpool.Pool) {
	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		log.Printf(" %s %s", r.Method, r.URL.Path)

		switch r.Method {
		case "GET":
			metrics, err := storage.GetAllMetrics(db)
			if err != nil {
				log.Printf("failed to get metrics: %v", err)
				http.Error(w, "failed to get metrics", http.StatusInternalServerError)
				return
			}
			log.Printf("📦 returning %d metrics", len(metrics))
			json.NewEncoder(w).Encode(metrics)

		case "POST":
			var m storage.Metric
			if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
				log.Printf("⚠️ invalid request body: %v", err)
				http.Error(w, "invalid request body", http.StatusBadRequest)
				return
			}
			log.Printf("received metric: %+v", m)

			if err := storage.InsertMetric(db, &m); err != nil {
				log.Printf("failed to insert metric: %v", err)
				http.Error(w, "failed to insert metric", http.StatusInternalServerError)
				return
			}

			log.Printf("metric inserted: %+v", m)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(m)

		default:
			log.Printf("unsupported method: %s", r.Method)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	log.Println("HTTP server started on :8080")
	http.ListenAndServe(":8080", nil)
}
