package user

type User struct {
	Name  string
	Login string
	Email string
	Age   int
}

// Constructeur
func New(name, login, email string, age int) *User {
	return &User{
		Name:  name,
		Login: login,
		Email: email,
		Age:   age,
	}
}

// ---- SETTERS ----
func (u *User) SetName(name string) {
	u.Name = name
}

func (u *User) SetLogin(login string) {
	u.Login = login
}

func (u *User) SetEmail(email string) {
	u.Email = email
}

func (u *User) SetAge(age int) {
	u.Age = age
}

// ---- GETTERS ----
func (u *User) GetName() string {
	return u.Name
}

func (u *User) GetLogin() string {
	return u.Login
}

func (u *User) GetEmail() string {
	return u.Email
}

func (u *User) GetAge() int {
	return u.Age
}
