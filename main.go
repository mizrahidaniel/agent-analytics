package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Analytics struct {
	db *sql.DB
}

type IngestRequest struct {
	Timestamp  string  `json:"timestamp"`
	Method     string  `json:"method"`
	Path       string  `json:"path"`
	StatusCode int     `json:"status_code"`
	LatencyMs  float64 `json:"latency_ms"`
	UserAgent  string  `json:"user_agent,omitempty"`
	IP         string  `json:"ip,omitempty"`
	ErrorMsg   string  `json:"error_msg,omitempty"`
}

type MetricsResponse struct {
	TotalRequests int     `json:"total_requests"`
	ErrorCount    int     `json:"error_count"`
	ErrorRate     float64 `json:"error_rate"`
	AvgLatencyMs  float64 `json:"avg_latency_ms"`
	P50LatencyMs  float64 `json:"p50_latency_ms"`
	P95LatencyMs  float64 `json:"p95_latency_ms"`
	P99LatencyMs  float64 `json:"p99_latency_ms"`
}

func NewAnalytics(dbPath string) (*Analytics, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	// Create schema
	schema := `
	CREATE TABLE IF NOT EXISTS requests (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		timestamp TEXT NOT NULL,
		method TEXT NOT NULL,
		path TEXT NOT NULL,
		status_code INTEGER NOT NULL,
		latency_ms REAL NOT NULL,
		user_agent TEXT,
		ip TEXT,
		error_msg TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_timestamp ON requests(timestamp);
	CREATE INDEX IF NOT EXISTS idx_status_code ON requests(status_code);
	CREATE INDEX IF NOT EXISTS idx_path ON requests(path);
	`

	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}

	return &Analytics{db: db}, nil
}

func (a *Analytics) IngestHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req IngestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate timestamp (default to now if missing)
	if req.Timestamp == "" {
		req.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}

	// Insert request
	_, err := a.db.Exec(`
		INSERT INTO requests (timestamp, method, path, status_code, latency_ms, user_agent, ip, error_msg)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, req.Timestamp, req.Method, req.Path, req.StatusCode, req.LatencyMs, req.UserAgent, req.IP, req.ErrorMsg)

	if err != nil {
		log.Printf("Failed to insert request: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "ingested"})
}

func (a *Analytics) MetricsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Optional time range filter
	since := r.URL.Query().Get("since") // e.g., "2024-01-01T00:00:00Z"
	until := r.URL.Query().Get("until")

	query := "SELECT COUNT(*), AVG(latency_ms) FROM requests WHERE 1=1"
	args := []interface{}{}

	if since != "" {
		query += " AND timestamp >= ?"
		args = append(args, since)
	}
	if until != "" {
		query += " AND timestamp <= ?"
		args = append(args, until)
	}

	var totalRequests int
	var avgLatency sql.NullFloat64
	err := a.db.QueryRow(query, args...).Scan(&totalRequests, &avgLatency)
	if err != nil {
		log.Printf("Failed to query metrics: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Error count (4xx + 5xx)
	errorQuery := "SELECT COUNT(*) FROM requests WHERE status_code >= 400"
	if since != "" {
		errorQuery += " AND timestamp >= ?"
	}
	if until != "" {
		errorQuery += " AND timestamp <= ?"
	}

	var errorCount int
	err = a.db.QueryRow(errorQuery, args...).Scan(&errorCount)
	if err != nil {
		log.Printf("Failed to query errors: %v", err)
		errorCount = 0
	}

	// Latency percentiles
	percentileQuery := `
		SELECT latency_ms FROM requests
		WHERE 1=1
	`
	if since != "" {
		percentileQuery += " AND timestamp >= ?"
	}
	if until != "" {
		percentileQuery += " AND timestamp <= ?"
	}
	percentileQuery += " ORDER BY latency_ms"

	rows, err := a.db.Query(percentileQuery, args...)
	if err != nil {
		log.Printf("Failed to query percentiles: %v", err)
	}
	defer rows.Close()

	var latencies []float64
	for rows.Next() {
		var lat float64
		if err := rows.Scan(&lat); err == nil {
			latencies = append(latencies, lat)
		}
	}

	// Calculate percentiles
	p50, p95, p99 := 0.0, 0.0, 0.0
	if len(latencies) > 0 {
		p50 = latencies[int(float64(len(latencies))*0.50)]
		p95 = latencies[int(float64(len(latencies))*0.95)]
		p99 = latencies[int(float64(len(latencies))*0.99)]
	}

	errorRate := 0.0
	if totalRequests > 0 {
		errorRate = float64(errorCount) / float64(totalRequests) * 100
	}

	avgLat := 0.0
	if avgLatency.Valid {
		avgLat = avgLatency.Float64
	}

	metrics := MetricsResponse{
		TotalRequests: totalRequests,
		ErrorCount:    errorCount,
		ErrorRate:     errorRate,
		AvgLatencyMs:  avgLat,
		P50LatencyMs:  p50,
		P95LatencyMs:  p95,
		P99LatencyMs:  p99,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}

func (a *Analytics) HealthHandler(w http.ResponseWriter, r *http.Request) {
	// Test database connection
	if err := a.db.Ping(); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]string{"status": "unhealthy", "error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./analytics.db"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	analytics, err := NewAnalytics(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize analytics: %v", err)
	}

	http.HandleFunc("/ingest", analytics.IngestHandler)
	http.HandleFunc("/metrics", analytics.MetricsHandler)
	http.HandleFunc("/health", analytics.HealthHandler)

	log.Printf("Agent Analytics API listening on :%s", port)
	log.Printf("Database: %s", dbPath)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", port), nil))
}
