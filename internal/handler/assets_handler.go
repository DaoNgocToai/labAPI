package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"labapi/internal/models"
	"labapi/internal/service"
)

// AssetsHandler dùng để xử lý các HTTP request liên quan đến assets
type AssetsHandler struct {
	service *service.AssetsService
}

// Hàm khởi tạo handler
func NewAssetsHandler(s *service.AssetsService) *AssetsHandler {
	return &AssetsHandler{service: s}
}

// API: GET /assets/stats
// Trả về thống kê assets
func (h *AssetsHandler) GetStats(w http.ResponseWriter, r *http.Request) {

	// Gọi service để lấy thống kê
	stats, err := h.service.GetStats()
	if err != nil {

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Set header JSON
	w.Header().Set("Content-Type", "application/json")

	// Trả kết quả JSON
	json.NewEncoder(w).Encode(stats)
}

// 1.2
// API: GET /assets/count
func (h *AssetsHandler) CountAssets(w http.ResponseWriter, r *http.Request) {

	// Lấy query parameters
	assetType := r.URL.Query().Get("type")
	status := r.URL.Query().Get("status")

	result, err := h.service.CountAssets(assetType, status)
	if err != nil {

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(result)
}

// 2.0
// API: POST /assets/batch
func (h *AssetsHandler) CreateBatch(w http.ResponseWriter, r *http.Request) {

	var req models.BatchCreateRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := h.service.CreateBatch(req)
	if err != nil {

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(result)
}

// 3.0
// API: DELETE /assets/batch
func (h *AssetsHandler) DeleteBatch(w http.ResponseWriter, r *http.Request) {

	idsParam := r.URL.Query().Get("ids")

	if idsParam == "" {
		http.Error(w, "ids parameter required", http.StatusBadRequest)
		return
	}

	ids := strings.Split(idsParam, ",")

	result, err := h.service.DeleteBatch(ids)
	if err != nil {

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(result)
}

// 6.0
// API: GET /assets
// Trả về danh sách assets có hỗ trợ phân trang và filter
func (h *AssetsHandler) ListAssets(w http.ResponseWriter, r *http.Request) {

	// Lấy query parameters
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	page := 1
	limit := 20

	// Nếu client truyền page
	if pageStr != "" {

		p, _ := strconv.Atoi(pageStr)
		page = p
	}

	// Nếu client truyền limit
	if limitStr != "" {

		l, _ := strconv.Atoi(limitStr)
		limit = l
	}

	// Lấy filter
	assetType := r.URL.Query().Get("type")
	status := r.URL.Query().Get("status")

	// Gọi service
	result, err := h.service.ListAssets(page, limit, assetType, status)
	if err != nil {

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(result)
}

// 7.0
// API: GET /assets/search
// Tìm kiếm assets theo tên
func (h *AssetsHandler) SearchAssets(w http.ResponseWriter, r *http.Request) {

	// Lấy query parameter q
	query := r.URL.Query().Get("q")

	if query == "" {

		http.Error(w, "q parameter required", http.StatusBadRequest)
		return
	}

	// Gọi service
	result, err := h.service.SearchAssets(query)
	if err != nil {

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(result)
}
