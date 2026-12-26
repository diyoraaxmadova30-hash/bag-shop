package models

import "time"

type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password,omitempty"`
}

type Product struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int    `json:"price"`
	Picture     string `json:"picture"`
	CategoryID  int    `json:"category_id"`
}

type Category struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
}

type Cart struct {
	ID     int `json:"id"`
	UserID int `json:"user_id"`
}

type CartItem struct {
	ID        int     `json:"id"`
	CartID    int     `json:"cart_id"`
	ProductID int     `json:"product_id"`
	Amount    int     `json:"amount"`
	Product   Product `json:"product,omitempty"`
	User_id string      `json:"user_id"`
}

type Order struct {
	ID        int        `json:"id"`
	UserID    int        `json:"user_id"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	Items     []CartItem `json:"items,omitempty"`
	Total     int        `json:"total,omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

type Like struct {
	ID        int `json:"id"`
	ProductID int `json:"product_id"`
	UserID    int `json:"user_id"`
}

type Message struct {
	ID      int    `json:"id"`
	Content string `json:"content"`
	ChatID  string `json:"chat_id"`
}

type OrderItem struct {
	ID        int `json:"id"`
	OrderID   int `json:"order_id"`
	ProductID int `json:"product_id"`
	Amount    int `json:"amount"`
	Price     int `json:"price"`
}

type Sale struct {
	ID        int `json:"id"`
	OrderID   int `json:"order_id"`
	ProductID int `json:"product_id"`
	UserID    int `json:"user_id"`
}
