package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"shop/models"
	"strconv"
	"strings"
	"time"
)

// Handler - barcha handlerlar uchun asosiy struct
type Handler struct {
	db   *sql.DB
	demo bool // DB yo'q bo'lganda demo ma'lumot ishlating
}

func New(db *sql.DB) *Handler {
	demo := false
	if err := db.Ping(); err != nil {
		demo = true
	}
	return &Handler{db: db, demo: demo}
}

// ══════════════════════════════════════
// HELPERS
// ══════════════════════════════════════

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func ok(w http.ResponseWriter, data interface{}) {
	writeJSON(w, http.StatusOK, models.Response{Success: true, Data: data})
}

func created(w http.ResponseWriter, data interface{}) {
	writeJSON(w, http.StatusCreated, models.Response{Success: true, Data: data})
}

func fail(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, models.Response{Success: false, Error: msg})
}

func pathID(r *http.Request, prefix string) (int, error) {
	part := strings.TrimPrefix(r.URL.Path, prefix)
	part = strings.Trim(part, "/")
	return strconv.Atoi(part)
}

// ══════════════════════════════════════
// MIGRATIONS
// ══════════════════════════════════════

func RunMigrations(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			email VARCHAR(100) UNIQUE NOT NULL,
			password VARCHAR(200) NOT NULL,
			created_at TIMESTAMP DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS category (
			id SERIAL PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			picture VARCHAR(300) DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS products (
			id SERIAL PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			description VARCHAR(500) DEFAULT '',
			price INT DEFAULT 0,
			picture VARCHAR(300) DEFAULT '',
			category_id INT REFERENCES category(id) ON DELETE SET NULL
		)`,
		`CREATE TABLE IF NOT EXISTS cart (
			id SERIAL PRIMARY KEY,
			user_id INT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS cartitems (
			id SERIAL PRIMARY KEY,
			cart_id INT NOT NULL,
			product_id INT NOT NULL,
			amount INT DEFAULT 1
		)`,
		`CREATE TABLE IF NOT EXISTS orders (
			id SERIAL PRIMARY KEY,
			user_id INT NOT NULL,
			status VARCHAR(20) DEFAULT 'pending',
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS orderitems (
			id SERIAL PRIMARY KEY,
			order_id INT NOT NULL,
			product_id INT NOT NULL,
			amount INT DEFAULT 1,
			price INT DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS likes (
			id SERIAL PRIMARY KEY,
			product_id INT NOT NULL,
			user_id INT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS message (
			id SERIAL PRIMARY KEY,
			content VARCHAR(500) NOT NULL,
			chat_id VARCHAR(100) NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS sale (
			id SERIAL PRIMARY KEY,
			order_id INT NOT NULL,
			product_id INT NOT NULL,
			user_id INT NOT NULL
		)`,
	}

	for _, q := range queries {
		if _, err := db.Exec(q); err != nil {
			return fmt.Errorf("migration xato: %v", err)
		}
	}
	fmt.Println("✅ Jadvallar tayyor!")

	// Demo ma'lumotlar qo'shish
	seedDemo(db)
	return nil
}

func seedDemo(db *sql.DB) {
	// Kategoriya qo'shish (agar bo'lmasa)
	var count int
	db.QueryRow("SELECT COUNT(*) FROM category").Scan(&count)
	if count > 0 {
		return
	}

	cats := []struct{ name, pic string }{
		{"Charm Sumkalar", ""},
		{"Zanjir Sumkalar", ""},
		{"Klach Sumkalar", ""},
		{"Ryukzaklar", ""},
		{"Shopper Sumkalar", ""},
	}
	for _, c := range cats {
		db.Exec("INSERT INTO category(name, picture) VALUES($1,$2)", c.name, c.pic)
	}

	products := []struct {
		name, desc, pic string
		price, catID    int
	}{
		{"Milano Luxury Bag", "Italiya charm terisi, oltin brestlet", "", 1850000, 1},
		{"Paris Chain Bag", "Zanjir tutqich, kichkina va nafis", "", 2200000, 2},
		{"Evening Clutch", "Kechki ziyofatlar uchun ideal, kristal bezak", "", 950000, 3},
		{"City Backpack Pro", "Ko'p bo'limli, noutbuk uchun maxsus joy", "", 780000, 4},
		{"Shopper XL Tote", "Katta hajmli kunlik sumka, kuchli charm", "", 1150000, 5},
		{"Mini Pearl Bag", "Marvarid bezagi, maxsus chekli nashr", "", 3200000, 1},
		{"Classic Leather Tote", "Qora charm, biznes uslub", "", 1620000, 1},
		{"Rose Gold Chain", "Pushti oltin rang, bayramlar uchun", "", 2750000, 2},
	}
	for _, p := range products {
		db.Exec("INSERT INTO products(name,description,price,picture,category_id) VALUES($1,$2,$3,$4,$5)",
			p.name, p.desc, p.price, p.pic, p.catID)
	}
	fmt.Println("✅ Demo ma'lumotlar qo'shildi!")
}

// ══════════════════════════════════════
// DEMO (DB yo'q bo'lganda)
// ══════════════════════════════════════

var demoCategories = []models.Category{
	{ID: 1, Name: "Charm Sumkalar", Picture: ""},
	{ID: 2, Name: "Zanjir Sumkalar", Picture: ""},
	{ID: 3, Name: "Klach Sumkalar", Picture: ""},
	{ID: 4, Name: "Ryukzaklar", Picture: ""},
	{ID: 5, Name: "Shopper Sumkalar", Picture: ""},
}

var demoProducts = []models.Product{
	{ID: 1, Name: "Milano Luxury Bag", Description: "Italiya charm terisi, oltin brestlet", Price: 1850000, Picture: "", CategoryID: 1},
	{ID: 2, Name: "Paris Chain Bag", Description: "Zanjir tutqich, kichkina va nafis", Price: 2200000, Picture: "", CategoryID: 2},
	{ID: 3, Name: "Evening Clutch", Description: "Kechki ziyofatlar uchun ideal", Price: 950000, Picture: "", CategoryID: 3},
	{ID: 4, Name: "City Backpack Pro", Description: "Ko'p bo'limli, noutbuk uchun", Price: 780000, Picture: "", CategoryID: 4},
	{ID: 5, Name: "Shopper XL Tote", Description: "Katta hajmli kunlik sumka", Price: 1150000, Picture: "", CategoryID: 5},
	{ID: 6, Name: "Mini Pearl Bag", Description: "Marvarid bezagi, chekli nashr", Price: 3200000, Picture: "", CategoryID: 1},
	{ID: 7, Name: "Classic Leather Tote", Description: "Qora charm, biznes uslub", Price: 1620000, Picture: "", CategoryID: 1},
	{ID: 8, Name: "Rose Gold Chain", Description: "Pushti oltin rang, bayramlar uchun", Price: 2750000, Picture: "", CategoryID: 2},
}

var demoUsers = []models.User{}
var demoNextCatID = 6
var demoNextProdID = 9
var demoNextUserID = 1

// ══════════════════════════════════════
// PRODUCTS
// ══════════════════════════════════════

func (h *Handler) Products(w http.ResponseWriter, r *http.Request) {
	fmt.Println("requst")
	switch r.Method {
	case http.MethodGet:
		h.getProducts(w, r)
	case http.MethodPost:
		h.createProduct(w, r)
	default:
		fail(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) ProductByID(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "/api/products/")
	if err != nil {
		fail(w, http.StatusBadRequest, "Noto'g'ri ID")
		return
	}
	switch r.Method {
	case http.MethodGet:
		h.getProduct(w, r, id)
	case http.MethodPut:
		h.updateProduct(w, r, id)
	case http.MethodDelete:
		h.deleteProduct(w, r, id)
	default:
		fail(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) getProducts(w http.ResponseWriter, r *http.Request) {
	if h.demo {
		ok(w, demoProducts)
		return
	}
	rows, err := h.db.Query(`
		SELECT id, name, COALESCE(description,''), price, COALESCE(picture,''), COALESCE(category_id,0)
		FROM products ORDER BY id`)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	var products []models.Product
	for rows.Next() {
		var p models.Product
		rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Picture, &p.CategoryID)
		products = append(products, p)
	}
	if products == nil {
		products = []models.Product{}
	}
	ok(w, products)
}

func (h *Handler) getProduct(w http.ResponseWriter, r *http.Request, id int) {
	if h.demo {
		for _, p := range demoProducts {
			if p.ID == id {
				ok(w, p)
				return
			}
		}
		fail(w, 404, "Topilmadi")
		return
	}
	var p models.Product
	err := h.db.QueryRow(`
		SELECT id, name, COALESCE(description,''), price, COALESCE(picture,''), COALESCE(category_id,0)
		FROM products WHERE id=$1`, id).Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Picture, &p.CategoryID)
	if err == sql.ErrNoRows {
		fail(w, 404, "Mahsulot topilmadi")
		return
	}
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	ok(w, p)
}

func (h *Handler) createProduct(w http.ResponseWriter, r *http.Request) {
	var p models.Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		fail(w, 400, "JSON xato: "+err.Error())
		return
	}
	if p.Name == "" {
		fail(w, 400, "Nom majburiy")
		return
	}

	if h.demo {
		p.ID = demoNextProdID
		demoNextProdID++
		demoProducts = append(demoProducts, p)
		created(w, p)
		return
	}

	err := h.db.QueryRow(`
		INSERT INTO products(name, description, price, picture, category_id)
		VALUES($1,$2,$3,$4,$5) RETURNING id`,
		p.Name, p.Description, p.Price, p.Picture, nullableInt(p.CategoryID),
	).Scan(&p.ID)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	created(w, p)
}

func (h *Handler) updateProduct(w http.ResponseWriter, r *http.Request, id int) {
	var p models.Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		fail(w, 400, "JSON xato")
		return
	}
	p.ID = id

	if h.demo {
		for i, dp := range demoProducts {
			if dp.ID == id {
				p.ID = id
				demoProducts[i] = p
				ok(w, p)
				return
			}
		}
		fail(w, 404, "Topilmadi")
		return
	}

	_, err := h.db.Exec(`
		UPDATE products SET name=$1, description=$2, price=$3, picture=$4, category_id=$5
		WHERE id=$6`,
		p.Name, p.Description, p.Price, p.Picture, nullableInt(p.CategoryID), id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	ok(w, p)
}

func (h *Handler) deleteProduct(w http.ResponseWriter, r *http.Request, id int) {
	if h.demo {
		for i, p := range demoProducts {
			if p.ID == id {
				demoProducts = append(demoProducts[:i], demoProducts[i+1:]...)
				ok(w, map[string]string{"message": "O'chirildi"})
				return
			}
		}
		fail(w, 404, "Topilmadi")
		return
	}
	_, err := h.db.Exec("DELETE FROM products WHERE id=$1", id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	ok(w, map[string]string{"message": "Mahsulot o'chirildi"})
}

// ══════════════════════════════════════
// CATEGORIES
// ══════════════════════════════════════

func (h *Handler) Categories(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.getCategories(w, r)
	case http.MethodPost:
		h.createCategory(w, r)
	default:
		fail(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) CategoryByID(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "/api/categories/")
	if err != nil {
		fail(w, 400, "Noto'g'ri ID")
		return
	}
	switch r.Method {
	case http.MethodPut:
		h.updateCategory(w, r, id)
	case http.MethodDelete:
		h.deleteCategory(w, r, id)
	default:
		fail(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) getCategories(w http.ResponseWriter, r *http.Request) {
	if h.demo {
		ok(w, demoCategories)
		return
	}
	rows, err := h.db.Query("SELECT id, name, COALESCE(picture,'') FROM category ORDER BY id")
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	defer rows.Close()
	var cats []models.Category
	for rows.Next() {
		var c models.Category
		rows.Scan(&c.ID, &c.Name, &c.Picture)
		cats = append(cats, c)
	}
	if cats == nil {
		cats = []models.Category{}
	}
	fmt.Println(cats)
	ok(w, cats)
}

func (h *Handler) createCategory(w http.ResponseWriter, r *http.Request) {
	var c models.Category
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		fail(w, 400, "JSON xato")
		return
	}
	if c.Name == "" {
		fail(w, 400, "Nom majburiy")
		return
	}

	if h.demo {
		c.ID = demoNextCatID
		demoNextCatID++
		demoCategories = append(demoCategories, c)
		created(w, c)
		return
	}

	err := h.db.QueryRow(
		"INSERT INTO category(name, picture) VALUES($1,$2) RETURNING id",
		c.Name, c.Picture,
	).Scan(&c.ID)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	created(w, c)
}

func (h *Handler) updateCategory(w http.ResponseWriter, r *http.Request, id int) {
	var c models.Category
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		fail(w, 400, "JSON xato")
		return
	}
	c.ID = id

	if h.demo {
		for i, dc := range demoCategories {
			if dc.ID == id {
				demoCategories[i] = c
				ok(w, c)
				return
			}
		}
		fail(w, 404, "Topilmadi")
		return
	}

	_, err := h.db.Exec("UPDATE category SET name=$1, picture=$2 WHERE id=$3", c.Name, c.Picture, id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	ok(w, c)
}

func (h *Handler) deleteCategory(w http.ResponseWriter, r *http.Request, id int) {
	if h.demo {
		for i, c := range demoCategories {
			if c.ID == id {
				demoCategories = append(demoCategories[:i], demoCategories[i+1:]...)
				ok(w, map[string]string{"message": "O'chirildi"})
				return
			}
		}
		fail(w, 404, "Topilmadi")
		return
	}
	h.db.Exec("UPDATE products SET category_id=NULL WHERE category_id=$1", id)
	_, err := h.db.Exec("DELETE FROM category WHERE id=$1", id)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	ok(w, map[string]string{"message": "Kategoriya o'chirildi"})
}
// ══════════════════════════════════════
// AUTH
// ══════════════════════════════════════

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		fail(w, 405, "POST kerak")
		return
	}
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fail(w, 400, "JSON xato")
		return
	}
	if req.Name == "" || req.Email == "" || req.Password == "" {
		fail(w, 400, "Barcha maydonlar to'ldirilishi shart")
		return
	}

	if h.demo {
		for _, u := range demoUsers {
			if u.Email == req.Email {
				fail(w, 409, "Bu email allaqachon ro'yxatdan o'tgan")
				return
			}
		}
		user := models.User{ID: demoNextUserID, Name: req.Name, Email: req.Email}
		demoNextUserID++
		demoUsers = append(demoUsers, models.User{ID: user.ID, Name: req.Name, Email: req.Email, Password: req.Password})
		token := fmt.Sprintf("demo_token_%d_%d", user.ID, time.Now().Unix())
		created(w, models.AuthResponse{Token: token, User: user})
		return
	}

	var existID int
	h.db.QueryRow("SELECT id FROM users WHERE email=$1", req.Email).Scan(&existID)
	if existID > 0 {
		fail(w, 409, "Bu email allaqachon ro'yxatdan o'tgan")
		return
	}

	var user models.User
	err := h.db.QueryRow(
		"INSERT INTO users(name,email,password) VALUES($1,$2,$3) RETURNING id,name,email",
		req.Name, req.Email, req.Password,
	).Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	token := fmt.Sprintf("token_%d_%d", user.ID, time.Now().Unix())
	created(w, models.AuthResponse{Token: token, User: user})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		fail(w, 405, "POST kerak")
		return
	}
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fail(w, 400, "JSON xato")
		return
	}

	if h.demo {
		for _, u := range demoUsers {
			if u.Email == req.Email && u.Password == req.Password {
				safeUser := models.User{ID: u.ID, Name: u.Name, Email: u.Email}
				token := fmt.Sprintf("demo_token_%d_%d", u.ID, time.Now().Unix())
				ok(w, models.AuthResponse{Token: token, User: safeUser})
				return
			}
		}
		fail(w, 401, "Email yoki parol noto'g'ri")
		return
	}

	var user models.User
	err := h.db.QueryRow(
		"SELECT id,name,email FROM users WHERE email=$1 AND password=$2",
		req.Email, req.Password,
	).Scan(&user.ID, &user.Name, &user.Email)
	if err == sql.ErrNoRows {
		fail(w, 401, "Email yoki parol noto'g'ri")
		return
	}
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	token := fmt.Sprintf("token_%d_%d", user.ID, time.Now().Unix())
	ok(w, models.AuthResponse{Token: token, User: user})
}

// ══════════════════════════════════════
// CART
// ══════════════════════════════════════

func (h *Handler) Cart(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		ok(w, []models.CartItem{})
	case http.MethodPost:
		var item models.CartItem
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
			fail(w, http.StatusBadRequest, "JSON xato: "+err.Error())
			return
		}
		if item.User_id == "" {
			fail(w, http.StatusBadRequest, "user_id majburiy")
			return
		}
		if item.ProductID <= 0 {
			fail(w, http.StatusBadRequest, "product_id majburiy")
			return
		}
		if item.Amount <= 0 {
			item.Amount = 1
		}

		if h.demo {
			item.ID = int(time.Now().UnixNano() % 100000)
			created(w, item)
			return
		}

		tx, err := h.db.Begin()
		if err != nil {
			fail(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer tx.Rollback()

		var cartID string
		err = tx.QueryRow("SELECT id FROM cart WHERE userid = $1 LIMIT 1", item.User_id).Scan(&cartID)
		if err == sql.ErrNoRows {
			cartID = strconv.Itoa(rand.Int())
			if _, err = tx.Exec("INSERT INTO cart(id, userid) VALUES($1, $2)", cartID, item.User_id); err != nil {
				fail(w, http.StatusInternalServerError, err.Error())
				return
			}
		} else if err != nil {
			fail(w, http.StatusInternalServerError, err.Error())
			return
		}

		err = tx.QueryRow(
			"INSERT INTO cartitems(cartid, productid, amount) VALUES($1, $2, $3) RETURNING id",
			cartID, strconv.Itoa(item.ProductID), item.Amount,
		).Scan(&item.ID)
		if err != nil {
			fail(w, http.StatusInternalServerError, err.Error())
			return
		}

		if err := tx.Commit(); err != nil {
			fail(w, http.StatusInternalServerError, err.Error())
			return
		}

		if cid, err := strconv.Atoi(cartID); err == nil {
			item.CartID = cid
		}
		created(w, item)
	default:
		fail(w, 405, "Method not allowed")
	}
}

func (h *Handler) CartItem(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodDelete:
		ok(w, map[string]string{"message": "O'chirildi"})
	default:
		fail(w, 405, "Method not allowed")
	}
}

// ══════════════════════════════════════
// ORDERS
// ══════════════════════════════════════

var demoOrders = []models.Order{}
var demoNextOrderID = 1

func (h *Handler) Orders(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if demoOrders == nil {
			ok(w, []models.Order{})
			return
		}
		ok(w, demoOrders)
	case http.MethodPost:
		var order models.Order
		var db *sql.DB
		json.NewDecoder(r.Body).Decode(&order)
		order.ID = demoNextOrderID
		demoNextOrderID++
		order.Status = "pending"
		order.CreatedAt = time.Now()
		order.UpdatedAt = time.Now()

		err := db.QueryRow(
			"INSERT INTO cartitems(id, userid, status) VALUES($1, $2, $3) RETURNING id",
			order.ID, order.UserID, order.Status,
		).Scan(&order.ID)
		if err != nil{
			fail(w, 500, err.Error())
			return
		}

		created(w, order)
	default:
		fail(w, 405, "Method not allowed")
	}
}

func (h *Handler) OrderByID(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "/api/orders/")
	if err != nil {
		fail(w, 400, "Noto'g'ri ID")
		return
	}
	switch r.Method {
	case http.MethodGet:
		for _, o := range demoOrders {
			if o.ID == id {
				ok(w, o)
				return
			}
		}
		fail(w, 404, "Buyurtma topilmadi")
	case http.MethodPut:
		for i, o := range demoOrders {
			if o.ID == id {
				var updated models.Order
				json.NewDecoder(r.Body).Decode(&updated)
				updated.ID = id
				updated.UpdatedAt = time.Now()
				demoOrders[i] = updated
				ok(w, updated)
				return
			}
		}
		fail(w, 404, "Topilmadi")
	default:
		fail(w, 405, "Method not allowed")
	}
}

// ══════════════════════════════════════
// HELPERS
// ══════════════════════════════════════

func nullableInt(v int) interface{} {
	if v == 0 {
		return nil
	}
	return v
}
