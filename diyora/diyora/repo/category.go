package repo

import (
	"fmt"
	"shop/models"
)

type Category interface {
	AddCategory(Category models.Category)
	GetCategory(ID string)
	Edit(Category models.Category)
	Delete(Id string)
}
func AddCategory(categories *[]models.Category){
	category := ""
	fmt.Println("qoshmoqchi bolgan kategoriya nomini kiriting")
	fmt.Scan(&category)

}