package main

import (
	"log"
	"net/http"

	"labapi/internal/database"
	"labapi/internal/handler"
	"labapi/internal/repository"
	"labapi/internal/service"
)

func main() {

	// Kết nối database
	db := database.ConnectDB()

	// Khởi tạo các layer (Repository → Service → Handler)
	repo := repository.NewAssetsRepository(db)
	service := service.NewAssetsService(repo)
	assetsHandler := handler.NewAssetsHandler(service)

	// ===== Bài 1: Statistics APIs =====
	http.HandleFunc("/assets/stats", assetsHandler.GetStats)

	// ===== Bài 1.2: Count assets =====
	http.HandleFunc("/assets/count", assetsHandler.CountAssets)

	// ===== Bài 2 + 3: Batch Create / Delete =====
	http.HandleFunc("/assets/batch", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodPost {
			assetsHandler.CreateBatch(w, r)
			return
		}

		if r.Method == http.MethodDelete {
			assetsHandler.DeleteBatch(w, r)
			return
		}

		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	// ===== Bài 5: Health Check =====
	healthHandler := handler.NewHealthHandler(db)
	http.HandleFunc("/health", healthHandler.HealthCheck)

	// ===== Bài 7: Search assets =====
	http.HandleFunc("/assets/search", assetsHandler.SearchAssets)

	// ===== Bài 6: Pagination & Filtering =====
	http.HandleFunc("/assets", assetsHandler.ListAssets)

	log.Println("Server running at :8080")

	http.ListenAndServe(":8080", nil)
}
