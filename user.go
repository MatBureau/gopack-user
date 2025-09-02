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

// ---- NAME ----
func (u User) SetNameValue(name string) User {
	u.Name = name
	return u
}

func (u *User) SetNamePointer(name string) {
	u.Name = name
}

func (u User) GetNameValue() string {
	return u.Name
}

func (u *User) GetNamePointer() string {
	return u.Name
}

// ---- LOGIN ----
func (u User) SetLoginValue(login string) User {
	u.Login = login
	return u
}

func (u *User) SetLoginPointer(login string) {
	u.Login = login
}

func (u User) GetLoginValue() string {
	return u.Login
}

func (u *User) GetLoginPointer() string {
	return u.Login
}

// ---- EMAIL ----
func (u User) SetEmailValue(email string) User {
	u.Email = email
	return u
}

func (u *User) SetEmailPointer(email string) {
	u.Email = email
}

func (u User) GetEmailValue() string {
	return u.Email
}

func (u *User) GetEmailPointer() string {
	return u.Email
}

// ---- AGE ----
func (u User) SetAgeValue(age int) User {
	u.Age = age
	return u
}

func (u *User) SetAgePointer(age int) {
	u.Age = age
}

func (u User) GetAgeValue() int {
	return u.Age
}

func (u *User) GetAgePointer() int {
	return u.Age
}
