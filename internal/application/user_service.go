package application

import (
	"api-golang/internal/domain"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	Repo domain.UserRepository
}

func (s *UserService) Register(user *domain.User) error {

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(user.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return err
	}

	user.Password = string(hashedPassword)

	return s.Repo.Create(user)
}

func (s *UserService) GetUsers() ([]domain.User, error) {
	return s.Repo.GetAll()
}

func (s *UserService) GetUserByID(id int) (*domain.User, error) {
	return s.Repo.GetByID(id)
}

func (s *UserService) UpdateUser(user *domain.User) error {
	return s.Repo.Update(user)
}

func (s *UserService) DeleteUser(id int) error {
	return s.Repo.Delete(id)
}
