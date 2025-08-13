package service

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func InitDB() {
	var err error
	// ganti root:password sesuai konfigurasi MySQL kamu
	dsn := "root:@tcp(127.0.0.1:3306)/mlm_system"
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		panic(err)
	}

	if err = DB.Ping(); err != nil {
		panic(err)
	}

	fmt.Println("✅ Koneksi ke MySQL berhasil")
}
