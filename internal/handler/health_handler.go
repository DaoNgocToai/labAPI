package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"
)

// 5.0
// HealthHandler dùng để kiểm tra trạng thái database
type HealthHandler struct {
	db *sql.DB
}

// Hàm khởi tạo HealthHandler
func NewHealthHandler(db *sql.DB) *HealthHandler {

	return &HealthHandler{
		db: db,
	}
}

// API: GET /health
// Trả về trạng thái server và database
func (h *HealthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {

	// Kiểm tra database có hoạt động không
	err := h.db.Ping()

	stats := h.db.Stats()

	response := map[string]interface{}{
		"timestamp": time.Now(),
	}

	if err != nil {

		// Database bị lỗi
		response["status"] = "degraded"

		response["database"] = map[string]interface{}{
			"status": "disconnected",
		}

		w.WriteHeader(http.StatusServiceUnavailable)

	} else {

		// Database hoạt động bình thường
		response["status"] = "ok"

		response["database"] = map[string]interface{}{
			"status":           "connected",
			"open_connections": stats.OpenConnections,
			"in_use":           stats.InUse,
			"idle":             stats.Idle,
			"max_open":         stats.MaxOpenConnections,
		}
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(response)
}
