package database

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq" // Import driver PostgreSQL
)

// 4.0
func ConnectDB() *sql.DB {

	connStr := "host=localhost port=5432 user=postgres password=123 dbname=assets_db sslmode=disable"

	db, err := ConnectWithRetry(connStr, 5)
	if err != nil {

		log.Fatal("❌ Could not connect to database:", err)
	}

	return db
}

/*
// ConnectDB dùng để thiết lập kết nối tới database PostgreSQL
func ConnectDB() *sql.DB {

	// Chuỗi kết nối tới PostgreSQL
	connStr := "host=localhost port=5432 user=postgres password=123 dbname=assets_db sslmode=disable"

	// Mở kết nối tới database
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err) // Nếu mở kết nối thất bại thì dừng chương trình
	}

	// Ping database để kiểm tra kết nối có hoạt động không
	err = db.Ping()
	if err != nil {
		log.Fatal("Cannot connect database:", err)
	}

	// Nếu không có lỗi thì trả về đối tượng db
	return db
} */
