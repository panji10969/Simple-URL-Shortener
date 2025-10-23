package main

import (
	"encoding/json"
	"fmt"
	"go-url-shortener/internal/repository"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

type ShortRequest struct {
	LongURL  string `json:"long_url"`
}

func main() {
	// 1. Inisialisasi Database
	repo, err := repository.InitDB("url_shortener.db") // Nama file database: url_shortener.db
	if err != nil {
		log.Fatalf("Fatal: Gagal inisialisasi database: %v", err)
	}
	defer repo.DB.Close() // Pastikan koneksi ditutup saat main() selesai

	// 2. Setup Router
	router := mux.NewRouter()

	// 3. Daftarkan Handler (akan kita buat di langkah selanjutnya)
	// Perhatikan kita "inject" repo ke dalam handler function
	router.HandleFunc("/shorten", ShortenHandler(repo)).Methods("POST")
	router.HandleFunc("/{code}", RedirectHandler(repo)).Methods("GET")
    
	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", router)) // Kita nonaktifkan dulu

	// Untuk sementara, kita tes simpan dan ambil
	//testDB(repo)
}

// fungsi sementara untuk menguji repository
//func testDB(r *repository.Repository) {
	// 1. simpan URL
//	testURL := &repository.URL{
//		ShortCode: "gocode",
//		LongURL: "http://www.golang.org",
//	}

//	log.Println("Mencoba menyimpan URL:", testURL.LongURL)
//  err := r.SaveURL(testURL)
//   if err != nil {
//        log.Println("Gagal menyimpan (mungkin karena sudah ada):", err)
//    } else {
//        log.Println("Berhasil menyimpan dengan ShortCode:", testURL.ShortCode)
//    }

//	// 2. Ambil URL
//    longURL, err := r.GetLongURL("gocode")
//    if err != nil {
//        log.Println("Gagal mengambil URL:", err)
//    } else {
//        log.Println("Berhasil mengambil Long URL:", longURL)
//    }
//}

func ShortenHandler(repo *repository.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req ShortRequest

		// 1. dekode json dari body request
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "Invalid request playload", http.StatusBadRequest)
			return
		}

		if req.LongURL == "" {
			http.Error(w, "Long URL is required", http.StatusBadRequest)
			return
		}

		// 2. buat short code sederhana
		// untuk project sederhana menggunakan timestamp saat ini dan perlu import time
		shortCode := fmt.Sprintf("%x", time.Now().UnixNano()/int64(time.Millisecond))[:6]

		url := &repository.URL{
			ShortCode: shortCode,
			LongURL: req.LongURL,
		}

		// 3. simpan ke database
		err = repo.SaveURL(url)
		if err != nil {
			log.Printf("Database error: %v", err)
			http.Error(w, "Internal server error saving URL", http.StatusInternalServerError)
			return
		}

		// 4. kirim respon berhasil
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"short_code": shortCode, "long_url": req.LongURL})
	}
}

// RedirectHandler menangani permintaan GET untuk melakukan redirect
func RedirectHandler(repo *repository.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. Ambil Variabel dari URL (short code)
		vars := mux.Vars(r)
		shortCode := vars["code"]

		if shortCode == "" {
			http.Error(w, "Short code not provided", http.StatusBadRequest)
			return
		}

		// 2. Cari Long URL di Database
		longURL, err := repo.GetLongURL(shortCode)
		if err != nil {
			// Asumsi GetLongURL mengembalikan error jika tidak ditemukan
			http.Error(w, "URL not found", http.StatusNotFound)
			return
		}

		// 3. Lakukan Redirect
		// StatusFound (302) adalah yang paling umum untuk shortener.
		http.Redirect(w, r, longURL, http.StatusFound)
	}
}