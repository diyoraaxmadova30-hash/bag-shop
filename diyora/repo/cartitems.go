package repo
<<<<<<< HEAD

import (
	"fmt"
	"shop/models"
)

type Cart interface {
	Create(Cart models.CartItems)
	Get(Cart models.CartItems)
	Delete(CartID string)
	CardItems(Cart models.CartItems)
	
}
// func Create(UserID string, carts []models.Cart){
  
// for _,v := range carts{
// 		if v.UserID != UserID{
// 		carts = append(carts, models.Cart{ID:"1240", UserID: UserID})
// 	}
// }
// }
func AddProductToCart(UserID string, cartitems []models.CartItems){
	product := ""
	fmt.Println("Qaysi maxsulotni sotib qoshmoqchisiz ID kiriting")
	fmt.Scan(&product)
    cartitems = append(cartitems, models.CartItems{ID: "1458", UserID: UserID, ProductID: product})
}
	
=======
>>>>>>> 12bcd02607daa8d167ab866a7e7f227323b7ca64
