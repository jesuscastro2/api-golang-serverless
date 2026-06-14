package domain

type UserRepository interface {
	Create(user *User) error
	GetAll() ([]User, error)
	GetByID(id int) (*User, error)
	Update(user *User) error
	Delete(id int) error
	GetByEmail(email string) (*User, error)
}
