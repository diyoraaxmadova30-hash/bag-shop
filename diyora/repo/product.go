package repo

import (
	"fmt"
	"shop/models"
)

type Product interface {
	Create(product models.Product)
	Edit(product models.Product)
	Delete(ID string)
	GetProductByID(product models.Product)
	GetAllProducts(productsc[]models.Product)
}
func GetAllProducts(products[]models.Product){
	for _,v := range products{
		fmt.Println("ID: ",v.ID, "\n Nomi:",v.Name, "\n Tarifi:", v.Desc, "\n Narxi:", v.Price)
	}
}