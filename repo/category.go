package repo

import (
	"fmt"
	"math/rand"
	"shop/models"
	"strconv"
)

type CategoryI interface {
	AddCategory()
	GetCategory()
	EditCategory()
	Delete()
	ShowCategories()
}
type Category struct {
	Categories *[]models.Category 
}
func CategoryRepo(categories *[]models.Category)*Category{
	return &Category{Categories: categories}
}
func (c *Category)AddCategory(){
	category := ""
	fmt.Println("qoshmoqchi bolgan kategoriya nomini kiriting")
	fmt.Scan(&category)
	*(c.Categories) = append(*(c.Categories), models.Category{ID: strconv.Itoa(rand.Int()), Name: category, Picture: category})

}
func (c *Category) GetCategory(){
	id := ""
	fmt.Println("id kiriting")
	fmt.Scan(&id)
for _, category := range *c.Categories{
	if category.ID == id{
		fmt.Println("ID:", category.ID, "Name:", category.Name, "Picture:", category.Picture )
	}
}
	
}
func  (c *Category)EditCategory(){
	id := ""
	newName := ""
	newPicture := ""

	fmt.Println("Qaysi kategoriyani ozgartirmoqchisiz id kiriting")
	fmt.Scan(&id)
	for _, category := range *c.Categories{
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
func (c *Category) Delete(){
	delete := false 
	cartId := ""
	fmt.Println("Ochirmoqchi bolga kategoriya id sini kiriting:")
	fmt.Scan(&cartId)
	for i,v := range *c.Categories{
		if v.ID == cartId{
				*c.Categories = append((*c.Categories)[:i], (*c.Categories)[i+1:]...)
				delete = true
		}
	}
	if delete == false {
		fmt.Println("Unday ID topilmadi")
	}
}
func (c *Category) ShowCategories(){
	for _,v :=range *c.Categories{
		fmt.Println("ID:", v.ID,"Nomi:", v.Name, "Rasmi:", v.Picture)
	}
}