package repository

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3" // driver untuk sqlite
)

// model data untuk URL pendek
type URL struct {
	ID int
	ShortCode string `json:"short_code"`
	LongURL string `json:"long_url"`
}

// struct repository untuk menyimpan koneksi DB
type Repository struct {
	DB *sql.DB
}

func InitDB(dataSourceName string) (*Repository, error) {
	// 1. membuka koneksi DB
	db, err:= sql.Open("sqlite3", dataSourceName)
	if err != nil {
		return nil, fmt.Errorf("gagal membuka database: %w", err)
	}

	// 2. menguji koneksi
	if err = db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("gagak menghubungkan ke database: %w", err)
	}

	// 3. membuat table (jika belum ada)
	const createTableSQL = `
	CREATE TABLE IF NOT EXISTS urls (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		short_code TEXT NOT NULL UNIQUE,
		long_url TEXT NOT NULL
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("gagal membuat table urls: %w", err)
	}
	
	log.Printf("Database '%s' berhasil diinisialisasi dan table 'urls' siap.\n", dataSourceName)
	return &Repository{DB: db}, nil
}

// save URL ke database
func (r *Repository) SaveURL(url *URL) error{
	const insertSQL = `INSERT INTO urls (short_code, long_url) VALUES (?, ?)`

	// db.Exec menjalankan query insert/update/delet
	result, err := r.DB.Exec(insertSQL, url.ShortCode, url.LongURL)
	if err != nil {
		return fmt.Errorf("gagal menyimpan URL: %w", err)
	}

	// opsional: mendapatkan ID yang baru dibuat
	id, err := result.LastInsertId()
	if err == nil {
		url.ID = int(id)
	}
	return nil
}

// GetLongURL mengambil URL asli berdasarkan ShortCode.
func (r *Repository) GetLongURL(shortCode string) (string, error) {
	const selectSQL = `SELECT long_url FROM urls WHERE short_code = ?`
	var longURL string
	
	// db.QueryRow mengambil satu baris hasil
	row := r.DB.QueryRow(selectSQL, shortCode)
	
	// row.Scan membaca hasil ke variabel longURL
	err := row.Scan(&longURL) 
	
	if err == sql.ErrNoRows {
		// Jika tidak ada baris yang cocok, kembalikan error spesifik
		return "", fmt.Errorf("short code tidak ditemukan")
	}
	if err != nil {
		return "", fmt.Errorf("gagal mengambil long URL: %w", err)
	}

	return longURL, nil
}