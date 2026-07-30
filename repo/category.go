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
func GetCategory( categories *[]models.Category){
	id := ""
	fmt.Println("id kiriting")
	fmt.Scan(&id)
for _, category := range *categories{
	if category.ID == id{
		fmt.Println("ID:", category.ID, "Name:", category.Name, "Picture:", category.Picture )
	}
}
	
}
func EditCategory(categories *[]models.Category){
	id := ""
	newName := ""
	newPicture := ""

	fmt.Println("Qaysi kategoriyani ozgartirmoqchisiz id kiriting")
	fmt.Scan(&id)
	for _, category := range *categories{
		if category.ID == id{
			fmt.Println("Yangi nom")
			fmt.Scan(&newName)
			fmt.Println("Yangi rasm")
			fmt.Scan(&newPicture)
		}else{
			fmt.Println("notogri id")
		}
	}

}
func Delete(categories *[]models.Category){
	delete := false 
	cartId := ""
	fmt.Println("Ochirmoqchi bolga kategoriya id sini kiriting:")
	fmt.Scan(&cartId)
	for i,v := range *categories{
		if v.ID == cartId{
				*categories = append((*categories)[:i], (*categories)[i+1:]...)
				delete = true
		}
	}
	if delete == false {
		fmt.Println("Unday ID topilmadi")
	}
}
func ShowCategories(categories []models.Category){
	for _,v :=range categories{
		fmt.Println("ID:", v.ID,"Nomi:", v.Name, "Rasmi:", v.Picture)
	}
}