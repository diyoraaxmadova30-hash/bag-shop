package repo

type User interface {
	Login(username string, pass string)
	Registr(email string, phonenumber string, login string, pass string)
}

func Login() {

}
