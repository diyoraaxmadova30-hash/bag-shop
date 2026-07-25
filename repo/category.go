package repo

import (
	"fmt"
	"math/rand"
	"shop/models"
	"strconv"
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
	*(categories) = append(*(categories), models.Category{ID: strconv.Itoa(rand.Int()), Name: category, Picture: category})

}