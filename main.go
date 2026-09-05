package main

import (
	"fmt"

	"shop/models"
	"shop/repo"
)

func main(){

var Email = ""
var Password = ""
var category repo.CategoryI = repo.CategoryRepo(&categories )
var product repo.ProductI = repo.ProductRepo(&products)

fmt.Println("Email kiriting:")
fmt.Scan(&Email)
fmt.Println("Password kiriting:")
fmt.Scan(&Password)
for _, v:= range users{
	if v.Email ==Email &&  v.Password == Password {

		fmt.Println("Xushkelibsiz!")
		for{
			fmt.Println(`
Product uchun 1 bosing
Kategoriya uchun 2 bosing`)

// 			fmt.Println(`
			
// Tovar korish uchun 1 ni bosing!
// Savatchaga qoshish uchun 2 ni bosing!
// Kategoriya qoshmoqchi bolsangiz 3 ni bosing!
// Kategoriyani kormoqchi bolsangiz 4 ni bosing! 
// Kategoriya tahrirlamoqchi bolsangiz 5 ni bosing!
// Kategoriya ochirmoqchi bolsangiz 6 ni bosing!
// Kategiya kormoqchi bolsangiz 7 ni bosing!`)
			ch:= 0
			
			fmt.Scan(&ch)
			switch ch{
			case 1 :
				fmt.Println(`
Siz Product bolimiga kirdingiz
Product tahrirlamoqchi bolsangiz 1 bosing
Product yaratmoqchi bolsangiz 2 ni bosing
Product delete qilmoqhi bolsangiz 3 bosing
Product kormoqchi bolsangiz 4 bosing
				`)
				w :=0
				fmt.Scan(&w)
				switch w{
				case 1:
					product.Edit()
				case 2:
					product.Create()
				case 3:
					product.Delete()
				case 4:
					product.ShowProducts()
				}
			case 2:
				fmt.Println(`
Siz Kategoriya bolimiga kirdingiz
Kategoriya tahrirlamoqchi  bolsangiz 1 bosing
Kategoriya yaratmoqchi bolsangiz 2 ni bosing
Siz Kategoriya bolimiga kirdingiz
Kategoriya delete qilmoqhi bolsangiz 3 bosing
Kategoriya kormoqchi bolsangiz 4 bosing
				`)
				c :=0
				fmt.Scan(&c)
				switch c{
				case 1:
					category.EditCategory()
				case 2:
					category.GetCategory()
				case 3:
					category.Delete()
				case 4:
					category.ShowCategories()
				}
			}
			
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