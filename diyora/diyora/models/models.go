package models

import "time"

type User struct {
	ID    string
	Name  string
	Email string
	Password string
}

type Product struct {
	ID      string
	Name    string
	Desc    string
	Price   int
	Picture string
}

type Like struct {
	ID      string
	Product string
	UserID  string
}

type Chat struct {
	ID   string
	Name string
	//..

}
type Message struct {
	ID      string
	Content string
	ChatId  string 
}
type Category struct {
	ID         string
	Name       string
	Picture    string
	// CreatedAt  time.Time
	// UpdatedAt  time.Time
	CategoryID string
}
type Sale struct {
	ID        string
	OrderID   string
	ProductID string
	UserId    string
}
type Order struct {
	ID        string
	CreatedAt time.Time
	DeletedAt time.Time
	UpdatedAt time.Time
}
// type Cart struct {
// 	ID        string
// 	UserID    string
// 	// CreatedAt time.Time
// 	// UpdatedAt time.Time
// 	// DeletedAt time.Time
// }
type CartItems struct {
	ID string
	UserID string
	ProductID string
} 
