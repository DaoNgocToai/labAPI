package service

import (
	"labapi/internal/models"
	"labapi/internal/repository"
)

// AssetsService chứa business logic liên quan tới assets
type AssetsService struct {
	repo *repository.AssetsRepository
}

// Hàm khởi tạo service
func NewAssetsService(r *repository.AssetsRepository) *AssetsService {
	return &AssetsService{repo: r}
}

// Lấy thống kê assets
func (s *AssetsService) GetStats() (map[string]interface{}, error) {

	// Lấy tổng số assets
	total, err := s.repo.GetTotalAssets()
	if err != nil {
		return nil, err
	}

	// Lấy số lượng theo type
	byType, err := s.repo.CountByType()
	if err != nil {
		return nil, err
	}

	// Lấy số lượng theo status
	byStatus, err := s.repo.CountByStatus()
	if err != nil {
		return nil, err
	}

	// Gom kết quả lại thành response
	result := map[string]interface{}{
		"total":     total,
		"by_type":   byType,
		"by_status": byStatus,
	}

	return result, nil
}

// 1.2
// Đếm assets theo filter
func (s *AssetsService) CountAssets(assetType string, status string) (map[string]interface{}, error) {

	count, err := s.repo.CountAssets(assetType, status)
	if err != nil {
		return nil, err
	}

	filters := map[string]string{}

	if assetType != "" {
		filters["type"] = assetType
	}

	if status != "" {
		filters["status"] = status
	}

	result := map[string]interface{}{
		"count":   count,
		"filters": filters,
	}

	return result, nil
}

// 2.0
// Tạo nhiều assets
func (s *AssetsService) CreateBatch(req models.BatchCreateRequest) (map[string]interface{}, error) {

	var assets []models.Asset

	for _, a := range req.Assets {

		assets = append(assets, models.Asset{
			Name: a.Name,
			Type: a.Type,
		})
	}

	ids, err := s.repo.CreateBatch(assets)
	if err != nil {
		return nil, err
	}

	result := map[string]interface{}{
		"created": len(ids),
		"ids":     ids,
	}

	return result, nil
}

// 3.0
// Xóa nhiều assets
func (s *AssetsService) DeleteBatch(ids []string) (map[string]int, error) {

	deleted, notFound, err := s.repo.DeleteBatch(ids)
	if err != nil {
		return nil, err
	}

	result := map[string]int{
		"deleted":   deleted,
		"not_found": notFound,
	}

	return result, nil
}

// 6.0
// ListAssets gọi repository để lấy danh sách assets
func (s *AssetsService) ListAssets(page int, limit int, assetType string, status string) (map[string]interface{}, error) {

	assets, total, err := s.repo.ListAssets(page, limit, assetType, status)
	if err != nil {
		return nil, err
	}

	// Tính tổng số trang
	totalPages := (total + limit - 1) / limit

	// Tạo response trả về cho client
	result := map[string]interface{}{
		"data": assets,
		"pagination": map[string]int{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": totalPages,
		},
	}

	return result, nil
}

// 7.0
// SearchAssets gọi repository để tìm assets theo name
func (s *AssetsService) SearchAssets(query string) ([]models.Asset, error) {

	return s.repo.SearchAssets(query)
}
