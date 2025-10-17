package config

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func ConnectToDatabase() (*sql.DB, error) {
	db, err := sql.Open("mysql", "root:Sementara123!@tcp(localhost:3306)/latihan_api?parseTime=true")
	if err != nil {
		log.Println("gagal buka koneksi DB:", err)
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		log.Println("db Ping gagal:", err)
		return nil, err
	}

	db.SetConnMaxLifetime(time.Minute * 3)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)

	fmt.Println("koneksi ke database berhasil")

	return db, nil
}