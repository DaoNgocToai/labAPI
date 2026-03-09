package repository

import (
	"database/sql"
	"fmt"
	"labapi/internal/models"
)

// AssetsRepository dùng để làm việc với bảng assets trong database
type AssetsRepository struct {
	db *sql.DB
}

// Hàm khởi tạo repository
func NewAssetsRepository(db *sql.DB) *AssetsRepository {
	return &AssetsRepository{db: db}
}

// Lấy tổng số assets trong database
func (r *AssetsRepository) GetTotalAssets() (int, error) {

	var total int

	// Query đếm tổng số bản ghi trong bảng assets
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM assets",
	).Scan(&total)

	return total, err
}

// Đếm số assets theo từng loại (domain, ip, service)
func (r *AssetsRepository) CountByType() (map[string]int, error) {

	// Query group theo type
	rows, err := r.db.Query(
		"SELECT type, COUNT(*) FROM assets GROUP BY type",
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	// Map lưu kết quả
	result := make(map[string]int)

	for rows.Next() {

		var assetType string
		var count int

		// Lấy dữ liệu từng dòng
		rows.Scan(&assetType, &count)

		// Lưu vào map
		result[assetType] = count
	}

	return result, nil
}

// Đếm số assets theo trạng thái (active, inactive)
func (r *AssetsRepository) CountByStatus() (map[string]int, error) {

	// Query group theo status
	rows, err := r.db.Query(
		"SELECT status, COUNT(*) FROM assets GROUP BY status",
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	result := make(map[string]int)

	for rows.Next() {

		var status string
		var count int

		rows.Scan(&status, &count)

		result[status] = count
	}

	return result, nil
}

// 1.2
// Đếm số assets theo filter type và status
func (r *AssetsRepository) CountAssets(assetType string, status string) (int, error) {

	query := "SELECT COUNT(*) FROM assets WHERE 1=1"
	args := []interface{}{}
	index := 1

	// Nếu có filter type
	if assetType != "" {
		query += " AND type=$" + fmt.Sprint(index)
		args = append(args, assetType)
		index++
	}

	// Nếu có filter status
	if status != "" {
		query += " AND status=$" + fmt.Sprint(index)
		args = append(args, status)
	}

	var count int

	err := r.db.QueryRow(query, args...).Scan(&count)

	return count, err
}

// 2.0
// Tạo nhiều assets trong 1 transaction
func (r *AssetsRepository) CreateBatch(assets []models.Asset) ([]string, error) {

	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}

	var ids []string

	for _, asset := range assets {

		var id string

		err := tx.QueryRow(
			"INSERT INTO assets(name,type,status) VALUES($1,$2,'active') RETURNING id",
			asset.Name,
			asset.Type,
		).Scan(&id)

		if err != nil {
			tx.Rollback()
			return nil, err
		}

		ids = append(ids, id)
	}

	err = tx.Commit()
	if err != nil {
		return nil, err
	}

	return ids, nil
}

// 3.0
// Xóa nhiều assets theo danh sách id
func (r *AssetsRepository) DeleteBatch(ids []string) (int, int, error) {

	deleted := 0
	notFound := 0

	for _, id := range ids {

		res, err := r.db.Exec(
			"DELETE FROM assets WHERE id=$1",
			id,
		)

		if err != nil {
			return 0, 0, err
		}

		rows, _ := res.RowsAffected()

		if rows == 0 {
			notFound++
		} else {
			deleted++
		}
	}

	return deleted, notFound, nil
}

// 6.0
// ListAssets lấy danh sách assets có hỗ trợ phân trang và filter
func (r *AssetsRepository) ListAssets(page int, limit int, assetType string, status string) ([]models.Asset, int, error) {

	// Tính offset cho pagination
	offset := (page - 1) * limit

	// Query chính để lấy dữ liệu
	query := "SELECT id,name,type,status,created_at FROM assets WHERE 1=1"

	// Query để đếm tổng số record
	countQuery := "SELECT COUNT(*) FROM assets WHERE 1=1"

	args := []interface{}{}
	index := 1

	// Nếu có filter theo type
	if assetType != "" {

		query += " AND type=$" + fmt.Sprint(index)
		countQuery += " AND type=$" + fmt.Sprint(index)

		args = append(args, assetType)
		index++
	}

	// Nếu có filter theo status
	if status != "" {

		query += " AND status=$" + fmt.Sprint(index)
		countQuery += " AND status=$" + fmt.Sprint(index)

		args = append(args, status)
		index++
	}

	// Thêm pagination
	query += " ORDER BY created_at DESC LIMIT $" + fmt.Sprint(index) + " OFFSET $" + fmt.Sprint(index+1)

	args = append(args, limit, offset)

	// Thực hiện query lấy danh sách assets
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}

	defer rows.Close()

	var assets []models.Asset

	for rows.Next() {

		var a models.Asset

		// Scan dữ liệu từ database vào struct
		err := rows.Scan(&a.ID, &a.Name, &a.Type, &a.Status, &a.CreatedAt)
		if err != nil {
			return nil, 0, err
		}

		assets = append(assets, a)
	}

	// Đếm tổng số record
	var total int
	err = r.db.QueryRow(countQuery, args[:len(args)-2]...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return assets, total, nil
}

// 7.0
// SearchAssets tìm kiếm assets theo tên (partial match, không phân biệt hoa thường)
func (r *AssetsRepository) SearchAssets(query string) ([]models.Asset, error) {

	// SQL dùng ILIKE để tìm kiếm không phân biệt hoa thường
	sqlQuery := `
	SELECT id, name, type, status, created_at
	FROM assets
	WHERE name ILIKE $1
	LIMIT 100
	`

	rows, err := r.db.Query(sqlQuery, "%"+query+"%")
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var assets []models.Asset

	for rows.Next() {

		var a models.Asset

		err := rows.Scan(&a.ID, &a.Name, &a.Type, &a.Status, &a.CreatedAt)
		if err != nil {
			return nil, err
		}

		assets = append(assets, a)
	}

	return assets, nil
}
