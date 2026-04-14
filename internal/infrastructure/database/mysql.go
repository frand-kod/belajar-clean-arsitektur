package database

import (
	"database/sql"
	_ "github.com/go-sql-driver/mysql" // Driver wajib ada di sini
	"time"
)

func NewMySQLConnection() (*sql.DB, error) {
	// Sementara kita hardcode dulu, besok kita ganti ke .env
	dsn := "root:@tcp(127.0.0.1:3306)/belajargo"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	// Konfigurasi tambahan agar koneksi stabil
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Minute * 5)

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
