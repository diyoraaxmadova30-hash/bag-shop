package main

import (
	"fmt"

	"shop/models"
	"shop/repo"
)

func main(){

var current_user = ""
var Email = ""
var Password = ""

fmt.Println("Email kiriting:")
fmt.Scan(&Email)
fmt.Println("Password kiriting:")
fmt.Scan(&Password)
for _, v:= range users{
	if v.Email ==Email &&  v.Password == Password {

		fmt.Println("Xushkelibsiz!")
		fmt.Println("Tovar korish uchun 1 ni bosing! \n Savatchaga qoshish uchun 2 ni bosing!")
		ch:= 0
	
		fmt.Scan(&ch)
		switch ch{
		case 1:
			repo.GetAllProducts(products)
		case 2:
			repo.AddProductToCart(current_user, carditems)
		case 3:
			repo.AddCategory(&categories)
		}
		
		
	}else{
		fmt.Println("Qayta urinib koring!")
	}
}



}

	var users []models.User = []models.User{
		
		{
		ID: "123456789",
		Name: "Lola",
		Email: "nimadir@gmail.com",
		Password: "123456789",

		},
	}



// var carts []models.Cart = []models.Cart{
// {
// 	ID:"4563254136987896",
// 	UserID: "123456789",
	
// },
// }
var products []models.Product = []models.Product{
	{
		ID:"123654",
		Name: "Cap",
		Desc: "Protect from sun",
		Price: 12,
		Picture: "Picture",

	},
}
var categories[] models.Category = []models.Category{
	{
		ID: "789456",
		Name: "Lola",
		Picture: "Picture",

	},
}
var orders []models.Order = []models.Order{
	{
		ID: "123456",
	},
}
var sales []models.Sale = []models.Sale {
{
	ID:"123654",
	OrderID:"123456",
	UserId: "",
},
	
}
var likes []models.Like = []models.Like{
	{
		ID: "123654",
		Product:"cap",
		UserID: "123456789",
		
	},
}
var messages []models.Message = []models.Message{
{
	ID: "12345678",
	Content: "Very good", 
	ChatId: "444455641555",
},
}
var chats []models.Chat = []models.Chat{
	{
		ID: "32145698745612365498",
		Name: "Ghost",
	},
}
var carditems []models.CartItems = []models.CartItems{
	{
		ID: "123456789",
		UserID: "4563254136987896",
		ProductID: "741258963",
	},
}