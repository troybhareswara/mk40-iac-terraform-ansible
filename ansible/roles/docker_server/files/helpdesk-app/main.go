package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

type Incident struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Location string `json:"location"`
	Category string `json:"category"`
	Priority string `json:"priority"`
	Status   string `json:"status"`
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func main() {
	owner := os.Getenv("STUDENT_ID")
	if owner == "" {
		owner = "42430052 - Gede Troy Wiswama Bhareswara"
	}

	incidents := []Incident{
		{"INC-001", "Wi-Fi UNDIKNAS-Student putus-putus", "Gedung A Lt. 2", "Wi-Fi", "High", "Open"},
		{"INC-002", "Switch Lab Jaringan mati", "Lab Komputer 3", "Network", "Critical", "In Progress"},
		{"INC-003", "Proyektor kelas tidak terdeteksi", "Ruang B-204", "Fasilitas TI", "Medium", "Resolved"},
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"service": "campus-helpdesk-api",
			"owner":   owner,
			"docs":    "GET /healthz, GET /api/incidents",
		})
	})

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"status": "ok",
			"time":   time.Now().UTC().Format(time.RFC3339),
		})
	})

	mux.HandleFunc("GET /api/incidents", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"owner": owner,
			"total": len(incidents),
			"data":  incidents,
		})
	})

	log.Println("campus-helpdesk-api listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
