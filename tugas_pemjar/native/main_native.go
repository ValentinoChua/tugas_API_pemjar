package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ==========================================
// 1. Model Data (5 Entity)
// ==========================================

type Pengguna struct {
	ID         int       `json:"id"`
	Nama       string    `json:"nama"`
	Email      string    `json:"email"`
	Peran      string    `json:"peran"`
	DibuatPada time.Time `json:"dibuat_pada"`
}

type Kategori struct {
	ID        int    `json:"id"`
	Nama      string `json:"nama"`
	Slug      string `json:"slug"`
	Deskripsi string `json:"deskripsi"`
}

type Produk struct {
	ID         int     `json:"id"`
	Nama       string  `json:"nama"`
	KategoriID int     `json:"kategori_id"`
	Harga      float64 `json:"harga"`
	Stok       int     `json:"stok"`
	SKU        string  `json:"sku"`
}

type Pesanan struct {
	ID         int       `json:"id"`
	PenggunaID int       `json:"pengguna_id"`
	TotalHarga float64   `json:"total_harga"`
	Status     string    `json:"status"`
	DibuatPada time.Time `json:"dibuat_pada"`
}

type ItemPesanan struct {
	ID        int     `json:"id"`
	PesananID int     `json:"pesanan_id"`
	ProdukID  int     `json:"produk_id"`
	Jumlah    int     `json:"jumlah"`
	Subtotal  float64 `json:"subtotal"`
}

// ==========================================
// 2. Penyimpanan In-Memory & Mutex
// ==========================================

var (
	mu sync.Mutex

	daftarPengguna = []Pengguna{
		{ID: 1, Nama: "Budi Santoso", Email: "budi@example.com", Peran: "pelanggan", DibuatPada: time.Now()},
	}
	daftarKategori = []Kategori{
		{ID: 1, Nama: "Elektronik", Slug: "elektronik", Deskripsi: "Perangkat elektronik dan gadget"},
	}
	daftarProduk = []Produk{
		{ID: 1, Nama: "Keyboard Mekanikal", KategoriID: 1, Harga: 750000, Stok: 25, SKU: "ELK-001"},
	}
	daftarPesanan = []Pesanan{
		{ID: 1, PenggunaID: 1, TotalHarga: 1500000, Status: "lunas", DibuatPada: time.Now()},
	}
	daftarItemPesanan = []ItemPesanan{
		{ID: 1, PesananID: 1, ProdukID: 1, Jumlah: 2, Subtotal: 1500000},
	}

	nextPenggunaID    = 2
	nextKategoriID    = 2
	nextProdukID      = 2
	nextPesananID     = 2
	nextItemPesananID = 2
)

// ==========================================
// 3. Helper Response & Parsing
// ==========================================

func kirimJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func kirimError(w http.ResponseWriter, status int, pesan string) {
	kirimJSON(w, status, map[string]string{
		"galat": pesan,
	})
}

func parseIDDariPath(path, prefix string) (int, error) {
	idText := strings.TrimPrefix(path, prefix)
	idText = strings.Trim(idText, "/")
	if idText == "" || strings.Contains(idText, "/") {
		return 0, fmt.Errorf("id tidak valid")
	}
	id, err := strconv.Atoi(idText)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("id harus berupa angka positif")
	}
	return id, nil
}

// ==========================================
// 4. Handler Umum
// ==========================================

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		kirimError(w, http.StatusNotFound, "endpoint tidak ditemukan")
		return
	}
	kirimJSON(w, http.StatusOK, map[string]string{
		"pesan": "Server API Native Go berjalan",
	})
}

func healthzHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		kirimError(w, http.StatusMethodNotAllowed, "metode tidak diizinkan")
		return
	}
	kirimJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

// ==========================================
// 5. Handler Entity 1: Pengguna
// ==========================================

func penggunaHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		mu.Lock()
		defer mu.Unlock()
		kirimJSON(w, http.StatusOK, struct {
			Jumlah int        `json:"jumlah"`
			Data   []Pengguna `json:"data"`
		}{
			Jumlah: len(daftarPengguna),
			Data:   daftarPengguna,
		})
		return
	}

	if r.Method == http.MethodPost {
		var input Pengguna
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			kirimError(w, http.StatusBadRequest, "format JSON tidak valid")
			return
		}
		input.Nama = strings.TrimSpace(input.Nama)
		input.Email = strings.TrimSpace(input.Email)
		input.Peran = strings.TrimSpace(input.Peran)
		if input.Nama == "" || input.Email == "" {
			kirimError(w, http.StatusBadRequest, "nama dan email wajib diisi")
			return
		}
		if input.Peran == "" {
			input.Peran = "pelanggan"
		}

		mu.Lock()
		defer mu.Unlock()
		for _, p := range daftarPengguna {
			if strings.EqualFold(p.Email, input.Email) {
				kirimError(w, http.StatusConflict, "email sudah terdaftar")
				return
			}
		}
		input.ID = nextPenggunaID
		nextPenggunaID++
		input.DibuatPada = time.Now()
		daftarPengguna = append(daftarPengguna, input)
		kirimJSON(w, http.StatusCreated, input)
		return
	}

	kirimError(w, http.StatusMethodNotAllowed, "metode tidak diizinkan")
}

func penggunaByIDHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDDariPath(r.URL.Path, "/pengguna/")
	if err != nil {
		kirimError(w, http.StatusBadRequest, err.Error())
		return
	}

	mu.Lock()
	defer mu.Unlock()

	indeks := -1
	for i, p := range daftarPengguna {
		if p.ID == id {
			indeks = i
			break
		}
	}
	if indeks == -1 {
		kirimError(w, http.StatusNotFound, "pengguna tidak ditemukan")
		return
	}

	if r.Method == http.MethodGet {
		kirimJSON(w, http.StatusOK, daftarPengguna[indeks])
		return
	}

	if r.Method == http.MethodPut {
		var input Pengguna
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			kirimError(w, http.StatusBadRequest, "format JSON tidak valid")
			return
		}
		if nama := strings.TrimSpace(input.Nama); nama != "" {
			daftarPengguna[indeks].Nama = nama
		}
		if email := strings.TrimSpace(input.Email); email != "" {
			daftarPengguna[indeks].Email = email
		}
		if peran := strings.TrimSpace(input.Peran); peran != "" {
			daftarPengguna[indeks].Peran = peran
		}
		kirimJSON(w, http.StatusOK, daftarPengguna[indeks])
		return
	}

	if r.Method == http.MethodDelete {
		daftarPengguna = append(daftarPengguna[:indeks], daftarPengguna[indeks+1:]...)
		kirimJSON(w, http.StatusOK, map[string]string{
			"pesan": "pengguna berhasil dihapus",
		})
		return
	}

	kirimError(w, http.StatusMethodNotAllowed, "metode tidak diizinkan")
}

// ==========================================
// 6. Handler Entity 2: Kategori
// ==========================================

func kategoriHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		mu.Lock()
		defer mu.Unlock()
		kirimJSON(w, http.StatusOK, struct {
			Jumlah int        `json:"jumlah"`
			Data   []Kategori `json:"data"`
		}{
			Jumlah: len(daftarKategori),
			Data:   daftarKategori,
		})
		return
	}

	if r.Method == http.MethodPost {
		var input Kategori
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			kirimError(w, http.StatusBadRequest, "format JSON tidak valid")
			return
		}
		input.Nama = strings.TrimSpace(input.Nama)
		input.Slug = strings.TrimSpace(input.Slug)
		input.Deskripsi = strings.TrimSpace(input.Deskripsi)
		if input.Nama == "" || input.Slug == "" {
			kirimError(w, http.StatusBadRequest, "nama dan slug wajib diisi")
			return
		}

		mu.Lock()
		defer mu.Unlock()
		for _, k := range daftarKategori {
			if strings.EqualFold(k.Slug, input.Slug) {
				kirimError(w, http.StatusConflict, "slug kategori sudah ada")
				return
			}
		}
		input.ID = nextKategoriID
		nextKategoriID++
		daftarKategori = append(daftarKategori, input)
		kirimJSON(w, http.StatusCreated, input)
		return
	}

	kirimError(w, http.StatusMethodNotAllowed, "metode tidak diizinkan")
}

func kategoriByIDHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDDariPath(r.URL.Path, "/kategori/")
	if err != nil {
		kirimError(w, http.StatusBadRequest, err.Error())
		return
	}

	mu.Lock()
	defer mu.Unlock()

	indeks := -1
	for i, k := range daftarKategori {
		if k.ID == id {
			indeks = i
			break
		}
	}
	if indeks == -1 {
		kirimError(w, http.StatusNotFound, "kategori tidak ditemukan")
		return
	}

	if r.Method == http.MethodGet {
		kirimJSON(w, http.StatusOK, daftarKategori[indeks])
		return
	}

	if r.Method == http.MethodPut {
		var input Kategori
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			kirimError(w, http.StatusBadRequest, "format JSON tidak valid")
			return
		}
		if nama := strings.TrimSpace(input.Nama); nama != "" {
			daftarKategori[indeks].Nama = nama
		}
		if slug := strings.TrimSpace(input.Slug); slug != "" {
			daftarKategori[indeks].Slug = slug
		}
		if deskripsi := strings.TrimSpace(input.Deskripsi); deskripsi != "" {
			daftarKategori[indeks].Deskripsi = deskripsi
		}
		kirimJSON(w, http.StatusOK, daftarKategori[indeks])
		return
	}

	if r.Method == http.MethodDelete {
		daftarKategori = append(daftarKategori[:indeks], daftarKategori[indeks+1:]...)
		kirimJSON(w, http.StatusOK, map[string]string{
			"pesan": "kategori berhasil dihapus",
		})
		return
	}

	kirimError(w, http.StatusMethodNotAllowed, "metode tidak diizinkan")
}

// ==========================================
// 7. Handler Entity 3: Produk
// ==========================================

func produkHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		mu.Lock()
		defer mu.Unlock()
		kirimJSON(w, http.StatusOK, struct {
			Jumlah int      `json:"jumlah"`
			Data   []Produk `json:"data"`
		}{
			Jumlah: len(daftarProduk),
			Data:   daftarProduk,
		})
		return
	}

	if r.Method == http.MethodPost {
		var input Produk
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			kirimError(w, http.StatusBadRequest, "format JSON tidak valid")
			return
		}
		input.Nama = strings.TrimSpace(input.Nama)
		input.SKU = strings.TrimSpace(input.SKU)
		if input.Nama == "" || input.Harga <= 0 {
			kirimError(w, http.StatusBadRequest, "nama dan harga lebih dari 0 wajib diisi")
			return
		}

		mu.Lock()
		defer mu.Unlock()
		input.ID = nextProdukID
		nextProdukID++
		daftarProduk = append(daftarProduk, input)
		kirimJSON(w, http.StatusCreated, input)
		return
	}

	kirimError(w, http.StatusMethodNotAllowed, "metode tidak diizinkan")
}

func produkByIDHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDDariPath(r.URL.Path, "/produk/")
	if err != nil {
		kirimError(w, http.StatusBadRequest, err.Error())
		return
	}

	mu.Lock()
	defer mu.Unlock()

	indeks := -1
	for i, p := range daftarProduk {
		if p.ID == id {
			indeks = i
			break
		}
	}
	if indeks == -1 {
		kirimError(w, http.StatusNotFound, "produk tidak ditemukan")
		return
	}

	if r.Method == http.MethodGet {
		kirimJSON(w, http.StatusOK, daftarProduk[indeks])
		return
	}

	if r.Method == http.MethodPut {
		var input Produk
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			kirimError(w, http.StatusBadRequest, "format JSON tidak valid")
			return
		}
		if nama := strings.TrimSpace(input.Nama); nama != "" {
			daftarProduk[indeks].Nama = nama
		}
		if input.KategoriID > 0 {
			daftarProduk[indeks].KategoriID = input.KategoriID
		}
		if input.Harga > 0 {
			daftarProduk[indeks].Harga = input.Harga
		}
		if input.Stok >= 0 {
			daftarProduk[indeks].Stok = input.Stok
		}
		if sku := strings.TrimSpace(input.SKU); sku != "" {
			daftarProduk[indeks].SKU = sku
		}
		kirimJSON(w, http.StatusOK, daftarProduk[indeks])
		return
	}

	if r.Method == http.MethodDelete {
		daftarProduk = append(daftarProduk[:indeks], daftarProduk[indeks+1:]...)
		kirimJSON(w, http.StatusOK, map[string]string{
			"pesan": "produk berhasil dihapus",
		})
		return
	}

	kirimError(w, http.StatusMethodNotAllowed, "metode tidak diizinkan")
}

// ==========================================
// 8. Handler Entity 4: Pesanan
// ==========================================

func pesananHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		mu.Lock()
		defer mu.Unlock()
		kirimJSON(w, http.StatusOK, struct {
			Jumlah int       `json:"jumlah"`
			Data   []Pesanan `json:"data"`
		}{
			Jumlah: len(daftarPesanan),
			Data:   daftarPesanan,
		})
		return
	}

	if r.Method == http.MethodPost {
		var input Pesanan
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			kirimError(w, http.StatusBadRequest, "format JSON tidak valid")
			return
		}
		input.Status = strings.TrimSpace(input.Status)
		if input.PenggunaID <= 0 {
			kirimError(w, http.StatusBadRequest, "pengguna_id wajib diisi")
			return
		}
		if input.Status == "" {
			input.Status = "menunggu"
		}

		mu.Lock()
		defer mu.Unlock()
		input.ID = nextPesananID
		nextPesananID++
		input.DibuatPada = time.Now()
		daftarPesanan = append(daftarPesanan, input)
		kirimJSON(w, http.StatusCreated, input)
		return
	}

	kirimError(w, http.StatusMethodNotAllowed, "metode tidak diizinkan")
}

func pesananByIDHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDDariPath(r.URL.Path, "/pesanan/")
	if err != nil {
		kirimError(w, http.StatusBadRequest, err.Error())
		return
	}

	mu.Lock()
	defer mu.Unlock()

	indeks := -1
	for i, p := range daftarPesanan {
		if p.ID == id {
			indeks = i
			break
		}
	}
	if indeks == -1 {
		kirimError(w, http.StatusNotFound, "pesanan tidak ditemukan")
		return
	}

	if r.Method == http.MethodGet {
		kirimJSON(w, http.StatusOK, daftarPesanan[indeks])
		return
	}

	if r.Method == http.MethodPut {
		var input Pesanan
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			kirimError(w, http.StatusBadRequest, "format JSON tidak valid")
			return
		}
		if input.PenggunaID > 0 {
			daftarPesanan[indeks].PenggunaID = input.PenggunaID
		}
		if input.TotalHarga > 0 {
			daftarPesanan[indeks].TotalHarga = input.TotalHarga
		}
		if status := strings.TrimSpace(input.Status); status != "" {
			daftarPesanan[indeks].Status = status
		}
		kirimJSON(w, http.StatusOK, daftarPesanan[indeks])
		return
	}

	if r.Method == http.MethodDelete {
		daftarPesanan = append(daftarPesanan[:indeks], daftarPesanan[indeks+1:]...)
		kirimJSON(w, http.StatusOK, map[string]string{
			"pesan": "pesanan berhasil dihapus",
		})
		return
	}

	kirimError(w, http.StatusMethodNotAllowed, "metode tidak diizinkan")
}

// ==========================================
// 9. Handler Entity 5: Item Pesanan
// ==========================================

func itemPesananHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		mu.Lock()
		defer mu.Unlock()
		kirimJSON(w, http.StatusOK, struct {
			Jumlah int           `json:"jumlah"`
			Data   []ItemPesanan `json:"data"`
		}{
			Jumlah: len(daftarItemPesanan),
			Data:   daftarItemPesanan,
		})
		return
	}

	if r.Method == http.MethodPost {
		var input ItemPesanan
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			kirimError(w, http.StatusBadRequest, "format JSON tidak valid")
			return
		}
		if input.PesananID <= 0 || input.ProdukID <= 0 || input.Jumlah <= 0 {
			kirimError(w, http.StatusBadRequest, "pesanan_id, produk_id, dan jumlah lebih dari 0 wajib diisi")
			return
		}

		mu.Lock()
		defer mu.Unlock()
		input.ID = nextItemPesananID
		nextItemPesananID++
		daftarItemPesanan = append(daftarItemPesanan, input)
		kirimJSON(w, http.StatusCreated, input)
		return
	}

	kirimError(w, http.StatusMethodNotAllowed, "metode tidak diizinkan")
}

func itemPesananByIDHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDDariPath(r.URL.Path, "/item-pesanan/")
	if err != nil {
		kirimError(w, http.StatusBadRequest, err.Error())
		return
	}

	mu.Lock()
	defer mu.Unlock()

	indeks := -1
	for i, item := range daftarItemPesanan {
		if item.ID == id {
			indeks = i
			break
		}
	}
	if indeks == -1 {
		kirimError(w, http.StatusNotFound, "item pesanan tidak ditemukan")
		return
	}

	if r.Method == http.MethodGet {
		kirimJSON(w, http.StatusOK, daftarItemPesanan[indeks])
		return
	}

	if r.Method == http.MethodPut {
		var input ItemPesanan
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			kirimError(w, http.StatusBadRequest, "format JSON tidak valid")
			return
		}
		if input.PesananID > 0 {
			daftarItemPesanan[indeks].PesananID = input.PesananID
		}
		if input.ProdukID > 0 {
			daftarItemPesanan[indeks].ProdukID = input.ProdukID
		}
		if input.Jumlah > 0 {
			daftarItemPesanan[indeks].Jumlah = input.Jumlah
		}
		if input.Subtotal > 0 {
			daftarItemPesanan[indeks].Subtotal = input.Subtotal
		}
		kirimJSON(w, http.StatusOK, daftarItemPesanan[indeks])
		return
	}

	if r.Method == http.MethodDelete {
		daftarItemPesanan = append(daftarItemPesanan[:indeks], daftarItemPesanan[indeks+1:]...)
		kirimJSON(w, http.StatusOK, map[string]string{
			"pesan": "item pesanan berhasil dihapus",
		})
		return
	}

	kirimError(w, http.StatusMethodNotAllowed, "metode tidak diizinkan")
}

// ==========================================
// 10. Main Server (net/http)
// ==========================================

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/healthz", healthzHandler)

	http.HandleFunc("/pengguna", penggunaHandler)
	http.HandleFunc("/pengguna/", penggunaByIDHandler)

	http.HandleFunc("/kategori", kategoriHandler)
	http.HandleFunc("/kategori/", kategoriByIDHandler)

	http.HandleFunc("/produk", produkHandler)
	http.HandleFunc("/produk/", produkByIDHandler)

	http.HandleFunc("/pesanan", pesananHandler)
	http.HandleFunc("/pesanan/", pesananByIDHandler)

	http.HandleFunc("/item-pesanan", itemPesananHandler)
	http.HandleFunc("/item-pesanan/", itemPesananByIDHandler)

	alamat := ":8080"
	fmt.Printf("Server native Go berjalan di http://localhost%s\n", alamat)
	if err := http.ListenAndServe(alamat, nil); err != nil {
		fmt.Printf("Gagal menjalankan server: %v\n", err)
	}
}