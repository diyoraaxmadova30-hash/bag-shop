package repo

import (
	"fmt"
	"shop/models"
	"strconv"
	"math/rand"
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
func CreateProduct(products *[]models.Product){
	product:= ""
	fmt.Println("Yaratmoqchi bolgan maxsulot nomini kiriting")
	fmt.Scan(&product)
	*(products) = append(*(products), models.Product{ID: strconv.Itoa(rand.Int()), Name: product, Picture: product, Desc: product, Price: 6})

}
func EditProduct(products *[]models.Product){
	id := ""
	newName := ""
	newPicture := ""

	fmt.Println("Qaysi productni ozgartirmoqchisiz id kiriting")
	fmt.Scan(&id)
	for _, products := range *products{
		if products.ID == id{
			fmt.Println("Yangi nom")
			fmt.Scan(&newName)
			fmt.Println("Yangi rasm")
			fmt.Scan(&newPicture)
		}else{
			fmt.Println("notogri id")
		}
	}

}
func DeleteProduct(products *[]models.Product){
	delete := false 
	cartId := ""
	fmt.Println("Ochirmoqchi bolga maxsulot id sini kiriting:")
	fmt.Scan(&cartId)
	for i,v := range *products{
		if v.ID == cartId{
				*products = append((*products)[:i], (*products)[i+1:]...)
				delete = true
		}
	}
	if delete == false {
		fmt.Println("Unday ID topilmadi")
	}
}
func ShowProducts(products []models.Product){
	for _,v :=range products{
		fmt.Println("ID:", v.ID,"Nomi:", v.Name,"Tarifi:", v.Desc, "Narxi", v.Price, "Rasmi:", v.Picture)
	}
}

