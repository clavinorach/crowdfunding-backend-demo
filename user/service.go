package user

import (
	"errors"
	"golang.org/x/crypto/bcrypt"
	"strings"
)

var ErrDuplicate = errors.New("email already registered")

type Service interface {
	RegisterUser(RegisterUserInput) (User, error)
	Login(LoginInput) (User, error)
	IsEmailAvailable(CheckEmailInput) (bool, error)
	GetUserById(int) (User, error)
}
type service struct{ repository Repository }

func NewService(r Repository) *service { return &service{r} }
func normalize(email string) string    { return strings.ToLower(strings.TrimSpace(email)) }
func (s *service) RegisterUser(input RegisterUserInput) (User, error) {
	email := normalize(input.Email)
	exists, err := s.repository.FindByEmail(email)
	if err != nil {
		return User{}, err
	}
	if exists.ID != 0 {
		return User{}, ErrDuplicate
	}
	if len(input.Password) < 8 || len(input.Password) > 72 {
		return User{}, errors.New("invalid password length")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, err
	}
	return s.repository.Save(User{Name: input.Name, Email: email, Occupation: input.Occupation, PasswordHash: string(hash), Role: "user"})
}
func (s *service) Login(input LoginInput) (User, error) {
	row, err := s.repository.FindByEmail(normalize(input.Email))
	if err != nil {
		return User{}, err
	}
	if row.ID == 0 || bcrypt.CompareHashAndPassword([]byte(row.PasswordHash), []byte(input.Password)) != nil {
		return User{}, errors.New("invalid credentials")
	}
	return row, nil
}
func (s *service) IsEmailAvailable(input CheckEmailInput) (bool, error) {
	row, err := s.repository.FindByEmail(normalize(input.Email))
	return row.ID == 0, err
}
func (s *service) GetUserById(id int) (User, error) {
	row, err := s.repository.FindByID(id)
	if err != nil {
		return User{}, err
	}
	if row.ID == 0 {
		return User{}, errors.New("user not found")
	}
	return row, nil
}
