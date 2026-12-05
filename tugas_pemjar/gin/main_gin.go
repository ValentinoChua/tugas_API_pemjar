package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// ==========================================
// 1. Model Data (5 Entity)
// ==========================================

type Pengguna struct {
	ID         int       `json:"id"`
	Nama       string    `json:"nama" binding:"required"`
	Email      string    `json:"email" binding:"required,email"`
	Peran      string    `json:"peran"`
	DibuatPada time.Time `json:"dibuat_pada"`
}

type Kategori struct {
	ID        int    `json:"id"`
	Nama      string `json:"nama" binding:"required"`
	Slug      string `json:"slug" binding:"required"`
	Deskripsi string `json:"deskripsi"`
}

type Produk struct {
	ID         int     `json:"id"`
	Nama       string  `json:"nama" binding:"required"`
	KategoriID int     `json:"kategori_id" binding:"required"`
	Harga      float64 `json:"harga" binding:"required,gt=0"`
	Stok       int     `json:"stok" binding:"gte=0"`
	SKU        string  `json:"sku"`
}

type Pesanan struct {
	ID         int       `json:"id"`
	PenggunaID int       `json:"pengguna_id" binding:"required"`
	TotalHarga float64   `json:"total_harga"`
	Status     string    `json:"status"`
	DibuatPada time.Time `json:"dibuat_pada"`
}

type ItemPesanan struct {
	ID        int     `json:"id"`
	PesananID int     `json:"pesanan_id" binding:"required"`
	ProdukID  int     `json:"produk_id" binding:"required"`
	Jumlah    int     `json:"jumlah" binding:"required,gt=0"`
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
// 3. Helper Response & Parameter
// ==========================================

func kirimError(c *gin.Context, status int, pesan string) {
	c.JSON(status, gin.H{"galat": pesan})
}

func ambilID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		kirimError(c, http.StatusBadRequest, "id harus berupa angka positif")
		return 0, false
	}
	return id, true
}

// ==========================================
// 4. Handler Entity 1: Pengguna
// ==========================================

func getPenggunaHandler(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()
	c.JSON(http.StatusOK, gin.H{
		"jumlah": len(daftarPengguna),
		"data":   daftarPengguna,
	})
}

