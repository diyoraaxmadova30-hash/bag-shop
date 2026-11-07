package repo

import "shop/models"

type Order interface {
	CreateOrder(order models.Order)
	EditOrder(orger models.Order)
	Delete(OrderId string)
	ShowMyOrder(order models.Order, UserID string)
	
}
func CreateOrder(UserID string, orders  *[]models.CartItems){
	
}

