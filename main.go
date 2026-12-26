package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"shop/handlers"

	_ "github.com/lib/pq"
)

func main() {
	// DB ulanish
	connStr := getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost/postgres?sslmode=disable")
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("DB ochilmadi:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Printf("⚠  DB ulanmadi: %v — demo rejimda ishlaydi", err)
	} else {
		log.Println("✅ PostgreSQL ulandi!")
		if err := handlers.RunMigrations(db); err != nil {
			log.Println("Migration xato:", err)
		}
	}

	mux := http.NewServeMux()

	// ── API routes ──────────────────────────────────────────
	h := handlers.New(db)
	// Likes
	mux.HandleFunc("/api/likes", h.Likes)
	mux.HandleFunc("/api/likes/", h.LikeByID)

	// Messages
	mux.HandleFunc("/api/messages", h.Messages)
	mux.HandleFunc("/api/messages/", h.MessageByID)

	// OrderItems
	mux.HandleFunc("/api/orderitems", h.OrderItems)
	mux.HandleFunc("/api/orderitems/", h.OrderItemByID)

	// Sales
	mux.HandleFunc("/api/sales", h.Sales)
	mux.HandleFunc("/api/sales/", h.SaleByID)

	// Users
	mux.HandleFunc("/api/users", h.Users)
	mux.HandleFunc("/api/users/", h.UserByID)
	
	

	// Products
	mux.HandleFunc("/api/products", h.Products)
	mux.HandleFunc("/api/products/", h.ProductByID)

	// Categories
	mux.HandleFunc("/api/categories", h.Categories)
	mux.HandleFunc("/api/categories/", h.CategoryByID)

	// Auth
	mux.HandleFunc("/api/auth/register", h.Register)
	mux.HandleFunc("/api/auth/login", h.Login)

	// Cart
	mux.HandleFunc("/api/cart", h.Cart)
	mux.HandleFunc("/api/cart/", h.CartItem)

	// Orders
	mux.HandleFunc("/api/orders", h.Orders)
	mux.HandleFunc("/api/orders/", h.OrderByID)

	// Health
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "app": "Diyora Bags"})
	})

	// ── Static frontend ──────────────────────────────────────
	fs := http.FileServer(http.Dir("./frontend"))
	mux.Handle("/", fs)

	port := getEnv("PORT", "8080")
	addr := ":" + port

	fmt.Printf(`
╔══════════════════════════════════════╗
║   🛍️  Diyora Bags Server ishga tushdi  ║
╠══════════════════════════════════════╣
║  Frontend: http://localhost%s      ║
║  API Base: http://localhost%s/api  ║
╚══════════════════════════════════════╝
`, addr, addr)

	if err := http.ListenAndServe(addr, corsMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}

// CORS middleware
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
