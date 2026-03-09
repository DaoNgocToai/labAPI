package models

// Asset đại diện cho một asset trong hệ thống
type Asset struct {
	ID        string
	Name      string
	Type      string
	Status    string
	CreatedAt string
}

//2.0
// Request tạo nhiều assets
type BatchCreateRequest struct {
	Assets []struct {
		Name string `json:"name"`
		Type string `json:"type"`
	} `json:"assets"`
}
