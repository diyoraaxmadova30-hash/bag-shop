package repo
<<<<<<< HEAD

import "shop/models"

type Order interface {
	CreateOrder(order models.Order)
	EditOrder(orger models.Order)
	Delete(OrderId string)
	ShowMyOrder(order models.Order, UserID string)
	
}
func CreateOrder(UserID string, orders  *[]models.CartItems){
	
}

=======
>>>>>>> 12bcd02607daa8d167ab866a7e7f227323b7ca64
