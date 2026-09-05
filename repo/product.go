package repo

import (
	"fmt"
	"shop/models"
	"strconv"
	"math/rand"
)

type ProductI interface {
	Create()
	Edit()
	Delete()
	ShowProducts()
}
type Product struct{
	Products *[]models.Product
}
func ProductRepo(products *[]models.Product)*Product{
	return &Product{Products: products}
}
func (p* Product)GetAllProducts(){
	for _,v := range *p.Products{
		fmt.Println("ID: ",v.ID, "\n Nomi:",v.Name, "\n Tarifi:", v.Desc, "\n Narxi:", v.Price)

	}
}
func(p* Product)CreateProduct(){
	product:= ""
	fmt.Println("Yaratmoqchi bolgan maxsulot nomini kiriting")
	fmt.Scan(&product)
	*(p.Products) = append(*(p.Products), models.Product{ID: strconv.Itoa(rand.Int()), Name: product, Picture: product, Desc: product, Price: 6})

}
func (p* Product)EditProduct(){
	id := ""
	newName := ""
	newPicture := ""

	fmt.Println("Qaysi productni ozgartirmoqchisiz id kiriting")
	fmt.Scan(&id)
	for _, products := range *p.Products{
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
func (p* Product)DeleteProduct(){
	delete := false 
	cartId := ""
	fmt.Println("Ochirmoqchi bolga maxsulot id sini kiriting:")
	fmt.Scan(&cartId)
	for i,v := range *p.Products{
		if v.ID == cartId{
				*p.Products = append((*p.Products)[:i], (*p.Products)[i+1:]...)
				delete = true
		}
	}
	if delete == false {
		fmt.Println("Unday ID topilmadi")
	}
}
func (p* Product)ShowProducts(){
	for _,v :=range * p.Products{
		fmt.Println("ID:", v.ID,"Nomi:", v.Name,"Tarifi:", v.Desc, "Narxi", v.Price, "Rasmi:", v.Picture)
	}
}