func getPenggunaByIDHandler(c *gin.Context) {
	id, ok := ambilID(c)
	if !ok {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for _, p := range daftarPengguna {
		if p.ID == id {
			c.JSON(http.StatusOK, p)
			return
		}
	}
	kirimError(c, http.StatusNotFound, "pengguna tidak ditemukan")
}

func createPenggunaHandler(c *gin.Context) {
	var input Pengguna
	if err := c.ShouldBindJSON(&input); err != nil {
		kirimError(c, http.StatusBadRequest, err.Error())
		return
	}
	input.Nama = strings.TrimSpace(input.Nama)
	input.Email = strings.TrimSpace(input.Email)
	input.Peran = strings.TrimSpace(input.Peran)
	if input.Peran == "" {
		input.Peran = "pelanggan"
	}

	mu.Lock()
	defer mu.Unlock()
	for _, p := range daftarPengguna {
		if strings.EqualFold(p.Email, input.Email) {
			kirimError(c, http.StatusConflict, "email sudah terdaftar")
			return
		}
	}
	input.ID = nextPenggunaID
	nextPenggunaID++
	input.DibuatPada = time.Now()
	daftarPengguna = append(daftarPengguna, input)
	c.JSON(http.StatusCreated, input)
}

func updatePenggunaHandler(c *gin.Context) {
	id, ok := ambilID(c)
	if !ok {
		return
	}
	var input struct {
		Nama  string `json:"nama"`
		Email string `json:"email"`
		Peran string `json:"peran"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		kirimError(c, http.StatusBadRequest, err.Error())
		return
	}

	mu.Lock()
	defer mu.Unlock()
	for i, p := range daftarPengguna {
		if p.ID == id {
			if nama := strings.TrimSpace(input.Nama); nama != "" {
				daftarPengguna[i].Nama = nama
			}
			if email := strings.TrimSpace(input.Email); email != "" {
				daftarPengguna[i].Email = email
			}
			if peran := strings.TrimSpace(input.Peran); peran != "" {
				daftarPengguna[i].Peran = peran
			}
			c.JSON(http.StatusOK, daftarPengguna[i])
			return
		}
	}
	kirimError(c, http.StatusNotFound, "pengguna tidak ditemukan")
}


func deletePenggunaHandler(c *gin.Context) {
	id, ok := ambilID(c)
	if !ok {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for i, p := range daftarPengguna {
		if p.ID == id {
			daftarPengguna = append(daftarPengguna[:i], daftarPengguna[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"pesan": "pengguna berhasil dihapus"})
			return
		}
	}
	kirimError(c, http.StatusNotFound, "pengguna tidak ditemukan")
}

// ==========================================
// 5. Handler Entity 2: Kategori
// ==========================================

func getKategoriHandler(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()
	c.JSON(http.StatusOK, gin.H{
		"jumlah": len(daftarKategori),
		"data":   daftarKategori,
	})
}

func getKategoriByIDHandler(c *gin.Context) {
	id, ok := ambilID(c)
	if !ok {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for _, k := range daftarKategori {
		if k.ID == id {
			c.JSON(http.StatusOK, k)
			return
		}
	}
	kirimError(c, http.StatusNotFound, "kategori tidak ditemukan")
}

func createKategoriHandler(c *gin.Context) {
	var input Kategori
	if err := c.ShouldBindJSON(&input); err != nil {
		kirimError(c, http.StatusBadRequest, err.Error())
		return
	}
	input.Nama = strings.TrimSpace(input.Nama)
	input.Slug = strings.TrimSpace(input.Slug)
	input.Deskripsi = strings.TrimSpace(input.Deskripsi)

	mu.Lock()
	defer mu.Unlock()
	for _, k := range daftarKategori {
		if strings.EqualFold(k.Slug, input.Slug) {
			kirimError(c, http.StatusConflict, "slug kategori sudah ada")
			return
		}
	}
	input.ID = nextKategoriID
	nextKategoriID++
	daftarKategori = append(daftarKategori, input)
	c.JSON(http.StatusCreated, input)
}

func updateKategoriHandler(c *gin.Context) {
	id, ok := ambilID(c)
	if !ok {
		return
	}
	var input struct {
		Nama      string `json:"nama"`
		Slug      string `json:"slug"`
		Deskripsi string `json:"deskripsi"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		kirimError(c, http.StatusBadRequest, err.Error())
		return
	}

	mu.Lock()
	defer mu.Unlock()
	for i, k := range daftarKategori {
		if k.ID == id {
			if nama := strings.TrimSpace(input.Nama); nama != "" {
				daftarKategori[i].Nama = nama
			}
			if slug := strings.TrimSpace(input.Slug); slug != "" {
				daftarKategori[i].Slug = slug
			}
			if deskripsi := strings.TrimSpace(input.Deskripsi); deskripsi != "" {
				daftarKategori[i].Deskripsi = deskripsi
			}
			c.JSON(http.StatusOK, daftarKategori[i])
			return
		}
	}
	kirimError(c, http.StatusNotFound, "kategori tidak ditemukan")
}

func deleteKategoriHandler(c *gin.Context) {
	id, ok := ambilID(c)
	if !ok {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for i, k := range daftarKategori {
		if k.ID == id {
			daftarKategori = append(daftarKategori[:i], daftarKategori[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"pesan": "kategori berhasil dihapus"})
			return
		}
	}
	kirimError(c, http.StatusNotFound, "kategori tidak ditemukan")
}

// ==========================================
// 6. Handler Entity 3: Produk
// ==========================================

func getProdukHandler(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()
	c.JSON(http.StatusOK, gin.H{
		"jumlah": len(daftarProduk),
		"data":   daftarProduk,
	})
}

func getProdukByIDHandler(c *gin.Context) {
	id, ok := ambilID(c)
	if !ok {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for _, p := range daftarProduk {
		if p.ID == id {
			c.JSON(http.StatusOK, p)
			return
		}
	}
	kirimError(c, http.StatusNotFound, "produk tidak ditemukan")
}

func createProdukHandler(c *gin.Context) {
	var input Produk
	if err := c.ShouldBindJSON(&input); err != nil {
		kirimError(c, http.StatusBadRequest, err.Error())
		return
	}
	input.Nama = strings.TrimSpace(input.Nama)
	input.SKU = strings.TrimSpace(input.SKU)

	mu.Lock()
	defer mu.Unlock()
	input.ID = nextProdukID
	nextProdukID++
	daftarProduk = append(daftarProduk, input)
	c.JSON(http.StatusCreated, input)
}

func updateProdukHandler(c *gin.Context) {
	id, ok := ambilID(c)
	if !ok {
		return
	}
	var input struct {
		Nama       string  `json:"nama"`
		KategoriID int     `json:"kategori_id"`
		Harga      float64 `json:"harga"`
		Stok       *int    `json:"stok"`
		SKU        string  `json:"sku"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		kirimError(c, http.StatusBadRequest, err.Error())
		return
	}

	mu.Lock()
	defer mu.Unlock()
	for i, p := range daftarProduk {
		if p.ID == id {
			if nama := strings.TrimSpace(input.Nama); nama != "" {
				daftarProduk[i].Nama = nama
			}
			if input.KategoriID > 0 {
				daftarProduk[i].KategoriID = input.KategoriID
			}
			if input.Harga > 0 {
				daftarProduk[i].Harga = input.Harga
			}
			if input.Stok != nil && *input.Stok >= 0 {
				daftarProduk[i].Stok = *input.Stok
			}
			if sku := strings.TrimSpace(input.SKU); sku != "" {
				daftarProduk[i].SKU = sku
			}
			c.JSON(http.StatusOK, daftarProduk[i])
			return
		}
	}
	kirimError(c, http.StatusNotFound, "produk tidak ditemukan")
}

func deleteProdukHandler(c *gin.Context) {
	id, ok := ambilID(c)
	if !ok {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for i, p := range daftarProduk {
		if p.ID == id {
			daftarProduk = append(daftarProduk[:i], daftarProduk[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"pesan": "produk berhasil dihapus"})
			return
		}
	}
	kirimError(c, http.StatusNotFound, "produk tidak ditemukan")
}

// ==========================================
// 7. Handler Entity 4: Pesanan
// ==========================================

func getPesananHandler(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()
	c.JSON(http.StatusOK, gin.H{
		"jumlah": len(daftarPesanan),
		"data":   daftarPesanan,
	})
}

func getPesananByIDHandler(c *gin.Context) {
	id, ok := ambilID(c)
	if !ok {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for _, p := range daftarPesanan {
		if p.ID == id {
			c.JSON(http.StatusOK, p)
			return
		}
	}
	kirimError(c, http.StatusNotFound, "pesanan tidak ditemukan")
}

func createPesananHandler(c *gin.Context) {
	var input Pesanan
	if err := c.ShouldBindJSON(&input); err != nil {
		kirimError(c, http.StatusBadRequest, err.Error())
		return
	}
	input.Status = strings.TrimSpace(input.Status)
	if input.Status == "" {
		input.Status = "menunggu"
	}

	mu.Lock()
	defer mu.Unlock()
	input.ID = nextPesananID
	nextPesananID++
	input.DibuatPada = time.Now()
	daftarPesanan = append(daftarPesanan, input)
	c.JSON(http.StatusCreated, input)
}

func updatePesananHandler(c *gin.Context) {
	id, ok := ambilID(c)
	if !ok {
		return
	}
	var input struct {
		PenggunaID int     `json:"pengguna_id"`
		TotalHarga float64 `json:"total_harga"`
		Status     string  `json:"status"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		kirimError(c, http.StatusBadRequest, err.Error())
		return
	}

	mu.Lock()
	defer mu.Unlock()
	for i, p := range daftarPesanan {
		if p.ID == id {
			if input.PenggunaID > 0 {
				daftarPesanan[i].PenggunaID = input.PenggunaID
			}
			if input.TotalHarga > 0 {
				daftarPesanan[i].TotalHarga = input.TotalHarga
			}
			if status := strings.TrimSpace(input.Status); status != "" {
				daftarPesanan[i].Status = status
			}
			c.JSON(http.StatusOK, daftarPesanan[i])
			return
		}
	}
	kirimError(c, http.StatusNotFound, "pesanan tidak ditemukan")
}

func deletePesananHandler(c *gin.Context) {
	id, ok := ambilID(c)
	if !ok {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for i, p := range daftarPesanan {
		if p.ID == id {
			daftarPesanan = append(daftarPesanan[:i], daftarPesanan[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"pesan": "pesanan berhasil dihapus"})
			return
		}
	}
	kirimError(c, http.StatusNotFound, "pesanan tidak ditemukan")
}

// ==========================================
// 8. Handler Entity 5: Item Pesanan
// ==========================================

func getItemPesananHandler(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()
	c.JSON(http.StatusOK, gin.H{
		"jumlah": len(daftarItemPesanan),
		"data":   daftarItemPesanan,
	})
}

func getItemPesananByIDHandler(c *gin.Context) {
	id, ok := ambilID(c)
	if !ok {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for _, item := range daftarItemPesanan {
		if item.ID == id {
			c.JSON(http.StatusOK, item)
			return
		}
	}
	kirimError(c, http.StatusNotFound, "item pesanan tidak ditemukan")
}

func createItemPesananHandler(c *gin.Context) {
	var input ItemPesanan
	if err := c.ShouldBindJSON(&input); err != nil {
		kirimError(c, http.StatusBadRequest, err.Error())
		return
	}

	mu.Lock()
	defer mu.Unlock()
	input.ID = nextItemPesananID
	nextItemPesananID++
	daftarItemPesanan = append(daftarItemPesanan, input)
	c.JSON(http.StatusCreated, input)
}

func updateItemPesananHandler(c *gin.Context) {
	id, ok := ambilID(c)
	if !ok {
		return
	}
	var input struct {
		PesananID int     `json:"pesanan_id"`
		ProdukID  int     `json:"produk_id"`
		Jumlah    int     `json:"jumlah"`
		Subtotal  float64 `json:"subtotal"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		kirimError(c, http.StatusBadRequest, err.Error())
		return
	}

	mu.Lock()
	defer mu.Unlock()
	for i, item := range daftarItemPesanan {
		if item.ID == id {
			if input.PesananID > 0 {
				daftarItemPesanan[i].PesananID = input.PesananID
			}
			if input.ProdukID > 0 {
				daftarItemPesanan[i].ProdukID = input.ProdukID
			}
			if input.Jumlah > 0 {
				daftarItemPesanan[i].Jumlah = input.Jumlah
			}
			if input.Subtotal > 0 {
				daftarItemPesanan[i].Subtotal = input.Subtotal
			}
			c.JSON(http.StatusOK, daftarItemPesanan[i])
			return
		}
	}
	kirimError(c, http.StatusNotFound, "item pesanan tidak ditemukan")
}

func deleteItemPesananHandler(c *gin.Context) {
	id, ok := ambilID(c)
	if !ok {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for i, item := range daftarItemPesanan {
		if item.ID == id {
			daftarItemPesanan = append(daftarItemPesanan[:i], daftarItemPesanan[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"pesan": "item pesanan berhasil dihapus"})
			return
		}
	}
	kirimError(c, http.StatusNotFound, "item pesanan tidak ditemukan")
}

// ==========================================
// 9. Main Server (Gin Framework)
// ==========================================

func main() {
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"pesan": "Server API Gin Go berjalan"})
	})
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	pengguna := r.Group("/pengguna")
	{
		pengguna.GET("", getPenggunaHandler)
		pengguna.GET("/:id", getPenggunaByIDHandler)
		pengguna.POST("", createPenggunaHandler)
		pengguna.PUT("/:id", updatePenggunaHandler)
		pengguna.DELETE("/:id", deletePenggunaHandler)
	}

	kategori := r.Group("/kategori")
	{
		kategori.GET("", getKategoriHandler)
		kategori.GET("/:id", getKategoriByIDHandler)
		kategori.POST("", createKategoriHandler)
		kategori.PUT("/:id", updateKategoriHandler)
		kategori.DELETE("/:id", deleteKategoriHandler)
	}

	produk := r.Group("/produk")
	{
		produk.GET("", getProdukHandler)
		produk.GET("/:id", getProdukByIDHandler)
		produk.POST("", createProdukHandler)
		produk.PUT("/:id", updateProdukHandler)
		produk.DELETE("/:id", deleteProdukHandler)
	}

	pesanan := r.Group("/pesanan")
	{
		pesanan.GET("", getPesananHandler)
		pesanan.GET("/:id", getPesananByIDHandler)
		pesanan.POST("", createPesananHandler)
		pesanan.PUT("/:id", updatePesananHandler)
		pesanan.DELETE("/:id", deletePesananHandler)
	}

	itemPesanan := r.Group("/item-pesanan")
	{
		itemPesanan.GET("", getItemPesananHandler)
		itemPesanan.GET("/:id", getItemPesananByIDHandler)
		itemPesanan.POST("", createItemPesananHandler)
		itemPesanan.PUT("/:id", updateItemPesananHandler)
		itemPesanan.DELETE("/:id", deleteItemPesananHandler)
	}

	alamat := ":8081"
	fmt.Printf("Server Gin Go berjalan di http://localhost%s\n", alamat)
	if err := r.Run(alamat); err != nil {
		fmt.Printf("Gagal menjalankan server: %v\n", err)
	}
}